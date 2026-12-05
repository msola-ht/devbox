package devtools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"devbox/internal/configfile"
	"devbox/internal/projectdir"
)

const venvInstanceFile = ".devbox-instance"

var errUnmanagedVenv = errors.New("现有 .venv 不受 Devbox 管理。请先备份并移开，再创建或恢复环境。")

type venvKeys struct {
	Config   string
	Entry    string
	Windowed string
}

type workspaceVenvRecord struct {
	Instance string   `json:"instance"`
	Build    string   `json:"build"`
	Version  string   `json:"version"`
	Base     string   `json:"base"`
	Keys     venvKeys `json:"keys"`
}

func (record workspaceVenvRecord) valid() bool {
	return record.Instance != "" && record.Build != "" && record.Version != "" && filepath.IsAbs(record.Base)
}

func (record workspaceVenvRecord) baseAvailable() bool {
	base, err := os.Stat(record.Base)
	return err == nil && base.Mode().IsRegular() && (runtime.GOOS == "windows" || base.Mode().Perm()&0111 != 0)
}

type workspaceVenvState struct {
	directory fs.FileInfo
	record    workspaceVenvRecord
}

func venvEntryName() string {
	if runtime.GOOS == "windows" {
		return filepath.Join("Scripts", "python.exe")
	}
	return filepath.Join("bin", "python")
}

func inspectWorkspacePython(ctx context.Context, workspace *os.Root) scopedToolInspection {
	state, err := readWorkspaceVenv(ctx, workspace)
	if locationErr := projectdir.CheckLocationContext(ctx, workspace); locationErr != nil {
		return scopedToolInspection{result: ToolDetection{Status: statusProjectUnavailable, Message: locationErr.Error()}}
	}
	if errors.Is(err, errUnmanagedVenv) {
		return scopedToolInspection{result: ToolDetection{Status: statusUnverified, Message: errUnmanagedVenv.Error()}}
	}
	if err != nil {
		return scopedToolInspection{result: ToolDetection{Status: statusFailed, Message: err.Error()}}
	}
	if state.directory == nil {
		return scopedToolInspection{result: ToolDetection{Status: statusNotFound, Message: "当前工作区没有 .venv。"}}
	}
	result := ToolDetection{
		Status: statusAvailable, Path: filepath.Join(workspace.Name(), workspaceVenv, venvEntryName()), Version: state.record.Version,
	}
	if !state.record.baseAvailable() {
		result.Status, result.Path = statusExecutionBlocked, ""
		result.Message = "此环境受 Devbox 管理，但基础解释器缺失或不可用。"
	}
	return scopedToolInspection{
		result: result, entries: scopedEntrySnapshot{files: []fs.FileInfo{state.directory}}, entryKey: state.record.Build,
	}
}

func readWorkspaceVenv(ctx context.Context, workspace *os.Root) (workspaceVenvState, error) {
	entry, err := workspace.Lstat(workspaceVenv)
	if errors.Is(err, fs.ErrNotExist) {
		return workspaceVenvState{}, nil
	}
	if err != nil {
		return workspaceVenvState{}, err
	}
	if !entry.IsDir() {
		return workspaceVenvState{}, errUnmanagedVenv
	}
	data, found, err := configfile.Read(scopedRecordName(toolPython, workspace))
	if err != nil {
		return workspaceVenvState{}, err
	}
	var record workspaceVenvRecord
	if !found || json.Unmarshal(data, &record) != nil || !record.valid() {
		return workspaceVenvState{}, errUnmanagedVenv
	}
	if err := record.verify(ctx, workspace, workspaceVenv, entry); err != nil {
		return workspaceVenvState{}, err
	}
	return workspaceVenvState{directory: entry, record: record}, nil
}

func (record workspaceVenvRecord) verify(ctx context.Context, parent *os.Root, name string, expected fs.FileInfo) error {
	root, info, err := openVerifiedChild(parent, name)
	if err != nil {
		return err
	}
	defer root.Close()
	if !os.SameFile(info, expected) {
		return errors.New(".venv 已变化，请重新检测。")
	}
	if err := record.verifyInstance(root); err != nil {
		return err
	}
	keys, err := readVenvKeys(ctx, root, record.Base)
	if err != nil || keys != record.Keys {
		return errUnmanagedVenv
	}
	return checkScopedBinaryDirectory(parent, name, expected)
}

func (record workspaceVenvRecord) verifyInstance(root *os.Root) error {
	instance, err := readVenvText(root, venvInstanceFile)
	if err != nil || instance != record.Instance {
		return errUnmanagedVenv
	}
	return nil
}

func (record workspaceVenvRecord) verifyRestored(ctx context.Context, parent *os.Root, name string, expected fs.FileInfo) error {
	if !record.baseAvailable() {
		return errors.New("备份的基础解释器不可用。")
	}
	return record.verify(ctx, parent, name, expected)
}

func readVenvText(root *os.Root, name string) (string, error) {
	info, err := root.Lstat(name)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() || info.Size() > 4096 {
		return "", errors.New("环境的配置或标识文件无效")
	}
	file, err := projectdir.OpenFileForCheck(root, name)
	if err != nil {
		return "", err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !sameScopedBinaryFile(info, opened) {
		return "", errors.New("环境的配置或标识文件已变化")
	}
	data, err := io.ReadAll(io.LimitReader(file, 4097))
	if int64(len(data)) != info.Size() {
		return "", errors.New("环境的配置或标识文件已变化")
	}
	return string(data), err
}

func writeVenvInstance(root *os.Root, instance string) error {
	file, err := root.OpenFile(venvInstanceFile, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, err = io.WriteString(file, instance)
	return errors.Join(err, file.Close())
}

func readVenvKeys(ctx context.Context, root *os.Root, base string) (venvKeys, error) {
	config, err := readVenvText(root, "pyvenv.cfg")
	if err != nil {
		return venvKeys{}, err
	}
	home := ""
	for line := range strings.SplitSeq(config, "\n") {
		key, value, _ := strings.Cut(line, "=")
		if strings.TrimSpace(key) == "home" {
			home = strings.TrimSpace(value)
		}
	}
	if !samePythonPath(home, filepath.Dir(base)) {
		return venvKeys{}, errors.New("虚拟环境未指向选定的基础构建")
	}
	entryName := venvEntryName()
	scripts, _, err := openVerifiedChild(root, filepath.Dir(entryName))
	if err != nil {
		return venvKeys{}, err
	}
	defer scripts.Close()
	keys := venvKeys{Config: config}
	if runtime.GOOS != "windows" {
		keys.Entry, err = scripts.Readlink("python")
		if err != nil || !samePythonPath(keys.Entry, base) {
			return venvKeys{}, errors.New("解释器入口未指向选定的基础构建")
		}
		return keys, nil
	}
	for _, launcher := range []struct {
		name   string
		digest *string
	}{
		{"python.exe", &keys.Entry}, {"pythonw.exe", &keys.Windowed},
	} {
		info, err := scripts.Lstat(launcher.name)
		if err != nil || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > maxBinarySize {
			return venvKeys{}, fmt.Errorf("虚拟环境启动器 %s 无效", launcher.name)
		}
		if *launcher.digest, _, err = scopedBinaryDigest(ctx, scripts, launcher.name, info, false); err != nil {
			return venvKeys{}, err
		}
	}
	return keys, nil
}

func samePythonPath(a, b string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(filepath.Clean(strings.TrimPrefix(a, `\\?\`)), filepath.Clean(strings.TrimPrefix(b, `\\?\`)))
	}
	return filepath.Clean(a) == filepath.Clean(b)
}

// copyPreparedVenv copies only the empty environment produced by the channel,
// without following links or allowing the channel to write into the workspace.
func copyPreparedVenv(ctx context.Context, prepared preparedVenv, dest *os.Root) error {
	source := prepared.root
	return fs.WalkDir(source.FS(), ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil || path == "." {
			return err
		}
		name := filepath.FromSlash(path)
		info, err := entry.Info()
		if err != nil {
			return err
		}
		switch {
		case info.IsDir():
			return dest.Mkdir(name, 0755)
		case info.Mode().IsRegular():
			sourceFile, err := projectdir.OpenFileForCheck(source, name)
			if err != nil {
				return err
			}
			defer sourceFile.Close()
			file, err := dest.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644|info.Mode().Perm()&0111)
			if err != nil {
				return err
			}
			_, err = copyBinaryFile(ctx, file, sourceFile)
			return errors.Join(err, file.Close())
		case info.Mode()&os.ModeSymlink != 0 && runtime.GOOS != "windows":
			target, err := source.Readlink(name)
			if err != nil {
				return err
			}
			series, _, _ := strings.Cut(strings.TrimPrefix(prepared.version, "3."), ".")
			allowed := path == "bin/python" && samePythonPath(target, prepared.base) ||
				(path == "bin/python3" || path == "bin/python3."+series) && target == "python" ||
				runtime.GOOS == "linux" && path == "lib64" && target == "lib"
			if allowed {
				return dest.Symlink(target, name)
			}
		}
		return fmt.Errorf("空环境包含不支持的入口：%s", name)
	})
}
