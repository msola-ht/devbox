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

const scopedUVBin = ".local/bin"

type scopedUVRecord struct {
	Version string    `json:"version"`
	OS      string    `json:"os"`
	Arch    string    `json:"arch"`
	Digests [2]string `json:"sha256"`
}

type scopedUVState struct {
	bin              fs.FileInfo
	files            [2]fs.FileInfo
	version          string
	executionBlocked bool
}

func scopedUVNames() [2]string {
	uv, uvx := uvBinaryNames()
	return [2]string{uv, uvx}
}

func scopedUVRecordName(root *os.Root) string {
	return filepath.Join("scoped-uv", fmt.Sprintf("%x.json", sha256.Sum256([]byte(root.Name()))))
}

func (state scopedUVState) hasFiles() bool {
	return state.files[0] != nil || state.files[1] != nil
}

func (state scopedUVState) matches(other scopedUVState) bool {
	return state.version == other.version && state.sameFiles(other)
}

func (state scopedUVState) sameFiles(other scopedUVState) bool {
	for index, file := range state.files {
		current := other.files[index]
		if file == nil && current == nil {
			continue
		}
		if !sameScopedUVFile(file, current) {
			return false
		}
	}
	return true
}

func sameScopedUVDir(a, b fs.FileInfo) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.IsDir() && b.IsDir() && os.SameFile(a, b)
}

func sameScopedUVFile(a, b fs.FileInfo) bool {
	return a != nil && b != nil && os.SameFile(a, b) &&
		a.Mode() == b.Mode() && a.Size() == b.Size() && a.ModTime().Equal(b.ModTime())
}

func scopedUVFiles(root *os.Root) (scopedUVState, error) {
	var state scopedUVState
	for _, dir := range []string{".local", scopedUVBin} {
		info, err := root.Lstat(dir)
		if errors.Is(err, fs.ErrNotExist) {
			return state, nil
		}
		if err != nil {
			return state, err
		}
		if !info.IsDir() {
			return state, fmt.Errorf("指定目录中的 %s 必须是实际目录", dir)
		}
		if dir == scopedUVBin {
			state.bin = info
		}
	}
	names := scopedUVNames()
	for index, name := range names {
		info, err := root.Lstat(filepath.Join(scopedUVBin, name))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return state, err
		}
		if !info.Mode().IsRegular() {
			return state, fmt.Errorf("指定目录中的 %s 必须是普通文件", name)
		}
		state.files[index] = info
	}
	return state, nil
}

func readScopedUV(ctx context.Context, root *os.Root) (scopedUVState, error) {
	state, err := scopedUVFiles(root)
	if err != nil {
		return state, err
	}
	if state.files[0] == nil || state.files[1] == nil {
		return state, nil
	}
	data, found, err := configfile.Read(scopedUVRecordName(root))
	if err != nil {
		return state, err
	}
	var record scopedUVRecord
	if !found || json.Unmarshal(data, &record) != nil || record.Version == "" ||
		record.OS != runtime.GOOS || record.Arch != runtime.GOARCH {
		return state, nil
	}
	names := scopedUVNames()
	for index, info := range state.files {
		if info.Size() <= 0 || info.Size() > maxUVBinarySize ||
			(runtime.GOOS != "windows" && info.Mode().Perm()&0111 == 0) {
			return state, nil
		}
		digest, blocked, err := scopedUVDigest(ctx, root, filepath.Join(scopedUVBin, names[index]), info)
		if err != nil {
			return state, err
		}
		if digest != record.Digests[index] {
			return state, nil
		}
		state.executionBlocked = state.executionBlocked || blocked
	}
	state.version = record.Version
	return state, nil
}

func scopedUVDigest(ctx context.Context, root *os.Root, path string, expected fs.FileInfo) (string, bool, error) {
	file, err := root.Open(path)
	if err != nil {
		return "", false, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return "", false, err
	}
	if !sameScopedUVFile(info, expected) {
		return "", false, fmt.Errorf("校验期间 %s 已变化", path)
	}
	hash := sha256.New()
	reader := io.LimitReader(file, maxUVBinarySize+1)
	buffer := make([]byte, 64<<10)
	for {
		if err := ctx.Err(); err != nil {
			return "", false, err
		}
		n, err := reader.Read(buffer)
		_, _ = hash.Write(buffer[:n])
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", false, err
		}
	}
	current, err := root.Lstat(path)
	if err != nil {
		return "", false, err
	}
	if !sameScopedUVFile(current, expected) {
		return "", false, fmt.Errorf("校验期间 %s 已变化", path)
	}
	blocked, err := projectdir.ExecutionBlocked(file)
	return fmt.Sprintf("%x", hash.Sum(nil)), blocked, err
}
