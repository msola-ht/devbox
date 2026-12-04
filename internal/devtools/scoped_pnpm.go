package devtools

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"devbox/internal/configfile"
	"devbox/internal/projectdir"
)

const pnpmBundleName = "pnpm"
const pnpmBundleRecoveryHint = "请恢复原文件并迁出额外内容，或将整个 .local/opt/pnpm 移作备份后重新检测并安装"

type pnpmBundleRecord struct {
	Version string `json:"version"`
	OS      string `json:"os"`
	Arch    string `json:"arch"`
	Entries string `json:"entries"`
	Tree    string `json:"tree"`
}

type pnpmBundleState struct {
	store, entry fs.FileInfo
	record       pnpmBundleRecord
	blocked      bool
}

func pnpmEntryName() string { return executableName("pnpm") }

// The local installation owns its version format, regardless of the active release line.
func parsePNPMVersion(raw string) ([3]uint64, bool) {
	var version [3]uint64
	parts := strings.Split(raw, ".")
	if len(parts) != len(version) {
		return version, false
	}
	for i, part := range parts {
		if len(part) > 1 && part[0] == '0' {
			return version, false
		}
		n, err := strconv.ParseUint(part, 10, 64)
		if err != nil {
			return version, false
		}
		version[i] = n
	}
	return version, true
}

func inspectPNPMBundle(ctx context.Context, workspace *os.Root) scopedToolInspection {
	state, err := readPNPMBundle(ctx, workspace)
	if locationErr := projectdir.CheckLocationContext(ctx, workspace); locationErr != nil {
		return scopedToolInspection{result: ToolDetection{Status: statusProjectUnavailable, Message: locationErr.Error()}}
	}
	base := filepath.Join(workspace.Name(), workspaceBundleStore, pnpmBundleName)
	if err != nil {
		location, message := pnpmBundleReadFailure(ctx, workspace, state, err)
		return scopedToolInspection{result: ToolDetection{Status: statusFailed, Path: location, Message: message}}
	}
	status, message := statusAvailable, ""
	if state.entry == nil {
		return scopedToolInspection{
			result:  ToolDetection{Status: statusNotFound, Message: "当前工作区未安装 pnpm。"},
			entries: scopedEntrySnapshot{bin: state.store},
		}
	}
	if state.blocked {
		status, message = statusExecutionBlocked, scopedBinaryExecutionBlockedMessage
	}
	return scopedToolInspection{
		result:  ToolDetection{Status: status, Version: state.record.Version, Path: filepath.Join(base, pnpmEntryName()), Message: message},
		entries: scopedEntrySnapshot{bin: state.store, files: []fs.FileInfo{state.entry}},
	}
}

func pnpmBundleReadFailure(ctx context.Context, workspace *os.Root, state pnpmBundleState, err error) (string, string) {
	if location := bundleRecoveryPath(ctx, workspace, pnpmBundleName, state.store, state.entry); location != "" {
		return location, fmt.Sprintf("无法管理工作区 pnpm：%v。%s。", err, pnpmBundleRecoveryHint)
	}
	return "", fmt.Sprintf("无法管理工作区 pnpm：%v。请检查工作区目录，或选择其他工作区。", err)
}

func readPNPMBundle(ctx context.Context, workspace *os.Root) (pnpmBundleState, error) {
	store, storeInfo, err := openBundleStore(ctx, workspace, false)
	if errors.Is(err, fs.ErrNotExist) {
		return pnpmBundleState{}, nil
	}
	if err != nil {
		return pnpmBundleState{}, err
	}
	defer store.Close()
	state := pnpmBundleState{store: storeInfo}
	bundle, info, err := openVerifiedChild(store, pnpmBundleName)
	if errors.Is(err, fs.ErrNotExist) {
		return state, nil
	}
	if err != nil {
		return state, err
	}
	defer bundle.Close()
	state.entry = info
	data, found, err := configfile.Read(scopedRecordName(toolPNPM, workspace))
	if err != nil {
		return state, err
	}
	if !found || json.Unmarshal(data, &state.record) != nil || state.record.Tree == "" ||
		state.record.OS != runtime.GOOS || state.record.Arch != runtime.GOARCH {
		return state, errors.New("该目录没有与当前平台匹配的 Devbox 安装记录")
	}
	if _, valid := parsePNPMVersion(state.record.Version); !valid {
		return state, errors.New("pnpm 的安装记录版本无效")
	}
	key, err := pnpmEntryDigest(ctx, bundle)
	if err != nil {
		return state, err
	}
	if key != state.record.Entries {
		return state, errors.New("pnpm 或随附工具的关键文件已变化")
	}
	file, err := projectdir.OpenFileForCheck(bundle, pnpmEntryName())
	if err != nil {
		return state, err
	}
	state.blocked, err = projectdir.ExecutionBlocked(file)
	return state, errors.Join(err, file.Close(), projectdir.CheckLocationContext(ctx, bundle))
}

func pnpmEntryDigest(ctx context.Context, bundle *os.Root) (string, error) {
	launcher := "dist/node-gyp-bin/node-gyp"
	if runtime.GOOS == "windows" {
		launcher += ".cmd"
	}
	h := sha256.New()
	for _, rel := range []string{pnpmEntryName(), launcher, "dist/node_modules/node-gyp/bin/node-gyp.js"} {
		for parent := path.Dir(rel); parent != "."; parent = path.Dir(parent) {
			info, err := bundle.Lstat(filepath.FromSlash(parent))
			if err != nil || !info.IsDir() {
				return "", fmt.Errorf("pnpm 随附目录 %s 缺失或不可用", parent)
			}
		}
		info, err := bundle.Lstat(filepath.FromSlash(rel))
		if err != nil || !info.Mode().IsRegular() || info.Size() == 0 ||
			(runtime.GOOS != "windows" && rel != "dist/node_modules/node-gyp/bin/node-gyp.js" && info.Mode().Perm()&0111 == 0) {
			return "", fmt.Errorf("pnpm 入口 %s 缺失或不可用", rel)
		}
		if err := hashBundleEntry(ctx, bundle, h, rel, info, nil); err != nil {
			return "", err
		}
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

type pnpmPreparedRelease struct {
	version string
	prepare func(stage, bundle *os.Root) error
}

func runScopedPNPM(ctx context.Context, ic installContext, release func(context.Context) (pnpmPreparedRelease, error)) (ToolInstallStatus, string) {
	if ic.action == replaceAction {
		return installFailed, "工作区 pnpm 不支持替换未知目录。"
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
	readCtx, stopRead := context.WithTimeout(ctx, scopedDetectionTimeout)
	state, err := readPNPMBundle(readCtx, workspace)
	if err != nil {
		_, message := pnpmBundleReadFailure(readCtx, workspace, state, err)
		stopRead()
		return installFailed, message
	}
	stopRead()
	var observedEntry fs.FileInfo
	if len(ic.observed.entries.files) != 0 {
		observedEntry = ic.observed.entries.files[0]
	}
	// Another managed tool can create the shared store without changing pnpm.
	if (ic.observed.entries.bin != nil && !sameScopedBinaryDir(state.store, ic.observed.entries.bin)) ||
		!sameScopedBinaryDir(state.entry, observedEntry) ||
		(state.entry != nil && ic.observed.result.Version != state.record.Version) {
		return installFailed, "pnpm 安装状态已变化，请重新检测。"
	}
	if ic.action == installAction && state.entry != nil {
		if state.blocked {
			return installNotDetected, scopedBinaryExecutionBlockedMessage
		}
		return installSucceeded, "工作区已安装 pnpm。"
	}
	if ic.action != installAction && state.entry == nil {
		return installFailed, "当前工作区没有受管的 pnpm 安装。"
	}

	i := &ic.service.installation
	verifyOld := func(ctx context.Context, root *os.Root, name string, expected fs.FileInfo) error {
		return verifyWorkspaceBundleTree(ctx, root, name, expected, state.record.Tree, nil)
	}
	var store *os.Root
	if state.entry != nil {
		store, err = openBundleStoreForAction(ctx, workspace, state.store, false)
		if err != nil {
			return installFailed, err.Error()
		}
		defer store.Close()
		i.updateMessage(ic.job, "正在核对现有 pnpm 目录…")
		if err := verifyOld(ctx, store, pnpmBundleName, state.entry); err != nil {
			_, message := pnpmBundleReadFailure(ctx, workspace, state, err)
			return installFailed, message
		}
	}

	var nextRelease pnpmPreparedRelease
	if ic.action != uninstallAction {
		nextRelease, err = release(ctx)
		if err != nil {
			return installFailed, fmt.Sprintf("无法查询 pnpm 发行版本：%v", err)
		}
		candidate, valid := parsePNPMVersion(nextRelease.version)
		if !valid {
			return installFailed, "pnpm 发行版本无效。"
		}
		if state.entry != nil {
			if state.record.Version == nextRelease.version {
				return recheckCurrentPNPM(ctx, workspace, state)
			}
			installed, _ := parsePNPMVersion(state.record.Version)
			if slices.Compare(candidate[:], installed[:]) < 0 {
				return installFailed, "发行版本低于已安装的 pnpm，已保留当前版本。"
			}
		}
	}
	if store == nil {
		store, err = openBundleStoreForAction(ctx, workspace, state.store, true)
		if err != nil {
			return installFailed, err.Error()
		}
		defer store.Close()
	}
	stage, err := makeWorkspaceBundleStage(store, pnpmBundleName)
	if err != nil {
		return installFailed, err.Error()
	}
	defer stage.finish(&ic.job.output)
	next := pnpmBundleRecord{Version: nextRelease.version, OS: runtime.GOOS, Arch: runtime.GOARCH}
	if nextRelease.prepare != nil {
		err := stage.prepare(func(bundle *os.Root) error {
			if err := nextRelease.prepare(stage.root, bundle); err != nil {
				return err
			}
			i.updateMessage(ic.job, "正在核对 pnpm 与随附工具…")
			return preparePNPMRecord(ctx, bundle, &next)
		})
		if err != nil {
			return installFailed, err.Error()
		}
	}
	message := "正在发布 pnpm…"
	if stage.prepared == nil {
		message = "正在卸载 pnpm…"
	}
	change := workspaceBundleChange{
		name: pnpmBundleName, recordName: scopedRecordName(toolPNPM, workspace), original: state.entry,
		verifyOld: verifyOld, record: next,
	}
	recovery, enteredCommit, err := i.commitWorkspaceBundle(ctx, ic.job, workspace, stage, change, message)
	if enteredCommit {
		ic.service.invalidateGlobalBinaryTool(toolPNPM)
	}
	if errors.Is(err, context.Canceled) && !enteredCommit {
		return installCanceled, "操作已取消。"
	}
	if err != nil {
		return installFailed, err.Error()
	}
	probeCtx, stopProbe := context.WithTimeout(context.WithoutCancel(ctx), scopedDetectionTimeout)
	defer stopProbe()
	result := inspectPNPMBundle(probeCtx, workspace).result
	if stage.prepared == nil && result.Status == statusNotFound {
		return installSucceeded, "已从工作区卸载 pnpm。" + recovery
	}
	if stage.prepared != nil && result.Status == statusAvailable && result.Version == next.Version {
		return installSucceeded, fmt.Sprintf("工作区已安装 pnpm %s，文件校验通过。", next.Version) + recovery
	}
	return installNotDetected, "目录操作已完成，复检未通过：" + result.Message + recovery
}

func recheckCurrentPNPM(ctx context.Context, workspace *os.Root, original pnpmBundleState) (ToolInstallStatus, string) {
	ctx, cancel := context.WithTimeout(ctx, scopedDetectionTimeout)
	defer cancel()
	current, err := readPNPMBundle(ctx, workspace)
	if err != nil {
		_, message := pnpmBundleReadFailure(ctx, workspace, current, err)
		return installFailed, message
	}
	if err := projectdir.CheckLocationContext(ctx, workspace); err != nil {
		return installFailed, err.Error()
	}
	if !sameScopedBinaryDir(current.entry, original.entry) || !sameScopedBinaryDir(current.store, original.store) ||
		current.record != original.record {
		return installFailed, "检查更新期间 pnpm 安装已变化，请重新检测。"
	}
	if current.blocked {
		return installNotDetected, scopedBinaryExecutionBlockedMessage
	}
	return installSucceeded, fmt.Sprintf("工作区的 pnpm %s 已是最新版本。", current.record.Version)
}

func preparePNPMRecord(ctx context.Context, bundle *os.Root, record *pnpmBundleRecord) error {
	file, err := projectdir.OpenFileForCheck(bundle, pnpmEntryName())
	if err != nil {
		return err
	}
	blocked, checkErr := projectdir.ExecutionBlocked(file)
	if checkErr == nil && blocked {
		checkErr = errors.New(scopedBinaryExecutionBlockedMessage)
	}
	if checkErr == nil {
		checkErr = checkPNPMExecutable(ctx, file)
	}
	err = errors.Join(checkErr, file.Close())
	if err != nil {
		return fmt.Errorf("当前 pnpm 发行包无法核验为适用于本机，现有安装未变更：%w", err)
	}
	record.Entries, err = pnpmEntryDigest(ctx, bundle)
	if err != nil {
		return err
	}
	checkCtx, cancel := context.WithTimeout(ctx, bundleTreeCheckTimeout)
	defer cancel()
	record.Tree, err = bundleTreeDigest(checkCtx, bundle, nil)
	return err
}
