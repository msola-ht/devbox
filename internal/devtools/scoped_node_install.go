package devtools

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"devbox/internal/projectdir"
)

type nodeReleaseEngine struct{}

func (nodeReleaseEngine) cancelMessage(recipe installRecipe) string {
	return defaultInstallCancelMessage(recipe)
}

func (nodeReleaseEngine) run(ctx context.Context, ic installContext) (ToolInstallStatus, string) {
	if ic.action == replaceAction {
		return installFailed, "工作区 Node.js 和 npm 不支持覆盖未知目录。请检查原目录或改选工作区。"
	}
	workspace, err := projectdir.OpenContext(ctx, ic.project)
	if err != nil {
		return installFailed, err.Error()
	}
	defer workspace.Close()
	info, err := workspace.Stat(".")
	if err != nil || !os.SameFile(ic.observed.directory, info) {
		return installFailed, "工作区目录已变化，请重新检测。"
	}
	readCtx, cancelRead := context.WithTimeout(ctx, scopedDetectionTimeout)
	state, err := readNodeBundle(readCtx, workspace)
	if err != nil {
		_, message := nodeBundleReadFailure(readCtx, workspace, state, err)
		cancelRead()
		return installFailed, message
	}
	cancelRead()
	var observedEntry fs.FileInfo
	if len(ic.observed.entries.files) != 0 {
		observedEntry = ic.observed.entries.files[0]
	}
	if !sameScopedBinaryDir(state.entry, observedEntry) ||
		(state.entry != nil && (ic.observed.result.Version != state.record.Version || ic.observed.companion.Version != state.record.NPM)) {
		return installFailed, "Node.js 和 npm 的安装状态已变化，请重新检测。"
	}
	if ic.action == installAction && state.entry != nil {
		if state.blocked {
			return installNotDetected, scopedBinaryExecutionBlockedMessage
		}
		return installSucceeded, "工作区已安装 Node.js 和 npm。"
	}
	if ic.action != installAction && state.entry == nil {
		return installFailed, "当前工作区没有受管的 Node.js 和 npm 安装。"
	}

	verifyOld := func(ctx context.Context, root *os.Root, name string, expected fs.FileInfo) error {
		return verifyWorkspaceBundleTree(ctx, root, name, expected, state.record.Tree, nodeReleaseLinks)
	}
	var store *os.Root
	if state.entry != nil {
		store, err = openBundleStoreForAction(ctx, workspace, state.store, false)
		if err != nil {
			return installFailed, err.Error()
		}
		defer store.Close()
		ic.service.installation.updateMessage(ic.job, "正在核对现有 Node.js 和 npm 目录…")
		if err := verifyOld(ctx, store, nodeBundleName, state.entry); err != nil {
			_, message := nodeBundleReadFailure(ctx, workspace, state, err)
			return installFailed, message
		}
	}

	var next nodeBundleRecord
	var release nodeRelease
	var download func(*os.File) error
	if ic.action != uninstallAction {
		client, err := ic.service.installation.proxy.DownloadClient(ctx)
		if err != nil {
			return installFailed, fmt.Sprintf("无法准备 Node.js 下载：%v", err)
		}
		defer client.CloseIdleConnections()
		releaseClient := releaseHTTPClient(client)
		ic.service.installation.updateMessage(ic.job, "正在查询 Node.js 24 LTS…")
		list, err := fetchChecksumList(ctx, releaseClient, nodeReleaseBase+"latest-v"+nodeReleaseLine+".x/SHASUMS256.txt")
		if err != nil {
			return installFailed, fmt.Sprintf("无法获取 Node.js 校验清单：%v", err)
		}
		release, err = selectNodeRelease(list)
		if err != nil {
			return installFailed, err.Error()
		}
		if state.entry != nil && state.record.Asset == release.name {
			probeCtx, cancel := context.WithTimeout(ctx, scopedDetectionTimeout)
			defer cancel()
			current, err := readNodeBundle(probeCtx, workspace)
			if err != nil {
				_, message := nodeBundleReadFailure(probeCtx, workspace, current, err)
				return installFailed, message
			}
			if err := projectdir.CheckLocationContext(probeCtx, workspace); err != nil {
				return installFailed, err.Error()
			}
			if !sameScopedBinaryDir(current.entry, state.entry) ||
				!sameScopedBinaryDir(current.store, state.store) || current.record != state.record {
				return installFailed, "检查更新期间 Node.js 和 npm 的安装状态已变化，请重新检测。"
			}
			if current.blocked {
				return installNotDetected, scopedBinaryExecutionBlockedMessage
			}
			return installSucceeded, "工作区的 Node.js 24 LTS 和随附 npm 已是最新版本。"
		}
		next.Version, next.Asset = release.version, release.name
		download = func(archive *os.File) error {
			return ic.service.installation.downloadNodeArchive(ctx, releaseClient, archive, release, ic.job)
		}
	}

	if store == nil {
		store, err = openBundleStoreForAction(ctx, workspace, state.store, true)
		if err != nil {
			return installFailed, err.Error()
		}
		defer store.Close()
	}
	stage, err := makeWorkspaceBundleStage(store, nodeBundleName)
	if err != nil {
		return installFailed, err.Error()
	}
	defer stage.finish(&ic.job.output)
	if download != nil {
		fmt.Fprintf(&ic.job.output, "发行包：%s\n", release.name)
		if err := stage.prepare(func(bundle *os.Root) error {
			return prepareNodeBundle(ctx, stage.root, bundle, download, &next)
		}); err != nil {
			return installFailed, err.Error()
		}
	}
	message := "正在发布 Node.js 和 npm…"
	if stage.prepared == nil {
		message = "正在卸载 Node.js 和 npm…"
	}
	change := workspaceBundleChange{
		name: nodeBundleName, recordName: nodeRecordName(workspace), original: state.entry, record: next,
		verifyOld: verifyOld,
	}
	recoveryNote, enteredCommit, err := ic.service.installation.commitWorkspaceBundle(ctx, ic.job, workspace, stage, change, message)
	if enteredCommit {
		for _, tool := range []InstallTool{toolNode, toolNPM} {
			ic.service.invalidateGlobalBinaryTool(tool)
		}
	}
	if errors.Is(err, context.Canceled) && !enteredCommit {
		return installCanceled, "操作已取消。"
	}
	if err != nil {
		return installFailed, err.Error()
	}
	probeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), scopedDetectionTimeout)
	defer cancel()
	result := inspectNodeBundle(probeCtx, workspace).result
	if stage.prepared == nil && result.Status == statusNotFound {
		return installSucceeded, "已从工作区移除 Node.js 和 npm。" + recoveryNote
	}
	if stage.prepared != nil && result.Status == statusAvailable && result.Version == next.Version {
		return installSucceeded, fmt.Sprintf("工作区已安装 Node.js %s 和 npm %s。", next.Version, next.NPM) + recoveryNote
	}
	return installNotDetected, "目录操作已完成，复检未通过：" + result.Message + recoveryNote
}

func prepareNodeBundle(ctx context.Context, stage, bundle *os.Root, download func(*os.File) error, record *nodeBundleRecord) error {
	if err := withPrivateArchive(stage, func(archive *os.File) error {
		if err := download(archive); err != nil {
			return err
		}
		return unpackNodeRelease(ctx, bundle, archive, record.Asset)
	}); err != nil {
		return err
	}
	var err error
	record.NPM, err = readBundledNPMVersion(bundle)
	if err != nil {
		return err
	}
	record.Entries, err = nodeEntryDigest(ctx, bundle)
	if err != nil {
		return err
	}
	checkCtx, cancel := context.WithTimeout(ctx, bundleTreeCheckTimeout)
	defer cancel()
	record.Tree, err = nodeTreeDigest(checkCtx, bundle)
	return err
}
