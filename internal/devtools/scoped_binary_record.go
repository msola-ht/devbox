package devtools

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"

	"devbox/internal/configfile"
	"devbox/internal/projectdir"
)

const scopedBinaryBin = ".local/bin"

const scopedBinaryExecutionBlockedMessage = "安装已通过校验，所在文件系统禁止执行。请选择允许运行程序的目录。"

var scopedUV = scopedBinaryTool{
	id:    toolUV,
	name:  "uv",
	names: uvBinaries,
}

var scopedRipgrep = scopedBinaryTool{
	id:    toolRG,
	name:  "ripgrep",
	names: []string{executableName("rg")},
}

var scopedJQ = scopedBinaryTool{id: toolJQ, name: "jq", names: []string{executableName("jq")}}

var scopedGH = scopedBinaryTool{id: toolGH, name: "GitHub CLI", names: []string{executableName("gh")}}

type scopedBinaryRecord struct {
	Version string   `json:"version"`
	OS      string   `json:"os"`
	Arch    string   `json:"arch"`
	Asset   string   `json:"asset,omitempty"`
	Digests []string `json:"sha256"`
}

type scopedBinaryState struct {
	scopedEntrySnapshot
	version          string
	asset            string
	executionBlocked bool
}

type scopedBinaryTool struct {
	id    InstallTool
	name  string
	names []string
}

func (tool scopedBinaryTool) recordName(root *os.Root) string {
	return scopedRecordName(tool.id, root)
}

func scopedRecordName(tool InstallTool, root *os.Root) string {
	return filepath.Join("scoped-"+string(tool), fmt.Sprintf("%x.json", sha256.Sum256([]byte(root.Name()))))
}

func (tool scopedBinaryTool) inspect(ctx context.Context, root *os.Root) scopedToolInspection {
	state, err := tool.read(ctx, root)
	first := state.firstFile()
	observed := scopedToolInspection{entries: state.scopedEntrySnapshot}
	if err == nil && state.version == "" && first >= 0 {
		observed.replaceDigests, err = tool.replacementDigests(ctx, root, state.scopedEntrySnapshot)
	}
	if locationErr := projectdir.CheckLocationContext(ctx, root); locationErr != nil {
		return scopedToolInspection{result: ToolDetection{Status: statusProjectUnavailable, Message: locationErr.Error()}}
	}
	if err != nil {
		return scopedToolInspection{result: ToolDetection{Status: statusFailed, Message: err.Error()}}
	}
	if first < 0 {
		observed.result = ToolDetection{
			Status:  statusNotFound,
			Message: fmt.Sprintf("当前工作区未安装 %s。", tool.name),
		}
		return observed
	}
	path := filepath.Join(root.Name(), scopedBinaryBin, tool.names[first])
	if state.version == "" {
		observed.result = ToolDetection{
			Status:  statusUnverified,
			Path:    path,
			Message: fmt.Sprintf("已有 %s 入口，来源待确认。可在管理中用官方版本替换。", filepath.Base(path)),
		}
		return observed
	}
	if state.executionBlocked {
		observed.result = ToolDetection{
			Status:  statusExecutionBlocked,
			Path:    path,
			Version: state.version,
			Message: scopedBinaryExecutionBlockedMessage,
		}
		return observed
	}
	observed.result = ToolDetection{Status: statusAvailable, Path: path, Version: state.version}
	return observed
}

func (state scopedBinaryState) firstFile() int {
	for index, entry := range state.files {
		if entry != nil {
			return index
		}
	}
	return -1
}

func (state scopedBinaryState) matches(other scopedBinaryState) bool {
	return state.version == other.version && state.asset == other.asset &&
		state.sameFiles(other.scopedEntrySnapshot)
}

type scopedEntrySnapshot struct {
	bin   fs.FileInfo
	files []fs.FileInfo
}

func (snapshot scopedEntrySnapshot) same(other scopedEntrySnapshot) bool {
	return snapshot.sameFiles(other) && sameScopedBinaryDir(snapshot.bin, other.bin)
}

func (snapshot scopedEntrySnapshot) sameFiles(other scopedEntrySnapshot) bool {
	if len(snapshot.files) != len(other.files) {
		return false
	}
	for index, file := range snapshot.files {
		current := other.files[index]
		if file == nil && current == nil {
			continue
		}
		if !sameScopedBinaryFile(file, current) {
			return false
		}
	}
	return true
}

func sameScopedBinaryDir(a, b fs.FileInfo) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.IsDir() && b.IsDir() && os.SameFile(a, b)
}

func sameScopedBinaryFile(a, b fs.FileInfo) bool {
	return a != nil && b != nil && os.SameFile(a, b) &&
		a.Mode() == b.Mode() && a.Size() == b.Size() && a.ModTime().Equal(b.ModTime())
}

func (tool scopedBinaryTool) files(ctx context.Context, root *os.Root) (scopedBinaryState, error) {
	state := scopedBinaryState{scopedEntrySnapshot: scopedEntrySnapshot{files: make([]fs.FileInfo, len(tool.names))}}
	for _, dir := range []string{".local", scopedBinaryBin} {
		if err := ctx.Err(); err != nil {
			return state, err
		}
		info, err := root.Lstat(dir)
		if errors.Is(err, fs.ErrNotExist) {
			return state, nil
		}
		if err != nil {
			return state, err
		}
		if !info.IsDir() {
			return state, fmt.Errorf("工作区中的 %s 必须是实际目录", dir)
		}
		if dir == scopedBinaryBin {
			state.bin = info
		}
	}
	for index, name := range tool.names {
		if err := ctx.Err(); err != nil {
			return state, err
		}
		info, err := root.Lstat(filepath.Join(scopedBinaryBin, name))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return state, err
		}
		if !info.Mode().IsRegular() {
			return state, fmt.Errorf("工作区中的 %s 必须是普通文件", name)
		}
		state.files[index] = info
	}
	return state, nil
}

func (tool scopedBinaryTool) read(ctx context.Context, root *os.Root) (scopedBinaryState, error) {
	state, err := tool.files(ctx, root)
	if err != nil {
		return state, err
	}
	if err := tool.verifyRecord(ctx, root, &state); err != nil {
		return state, err
	}
	current, err := tool.files(ctx, root)
	if err == nil && !state.scopedEntrySnapshot.same(current.scopedEntrySnapshot) {
		err = fmt.Errorf("校验期间 %s 入口已变化，请重新检测", tool.name)
	}
	return state, err
}

// Only replacement needs a content snapshot of files without a verified install record.
func (tool scopedBinaryTool) replacementDigests(ctx context.Context, root *os.Root, snapshot scopedEntrySnapshot) ([]string, error) {
	digests := make([]string, len(tool.names))
	for index, name := range tool.names {
		info := snapshot.files[index]
		if info == nil {
			continue
		}
		digest, _, err := scopedBinaryDigest(ctx, root, filepath.Join(scopedBinaryBin, name), info, false)
		if err != nil {
			return nil, fmt.Errorf("无法确认待替换入口 %s 的内容（%w）", name, err)
		}
		digests[index] = digest
	}
	current, err := tool.files(ctx, root)
	if err != nil {
		return nil, err
	}
	if !snapshot.same(current.scopedEntrySnapshot) {
		return nil, fmt.Errorf("校验期间 %s 入口已变化，请重新检测", tool.name)
	}
	return digests, ctx.Err()
}

func (tool scopedBinaryTool) verifyRecord(ctx context.Context, root *os.Root, state *scopedBinaryState) error {
	for _, info := range state.files {
		if info == nil {
			return nil
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	data, found, err := configfile.Read(tool.recordName(root))
	if err != nil {
		return err
	}
	var record scopedBinaryRecord
	if !found || json.Unmarshal(data, &record) != nil || record.Version == "" ||
		record.OS != runtime.GOOS || record.Arch != runtime.GOARCH || len(record.Digests) != len(tool.names) {
		return nil
	}
	for index, info := range state.files {
		if info.Size() <= 0 || info.Size() > maxBinarySize ||
			(runtime.GOOS != "windows" && info.Mode().Perm()&0111 == 0) {
			return nil
		}
		digest, blocked, err := scopedBinaryDigest(ctx, root, filepath.Join(scopedBinaryBin, tool.names[index]), info, true)
		if err != nil {
			return err
		}
		if digest != record.Digests[index] {
			return nil
		}
		state.executionBlocked = state.executionBlocked || blocked
	}
	state.version = record.Version
	state.asset = record.Asset
	return nil
}

func scopedBinaryDigest(ctx context.Context, root *os.Root, path string, expected fs.FileInfo, checkExecution bool) (string, bool, error) {
	if err := ctx.Err(); err != nil {
		return "", false, err
	}
	file, err := projectdir.OpenFileForCheck(root, path)
	if err != nil {
		return "", false, err
	}
	defer file.Close()
	if err := ctx.Err(); err != nil {
		return "", false, err
	}
	info, err := file.Stat()
	if err != nil {
		return "", false, err
	}
	if !sameScopedBinaryFile(info, expected) {
		return "", false, fmt.Errorf("校验期间 %s 已变化", path)
	}
	hash := sha256.New()
	read, err := copyBinaryFile(ctx, hash, io.LimitReader(file, info.Size()))
	if err != nil {
		return "", false, err
	}
	current, err := root.Lstat(path)
	if err != nil {
		return "", false, err
	}
	if read != info.Size() || !sameScopedBinaryFile(current, expected) {
		return "", false, fmt.Errorf("校验期间 %s 已变化", path)
	}
	var blocked bool
	if checkExecution {
		blocked, err = projectdir.ExecutionBlocked(file)
	}
	return fmt.Sprintf("%x", hash.Sum(nil)), blocked, err
}
