package devtools

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"devbox/internal/configfile"
	"devbox/internal/projectdir"
)

const nodeTreeCheckTimeout = 30 * time.Second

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
	cancelRead()
	if err != nil {
		return installFailed, err.Error()
	}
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

	var store *os.Root
	if state.entry != nil {
		store, err = openNodeStoreForAction(ctx, workspace, state, false)
		if err != nil {
			return installFailed, err.Error()
		}
		defer store.Close()
		ic.service.installation.updateMessage(ic.job, "正在核对现有 Node.js 和 npm 目录…")
		if err := verifyNodeTree(ctx, store, nodeBundleName, state.entry, state.record.Tree); err != nil {
			return installFailed, err.Error()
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
				return installFailed, err.Error()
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
		store, err = openNodeStoreForAction(ctx, workspace, state, true)
		if err != nil {
			return installFailed, err.Error()
		}
		defer store.Close()
	}
	stageName := ".devbox-node-" + rand.Text()
	stage, err := projectdir.CreatePrivateDirectory(store, stageName)
	if err != nil {
		return installFailed, fmt.Sprintf("无法建立私有暂存目录：%v", err)
	}
	defer stage.Close()
	stageInfo, err := stage.Stat(".")
	if err != nil {
		return installFailed, err.Error()
	}
	keepStage := false
	var prepared fs.FileInfo
	defer func() {
		if !keepStage {
			if err := cleanNodeStage(store, stage, stageName, stageInfo, prepared); err != nil {
				fmt.Fprintf(&ic.job.output, "暂存目录 %s 未清理：%v\n", stage.Name(), err)
			}
		}
	}()
	if download != nil {
		fmt.Fprintf(&ic.job.output, "发行包：%s\n", release.name)
		prepared, err = prepareNodeBundle(ctx, stage, download, &next)
		if err != nil {
			return installFailed, err.Error()
		}
	}
	if err := errors.Join(projectdir.CheckLocationContext(ctx, workspace), projectdir.CheckLocationContext(ctx, store), projectdir.CheckLocationContext(ctx, stage)); err != nil {
		return installFailed, err.Error()
	}
	message := "正在发布 Node.js 和 npm…"
	if prepared == nil {
		message = "正在卸载 Node.js 和 npm…"
	}
	if !ic.service.installation.closeCancellation(ctx, ic.job, message) {
		return installCanceled, "操作已取消。"
	}
	keepStage, err = publishNodeBundle(context.WithoutCancel(ctx), workspace, store, stage, state, prepared, next)
	var recoveryNote string
	if keepStage && err == nil {
		fmt.Fprintf(&ic.job.output, "旧目录保留在 %s；确认不再使用后可手动清理。\n", filepath.Join(stage.Name(), "old"))
		recoveryNote = "旧目录已保留，位置见任务输出。"
	}
	close(ic.job.commitDone)
	for _, tool := range []InstallTool{toolNode, toolNPM} {
		ic.service.invalidateGlobalBinaryTool(tool)
	}
	if err != nil {
		fmt.Fprintln(&ic.job.output, err)
		return installFailed, err.Error()
	}
	probeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), scopedDetectionTimeout)
	defer cancel()
	result := inspectNodeBundle(probeCtx, workspace).result
	if prepared == nil && result.Status == statusNotFound {
		return installSucceeded, "已从工作区移除 Node.js 和 npm。" + recoveryNote
	}
	if prepared != nil && result.Status == statusAvailable && result.Version == next.Version {
		return installSucceeded, fmt.Sprintf("工作区已安装 Node.js %s 和 npm %s。", next.Version, next.NPM) + recoveryNote
	}
	return installNotDetected, "目录操作已完成，复检未通过：" + result.Message + recoveryNote
}

func openNodeStoreForAction(ctx context.Context, workspace *os.Root, state nodeBundleState, create bool) (*os.Root, error) {
	store, info, err := openNodeStore(ctx, workspace, create)
	if err != nil {
		return nil, err
	}
	if state.store != nil && !os.SameFile(info, state.store) {
		_ = store.Close()
		return nil, errors.New("工作区运行时目录已变化，请重新检测")
	}
	return store, nil
}

func prepareNodeBundle(ctx context.Context, stage *os.Root, download func(*os.File) error, record *nodeBundleRecord) (fs.FileInfo, error) {
	const archiveName = "archive"
	archive, err := stage.OpenFile(archiveName, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = archive.Close()
		_ = stage.Remove(archiveName)
	}()
	if err := download(archive); err != nil {
		return nil, err
	}
	if err := stage.Mkdir("new", 0755); err != nil {
		return nil, err
	}
	bundle, info, err := openVerifiedChild(stage, "new")
	if err != nil {
		return nil, err
	}
	defer bundle.Close()
	if err := unpackNodeRelease(ctx, bundle, archive, record.Asset); err != nil {
		return info, err
	}
	record.NPM, err = readBundledNPMVersion(bundle)
	if err != nil {
		return info, err
	}
	record.Entries, err = nodeEntryDigest(ctx, bundle)
	if err != nil {
		return info, err
	}
	checkCtx, cancel := context.WithTimeout(ctx, nodeTreeCheckTimeout)
	defer cancel()
	record.Tree, err = nodeTreeDigest(checkCtx, bundle)
	return info, err
}

func verifyNodeTree(ctx context.Context, parent *os.Root, name string, expected fs.FileInfo, digest string) error {
	ctx, cancel := context.WithTimeout(ctx, nodeTreeCheckTimeout)
	defer cancel()
	bundle, info, err := openVerifiedChild(parent, name)
	if err != nil {
		return err
	}
	defer bundle.Close()
	if !os.SameFile(info, expected) {
		return errors.New("工作区 Node.js 运行时目录已变化，请重新检测")
	}
	current, err := nodeTreeDigest(ctx, bundle)
	if err != nil {
		return fmt.Errorf("无法核对 Node.js 目录 %s：%w", bundle.Name(), err)
	}
	if current != digest {
		return fmt.Errorf("Node.js 和 npm 安装目录含有新增或修改的文件。%s", nodeBundleRecoveryHint)
	}
	return projectdir.CheckLocationContext(ctx, bundle)
}

func publishNodeBundle(ctx context.Context, workspace, store, stage *os.Root, original nodeBundleState, prepared fs.FileInfo, next nodeBundleRecord) (bool, error) {
	var old, published fs.FileInfo
	rollback := func(cause error) (bool, error) {
		var restoreErr error
		if published != nil {
			_, restoreErr = moveNodeDirectory(store, nodeBundleName, stage, "new", published)
		}
		if old != nil {
			_, err := moveNodeDirectory(stage, "old", store, nodeBundleName, old)
			restoreErr = errors.Join(restoreErr, err)
		}
		if restoreErr != nil {
			return true, errors.Join(cause, restoreErr, fmt.Errorf("恢复未完成，保留目录：%s", stage.Name()))
		}
		if published != nil {
			return true, errors.Join(cause, fmt.Errorf("已恢复原状态；曾发布的目录保留在 %s", filepath.Join(stage.Name(), "new")))
		}
		return false, cause
	}
	if original.entry != nil {
		var err error
		old, err = moveNodeDirectory(store, nodeBundleName, stage, "old", original.entry)
		if err != nil {
			return rollback(err)
		}
		if err := verifyNodeTree(ctx, stage, "old", old, original.record.Tree); err != nil {
			return rollback(err)
		}
	}
	if prepared != nil {
		var err error
		published, err = moveNodeDirectory(stage, "new", store, nodeBundleName, prepared)
		if err != nil {
			return rollback(err)
		}
	}
	if err := errors.Join(projectdir.CheckLocationContext(ctx, workspace), projectdir.CheckLocationContext(ctx, store)); err != nil {
		return rollback(err)
	}
	if prepared != nil {
		if err := checkScopedBinaryDirectory(store, nodeBundleName, published); err != nil {
			return rollback(err)
		}
		if err := configfile.Write(nodeRecordName(workspace), next); err != nil {
			return rollback(err)
		}
	} else {
		if _, err := store.Lstat(nodeBundleName); !errors.Is(err, fs.ErrNotExist) {
			if err == nil {
				err = errors.New("卸载期间出现了新的 Node.js 目录")
			}
			return rollback(err)
		}
		name, err := configfile.Path(nodeRecordName(workspace))
		if err != nil {
			return rollback(err)
		}
		if err := os.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return rollback(err)
		}
	}
	// Another process may still hold a handle or cwd in the old tree. Never
	// recursively remove a tree once it has been visible at the public path.
	return old != nil, nil
}

func moveNodeDirectory(from *os.Root, name string, to *os.Root, dest string, expected fs.FileInfo) (fs.FileInfo, error) {
	child, info, err := openVerifiedChild(from, name)
	if err != nil {
		return nil, err
	}
	defer child.Close()
	if !os.SameFile(info, expected) {
		return nil, fmt.Errorf("目录 %s 已变化，未进行替换", child.Name())
	}
	if err := projectdir.RenameDirectoryNoReplace(from, name, to, dest); err != nil {
		return nil, err
	}
	moved, err := child.Stat(".")
	if err != nil {
		return info, err
	}
	return moved, checkScopedBinaryDirectory(to, dest, moved)
}

func cleanNodeStage(store, stage *os.Root, name string, expected, prepared fs.FileInfo) error {
	if err := checkScopedBinaryDirectory(store, name, expected); err != nil {
		return err
	}
	if prepared != nil {
		err := checkScopedBinaryDirectory(stage, "new", prepared)
		if err == nil {
			err = stage.RemoveAll("new")
		}
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	if err := stage.Close(); err != nil {
		return err
	}
	if err := checkScopedBinaryDirectory(store, name, expected); err != nil {
		return err
	}
	return store.Remove(name)
}
