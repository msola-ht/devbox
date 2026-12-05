package devtools

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"time"

	"devbox/internal/projectdir"
)

type nodeReleaseEngine struct{}

func (nodeReleaseEngine) cancelMessage(recipe installRecipe) string {
	return defaultInstallCancelMessage(recipe)
}

func (nodeReleaseEngine) run(ctx context.Context, ic installContext) (ToolInstallStatus, string) {
	return runWorkspaceNode(ctx, ic, 0)
}

// StartWorkspaceNodeAction installs a selected LTS line, switches to another, or restores the previous runtime.
func (s *Service) StartWorkspaceNodeAction(ctx context.Context, project string, action ToolInstallAction, major int, projectRevision int) (ToolInstallTask, error) {
	if project == "" || len(installRecipes[toolNode].matchingScopedSpecs(detectHostPlatform())) == 0 {
		return ToolInstallTask{}, errors.New("当前没有可管理的 Node.js 工作区。")
	}
	target := scopedInstallTarget(toolNode, project)
	observed := s.scopedDetectionForRevision(target, projectRevision)
	if observed.directory == nil {
		return ToolInstallTask{}, errors.New("工作区检测结果已更新，请重新检测后再操作。")
	}
	status := observed.result.Status
	var operation string
	switch action {
	case installAction:
		if status != statusNotFound {
			return ToolInstallTask{}, errors.New("当前工作区不能新装 Node.js，请重新检测。")
		}
		operation = "安装"
	case switchNodeAction:
		if status != statusAvailable || major == parseNodeVersion(observed.result.Version)[0] {
			return ToolInstallTask{}, errors.New("请选择与当前安装不同的 Node.js LTS 主版本。")
		}
		operation = "切换"
	case restoreNodeAction:
		if major != 0 || status != statusAvailable || len(observed.relatedEntries) == 0 {
			return ToolInstallTask{}, errors.New("当前工作区没有可切回的 Node.js 运行时，请重新检测。")
		}
		operation = "切回"
	default:
		return ToolInstallTask{}, errors.New("不支持的工作区 Node.js 操作。")
	}
	if action != restoreNodeAction && !slices.Contains(nodeInstallMajors(time.Now()), major) {
		return ToolInstallTask{}, errors.New("请选择仍在维护的 Node.js LTS 主版本。")
	}
	return s.installation.start(ctx, target, action, channelNodeRelease, "正在准备"+operation+" Node.js…", "已取消 Node.js "+operation+"。", func(ctx context.Context, job *toolInstallJob) (ToolInstallStatus, string) {
		defer s.finishScopedToolAction(target, toolNPM)
		return runWorkspaceNode(ctx, installContext{service: s, project: project, observed: observed, action: action, job: job}, major)
	})
}

func runWorkspaceNode(ctx context.Context, ic installContext, major int) (ToolInstallStatus, string) {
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
		(state.entry != nil && (ic.observed.result.Version != state.record.Version ||
			ic.observed.companion.Version != state.record.NPM || ic.observed.entryKey != state.record.Tree)) {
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

	next := nodeBundleRecord{Previous: state.record.Previous}
	target := scopedInstallTarget(toolNode, ic.project)
	var incoming *bundleDirectory
	var release nodeRelease
	var download func(*os.File) error
	switch ic.action {
	case restoreNodeAction:
		previous := state.record.Previous
		saved, err := previous.open(store)
		if err != nil {
			return installFailed, fmt.Sprintf("无法读取上一套 Node.js 运行时：%v", err)
		}
		defer saved.parent.Close()
		confirmed, found := ic.observed.relatedEntries[previous.key()]
		if !found || !os.SameFile(confirmed.info, saved.info) {
			return installFailed, "上一套 Node.js 运行时已变化，请重新检测。"
		}
		if err := verifyWorkspaceBundleTree(ctx, saved.parent, saved.name, saved.info, previous.Files.Tree, nodeReleaseLinks); err != nil {
			ic.service.rememberNodeBackupFailure(target, previous, err)
			return installFailed, fmt.Sprintf("无法核验上一套 Node.js 运行时：%v", err)
		}
		incoming = &saved
		next.nodeBundleFiles = previous.Files
	case uninstallAction:
	default:
		majors := nodeInstallMajors(time.Now())
		if ic.action == updateAction {
			major = parseNodeVersion(state.record.Version)[0]
		} else if major == 0 {
			major = defaultNodeInstallMajor(majors)
		}
		if !slices.Contains(majors, major) {
			return installFailed, "该 Node.js 主版本已结束维护，请选择仍在维护的 LTS 主版本。"
		}
		client, err := ic.service.installation.proxy.DownloadClient(ctx)
		if err != nil {
			return installFailed, fmt.Sprintf("无法准备 Node.js 下载：%v", err)
		}
		defer client.CloseIdleConnections()
		releaseClient := releaseHTTPClient(client)
		ic.service.installation.updateMessage(ic.job, fmt.Sprintf("正在查询 Node.js %d LTS…", major))
		version, err := resolveNodeLTS(ctx, releaseClient, major)
		if err != nil {
			return installFailed, err.Error()
		}
		if ic.action == updateAction && state.record.Version == version {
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
				!sameScopedBinaryDir(current.store, state.store) || current.record.nodeBundleFiles != state.record.nodeBundleFiles {
				return installFailed, "检查更新期间 Node.js 和 npm 的安装状态已变化，请重新检测。"
			}
			if current.blocked {
				return installNotDetected, scopedBinaryExecutionBlockedMessage
			}
			return installSucceeded, fmt.Sprintf("工作区的 Node.js %d LTS 和随附 npm 已是最新版本。", major)
		}
		if ic.action == updateAction {
			candidate, installed := parseNodeVersion(version), parseNodeVersion(state.record.Version)
			if slices.Compare(candidate[:], installed[:]) < 0 {
				return installFailed, "官方发行索引中的版本低于当前安装，已保留当前版本。"
			}
		}
		release, err = fetchNodeRelease(ctx, releaseClient, version)
		if err != nil {
			return installFailed, err.Error()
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
			return prepareNodeBundle(ctx, stage.root, bundle, download, &next.nodeBundleFiles)
		}); err != nil {
			return installFailed, err.Error()
		}
	}
	if ic.action == switchNodeAction || ic.action == restoreNodeAction {
		next.Previous = &nodeBundleBackup{Stage: stage.name, Files: state.record.nodeBundleFiles}
	}
	change := workspaceBundleChange{
		name: nodeBundleName, recordName: nodeRecordName(workspace), original: state.entry, record: next,
		verifyOld: verifyOld, incoming: incoming,
	}
	message := "正在发布 Node.js 和 npm…"
	switch ic.action {
	case uninstallAction:
		message = "正在卸载 Node.js 和 npm…"
	case restoreNodeAction:
		message = "正在切回上一套 Node.js 运行时…"
		change.verifyPublished = func(ctx context.Context, root *os.Root, name string, expected fs.FileInfo) error {
			err := verifyWorkspaceBundleTree(ctx, root, name, expected, next.Tree, nodeReleaseLinks)
			if err != nil {
				ic.service.rememberNodeBackupFailure(target, state.record.Previous, err)
			}
			return err
		}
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
	if ic.action == switchNodeAction || ic.action == restoreNodeAction || ic.action == uninstallAction {
		ic.service.nodeBackupFailures.Delete(target)
	}
	probeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), scopedDetectionTimeout)
	defer cancel()
	result := inspectNodeBundle(probeCtx, workspace).result
	if ic.action == uninstallAction && result.Status == statusNotFound {
		return installSucceeded, "已从工作区移除 Node.js 和 npm。" + recoveryNote
	}
	if ic.action != uninstallAction && result.Status == statusAvailable && result.Version == next.Version {
		if ic.action == restoreNodeAction {
			return installSucceeded, fmt.Sprintf("已切回 Node.js %s 和 npm %s。", next.Version, next.NPM) + recoveryNote
		}
		if ic.action == switchNodeAction {
			return installSucceeded, fmt.Sprintf("已切换到 Node.js %s 和 npm %s。", next.Version, next.NPM) + recoveryNote
		}
		return installSucceeded, fmt.Sprintf("工作区已安装 Node.js %s 和 npm %s。", next.Version, next.NPM) + recoveryNote
	}
	return installNotDetected, "目录操作已完成，复检未通过：" + result.Message + recoveryNote
}

func prepareNodeBundle(ctx context.Context, stage, bundle *os.Root, download func(*os.File) error, record *nodeBundleFiles) error {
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
