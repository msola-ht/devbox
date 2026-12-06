package devtools

import (
	"context"
	"errors"
	"fmt"
	"hash"
	"io/fs"
	"os"
	"path/filepath"

	"devbox/internal/projectdir"
)

type scopedBundleObservation struct {
	scopedToolInspection
	tree string
}

type scopedBundleRelease struct {
	version string
	prepare func(staging, bundle *os.Root) (scopedBundlePublication, error)
}

type scopedBundlePublication struct {
	record any
	verify func(context.Context, *os.Root, string, fs.FileInfo) error
}

type scopedBundleTool struct {
	name, directory, recoveryHint string
}

func bundleDirectoryFromSnapshot(entries scopedEntrySnapshot) fs.FileInfo {
	if len(entries.files) == 0 {
		return nil
	}
	return entries.files[0]
}

func (tool scopedBundleTool) readFailure(ctx context.Context, workspace *os.Root, store, directory fs.FileInfo, err error) ToolDetection {
	location := bundleRecoveryPath(ctx, workspace, tool.directory, store, directory)
	hint := "请检查工作区目录，或选择其他工作区。"
	if location != "" {
		hint = tool.recoveryHint
	}
	return ToolDetection{
		Status: statusFailed, Path: location,
		Message: fmt.Sprintf("无法管理工作区 %s：%v。%s", tool.name, err, hint),
	}
}

func (tool scopedBundleTool) run(ctx context.Context, ic installContext, inspect func(context.Context, *os.Root) scopedBundleObservation, resolve func(context.Context, string) (scopedBundleRelease, error)) (ToolInstallStatus, string) {
	if ic.action == replaceAction {
		return installFailed, fmt.Sprintf("工作区 %s 不支持替换未知目录。", tool.name)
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
	state := inspectScopedBundleWithinBudget(ctx, workspace, inspect)
	switch state.result.Status {
	case statusNotFound, statusAvailable, statusExecutionBlocked:
	default:
		return installFailed, state.result.Message
	}
	entry := bundleDirectoryFromSnapshot(state.entries)
	confirmed := ic.observed.scopedToolInspection
	if (confirmed.entries.bin != nil && !sameScopedBinaryDir(state.entries.bin, confirmed.entries.bin)) ||
		!sameScopedBinaryDir(entry, bundleDirectoryFromSnapshot(confirmed.entries)) ||
		(state.result.Version != confirmed.result.Version || state.entryKey != confirmed.entryKey) {
		return installFailed, fmt.Sprintf("%s 安装状态已变化，请重新检测。", tool.name)
	}
	if ic.action == installAction && entry != nil {
		if state.result.Status == statusExecutionBlocked {
			return installNotDetected, state.result.Message
		}
		return installSucceeded, fmt.Sprintf("工作区已安装 %s。", tool.name)
	}
	if ic.action != installAction && entry == nil {
		return installFailed, fmt.Sprintf("当前工作区没有受管的 %s 安装。", tool.name)
	}

	i := &ic.service.installation
	verifyOld := func(ctx context.Context, root *os.Root, name string, expected fs.FileInfo) error {
		return verifyWorkspaceBundleTree(ctx, root, name, expected, state.tree, nil)
	}
	var store *os.Root
	if entry != nil {
		store, err = openBundleStoreForAction(ctx, workspace, state.entries.bin, false)
		if err != nil {
			return installFailed, err.Error()
		}
		defer store.Close()
		i.updateMessage(ic.job, fmt.Sprintf("正在核对现有 %s 目录…", tool.name))
		if err := verifyOld(ctx, store, tool.directory, entry); err != nil {
			return installFailed, tool.readFailure(ctx, workspace, state.entries.bin, entry, err).Message
		}
	}
	var release scopedBundleRelease
	if ic.action != uninstallAction {
		release, err = resolve(ctx, state.result.Version)
		if err != nil {
			return installFailed, err.Error()
		}
		if state.result.Version == release.version {
			current := inspectScopedBundleWithinBudget(ctx, workspace, inspect)
			if current.result.Status == statusFailed || current.result.Status == statusProjectUnavailable {
				return installFailed, current.result.Message
			}
			if !sameScopedBinaryDir(current.entries.bin, state.entries.bin) ||
				!sameScopedBinaryDir(bundleDirectoryFromSnapshot(current.entries), entry) ||
				current.result.Version != state.result.Version || current.entryKey != state.entryKey {
				return installFailed, fmt.Sprintf("检查更新期间 %s 安装已变化，请重新检测。", tool.name)
			}
			if current.result.Status == statusExecutionBlocked {
				return installNotDetected, current.result.Message
			}
			return installSucceeded, fmt.Sprintf("工作区的 %s %s 已是最新版本。", tool.name, current.result.Version)
		}
	}
	if store == nil {
		store, err = openBundleStoreForAction(ctx, workspace, state.entries.bin, true)
		if err != nil {
			return installFailed, err.Error()
		}
		defer store.Close()
	}
	stage, err := makeWorkspaceBundleStage(store, tool.directory)
	if err != nil {
		return installFailed, err.Error()
	}
	defer stage.finish(&ic.job.output)
	change := workspaceBundleChange{
		name: tool.directory, recordName: scopedRecordName(ic.tool, workspace), original: entry, verifyOld: verifyOld,
	}
	message := fmt.Sprintf("正在卸载 %s…", tool.name)
	if ic.action != uninstallAction {
		if err := stage.prepare(func(bundle *os.Root) error {
			prepared, err := release.prepare(stage.root, bundle)
			change.record, change.verifyPublished = prepared.record, prepared.verify
			return err
		}); err != nil {
			return installFailed, err.Error()
		}
		message = fmt.Sprintf("正在发布 %s…", tool.name)
	}

	recovery, committed, err := i.commitWorkspaceBundle(ctx, ic.job, workspace, stage, change, message)
	if committed {
		ic.service.invalidateGlobalBinaryTool(ic.tool)
	}
	if errors.Is(err, context.Canceled) && !committed {
		return installCanceled, "操作已取消。"
	}
	if err != nil {
		return installFailed, err.Error()
	}
	result := inspectScopedBundleWithinBudget(context.WithoutCancel(ctx), workspace, inspect).result
	if ic.action == uninstallAction && result.Status == statusNotFound {
		return installSucceeded, fmt.Sprintf("已从工作区卸载 %s。", tool.name) + recovery
	}
	if ic.action != uninstallAction && result.Status == statusAvailable && result.Version == release.version {
		return installSucceeded, fmt.Sprintf("工作区已安装 %s %s，文件校验通过。", tool.name, result.Version) + recovery
	}
	return installNotDetected, "目录操作已完成，复检未通过：" + result.Message + recovery
}

func inspectScopedBundleWithinBudget(ctx context.Context, workspace *os.Root, inspect func(context.Context, *os.Root) scopedBundleObservation) scopedBundleObservation {
	ctx, cancel := context.WithTimeout(ctx, scopedDetectionTimeout)
	defer cancel()
	return inspect(ctx, workspace)
}

func hashRequiredBundleFile(ctx context.Context, bundle *os.Root, h hash.Hash, rel string, executable bool) error {
	name := filepath.FromSlash(rel)
	for parent := filepath.Dir(name); parent != "."; parent = filepath.Dir(parent) {
		info, err := bundle.Lstat(parent)
		if err != nil || !info.IsDir() {
			return fmt.Errorf("随附目录 %s 缺失或不可用", parent)
		}
	}
	info, err := bundle.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || info.Size() == 0 || (executable && info.Mode().Perm()&0111 == 0) {
		return fmt.Errorf("入口 %s 缺失或不可用", rel)
	}
	return hashBundleEntry(ctx, bundle, h, rel, info, nil)
}
