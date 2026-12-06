package devtools

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"devbox/internal/configfile"
	"devbox/internal/projectdir"
)

const pnpmBundleName = "pnpm"

var scopedPNPMBundle = scopedBundleTool{
	name: "pnpm", directory: pnpmBundleName,
	recoveryHint: "请恢复原文件并迁出额外内容，或将整个 .local/opt/pnpm 移作备份后重新检测并安装。",
}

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
	return inspectPNPMBundleState(ctx, workspace).scopedToolInspection
}

func inspectPNPMBundleState(ctx context.Context, workspace *os.Root) scopedBundleObservation {
	state, err := readPNPMBundle(ctx, workspace)
	var observation scopedBundleObservation
	if locationErr := projectdir.CheckLocationContext(ctx, workspace); locationErr != nil {
		observation.result = ToolDetection{Status: statusProjectUnavailable, Message: locationErr.Error()}
		return observation
	}
	if err != nil {
		observation.result = scopedPNPMBundle.readFailure(ctx, workspace, state.store, state.entry, err)
		return observation
	}
	observation.entries.bin = state.store
	if state.entry == nil {
		observation.result = ToolDetection{Status: statusNotFound, Message: "当前工作区未安装 pnpm。"}
		return observation
	}
	status, message := statusAvailable, ""
	if state.blocked {
		status, message = statusExecutionBlocked, scopedBinaryExecutionBlockedMessage
	}
	observation.entries.files = []fs.FileInfo{state.entry}
	observation.result = ToolDetection{
		Status: status, Version: state.record.Version, Message: message,
		Path: filepath.Join(workspace.Name(), workspaceBundleStore, pnpmBundleName, pnpmEntryName()),
	}
	observation.entryKey = state.record.Entries + ":" + state.record.Tree
	observation.tree = state.record.Tree
	return observation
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
	const nodeGypScript = "dist/node_modules/node-gyp/bin/node-gyp.js"
	for _, rel := range []string{pnpmEntryName(), launcher, nodeGypScript} {
		if err := hashRequiredBundleFile(ctx, bundle, h, rel, runtime.GOOS != "windows" && rel != nodeGypScript); err != nil {
			return "", err
		}
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

func preparePNPMRecord(ctx context.Context, bundle *os.Root, version string) (pnpmBundleRecord, error) {
	file, err := projectdir.OpenFileForCheck(bundle, pnpmEntryName())
	if err != nil {
		return pnpmBundleRecord{}, err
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
		return pnpmBundleRecord{}, fmt.Errorf("当前 pnpm 发行包无法核验为适用于本机，现有安装未变更：%w", err)
	}
	record := pnpmBundleRecord{Version: version, OS: runtime.GOOS, Arch: runtime.GOARCH}
	record.Entries, err = pnpmEntryDigest(ctx, bundle)
	if err != nil {
		return pnpmBundleRecord{}, err
	}
	checkCtx, cancel := context.WithTimeout(ctx, bundleTreeCheckTimeout)
	defer cancel()
	record.Tree, err = bundleTreeDigest(checkCtx, bundle, nil)
	return record, err
}
