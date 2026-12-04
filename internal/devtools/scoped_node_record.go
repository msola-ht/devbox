package devtools

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"devbox/internal/configfile"
	"devbox/internal/projectdir"
)

const nodeStoreDirectory = ".local/opt"
const nodeBundleName = "node"
const nodeBundleRecoveryHint = "请恢复原文件并迁出额外内容，或将整个 .local/opt/node 移作备份后重新检测并安装"

type nodeBundleRecord struct {
	Version string `json:"version"`
	NPM     string `json:"npm"`
	Asset   string `json:"asset"`
	Entries string `json:"entries"`
	Tree    string `json:"tree"`
}

func nodeBundlePaths() (node, npm, packageRoot string) {
	if runtime.GOOS == "windows" {
		return "node.exe", "npm.cmd", "node_modules/npm"
	}
	return "bin/node", "bin/npm", "lib/node_modules/npm"
}

func nodeRecordName(workspace *os.Root) string {
	return scopedRecordName(toolNode, workspace)
}

// openVerifiedChild refuses links and checks the directory opened under the
// parent still has the identity of the named entry.
func openVerifiedChild(parent *os.Root, name string) (*os.Root, fs.FileInfo, error) {
	info, err := parent.Lstat(name)
	if err != nil {
		return nil, nil, err
	}
	if !info.IsDir() {
		return nil, nil, fmt.Errorf("%s 不是可管理的普通目录", filepath.Join(parent.Name(), name))
	}
	child, err := parent.OpenRoot(name)
	if err != nil {
		return nil, nil, err
	}
	opened, err := child.Stat(".")
	if err == nil && !os.SameFile(opened, info) {
		err = fmt.Errorf("目录 %s 已变化，请重新检测", child.Name())
	}
	if err != nil {
		_ = child.Close()
		return nil, nil, err
	}
	return child, opened, nil
}

func openNodeStore(ctx context.Context, workspace *os.Root, create bool) (*os.Root, fs.FileInfo, error) {
	if err := projectdir.CheckLocationContext(ctx, workspace); err != nil {
		return nil, nil, err
	}
	if create {
		if err := mkdirNodeStorePart(workspace, ".local"); err != nil {
			return nil, nil, err
		}
	}
	local, _, err := openVerifiedChild(workspace, ".local")
	if err != nil {
		return nil, nil, err
	}
	defer local.Close()
	if create {
		if err := projectdir.CheckLocationContext(ctx, local); err != nil {
			return nil, nil, err
		}
		if err := mkdirNodeStorePart(local, "opt"); err != nil {
			return nil, nil, err
		}
	}
	return openVerifiedChild(local, "opt")
}

func mkdirNodeStorePart(root *os.Root, name string) error {
	if err := root.Mkdir(name, 0755); err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}
	return nil
}

func inspectNodeBundle(ctx context.Context, workspace *os.Root) scopedToolInspection {
	state, err := readNodeBundle(ctx, workspace)
	if locationErr := projectdir.CheckLocationContext(ctx, workspace); locationErr != nil {
		return scopedToolInspection{result: ToolDetection{Status: statusProjectUnavailable, Message: locationErr.Error()}}
	}
	if err != nil {
		location := filepath.Join(workspace.Name(), nodeStoreDirectory, nodeBundleName)
		return scopedToolInspection{result: ToolDetection{Status: statusFailed, Path: location,
			Message: fmt.Sprintf("无法管理工作区 Node.js 和 npm：%v。现有内容已保留。", err)}}
	}
	if state.entry == nil {
		return scopedToolInspection{result: ToolDetection{Status: statusNotFound, Message: "当前工作区未安装 Node.js 和 npm。"}}
	}
	nodePath, npmPath, _ := nodeBundlePaths()
	base := filepath.Join(workspace.Name(), nodeStoreDirectory, nodeBundleName)
	status, message := statusAvailable, ""
	if state.blocked {
		status, message = statusExecutionBlocked, scopedBinaryExecutionBlockedMessage
	}
	return scopedToolInspection{
		result:    ToolDetection{Status: status, Version: state.record.Version, Path: filepath.Join(base, nodePath), Message: message},
		companion: ToolDetection{Status: status, Version: state.record.NPM, Path: filepath.Join(base, npmPath), Message: message},
		entries:   scopedEntrySnapshot{bin: state.store, files: []fs.FileInfo{state.entry}},
	}
}

type nodeBundleState struct {
	store   fs.FileInfo
	entry   fs.FileInfo
	record  nodeBundleRecord
	blocked bool
}

func readNodeBundle(ctx context.Context, workspace *os.Root) (nodeBundleState, error) {
	store, storeInfo, err := openNodeStore(ctx, workspace, false)
	if errors.Is(err, fs.ErrNotExist) {
		return nodeBundleState{}, nil
	}
	if err != nil {
		return nodeBundleState{}, err
	}
	defer store.Close()
	state := nodeBundleState{store: storeInfo}
	bundle, info, err := openVerifiedChild(store, nodeBundleName)
	if errors.Is(err, fs.ErrNotExist) {
		return state, nil
	}
	if err != nil {
		return state, err
	}
	defer bundle.Close()
	state.entry = info
	data, found, err := configfile.Read(nodeRecordName(workspace))
	if err != nil {
		return state, err
	}
	if !found || json.Unmarshal(data, &state.record) != nil || state.record.Tree == "" ||
		!nodeReleaseVersion.MatchString(state.record.Version) || !javascriptVersion.MatchString(state.record.NPM) ||
		state.record.Asset != "node-"+state.record.Version+nodeAssetSuffix() {
		return state, fmt.Errorf("该目录没有与当前平台匹配的 Devbox 安装记录。%s", nodeBundleRecoveryHint)
	}
	key, err := nodeEntryDigest(ctx, bundle)
	if err != nil {
		return state, fmt.Errorf("无法校验 Node.js 或 npm 入口：%w。%s", err, nodeBundleRecoveryHint)
	}
	if key != state.record.Entries {
		return state, fmt.Errorf("Node.js 或 npm 入口已变化。%s", nodeBundleRecoveryHint)
	}
	nodePath, _, _ := nodeBundlePaths()
	file, err := projectdir.OpenFileForCheck(bundle, nodePath)
	if err != nil {
		return state, err
	}
	state.blocked, err = projectdir.ExecutionBlocked(file)
	file.Close()
	return state, errors.Join(err, projectdir.CheckLocationContext(ctx, bundle))
}

func nodeEntryDigest(ctx context.Context, bundle *os.Root) (string, error) {
	node, npm, packageRoot := nodeBundlePaths()
	npx := "bin/npx"
	if runtime.GOOS == "windows" {
		npx = "npx.cmd"
	}
	entries := []string{node, npm, npx, packageRoot + "/package.json", packageRoot + "/bin/npm-cli.js", packageRoot + "/bin/npx-cli.js"}
	if runtime.GOOS == "windows" {
		entries = append(entries, "npm", "npx")
	}
	h := sha256.New()
	for _, rel := range entries {
		info, err := bundle.Lstat(rel)
		if err != nil {
			return "", err
		}
		if nodeReleaseLinks[rel] != "" {
			if info.Mode()&fs.ModeSymlink == 0 {
				return "", fmt.Errorf("%s 不是发行包预期的入口链接", rel)
			}
		} else if !info.Mode().IsRegular() || info.Size() == 0 ||
			(rel == node && runtime.GOOS != "windows" && info.Mode().Perm()&0111 == 0) {
			return "", fmt.Errorf("%s 不是可用的运行时文件", rel)
		}
		if err := hashNodeEntry(ctx, bundle, h, rel, info); err != nil {
			return "", err
		}
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

func nodeTreeDigest(ctx context.Context, bundle *os.Root) (string, error) {
	h := sha256.New()
	err := fs.WalkDir(bundle.FS(), ".", func(rel string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := e.Info()
		if err != nil {
			return err
		}
		return hashNodeEntry(ctx, bundle, h, rel, info)
	})
	return fmt.Sprintf("%x", h.Sum(nil)), err
}

func hashNodeEntry(ctx context.Context, bundle *os.Root, h hash.Hash, rel string, info fs.FileInfo) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	var value string
	var err error
	switch {
	case info.IsDir():
	case info.Mode().IsRegular():
		value, _, err = scopedBinaryDigest(ctx, bundle, filepath.FromSlash(rel), info, false)
	case info.Mode()&fs.ModeSymlink != 0:
		value, err = bundle.Readlink(filepath.FromSlash(rel))
		if err == nil && (nodeReleaseLinks[rel] == "" || nodeReleaseLinks[rel] != value) {
			err = errors.New("存在未知的运行时链接")
		}
	default:
		err = errors.New("存在特殊文件")
	}
	if err != nil {
		return fmt.Errorf("检查 %s：%w", rel, err)
	}
	mode := info.Mode().Type()
	if runtime.GOOS != "windows" {
		mode |= info.Mode().Perm() & 0111
	}
	fmt.Fprintf(h, "%q %d %q\n", rel, mode, value)
	return nil
}

func readBundledNPMVersion(bundle *os.Root) (string, error) {
	_, _, packageRoot := nodeBundlePaths()
	data, err := bundle.ReadFile(packageRoot + "/package.json")
	if err != nil {
		return "", err
	}
	var manifest struct {
		Name    string `json:"name"`
		Version string `json:"version"`
	}
	if json.Unmarshal(data, &manifest) != nil || manifest.Name != "npm" || !javascriptVersion.MatchString(manifest.Version) {
		return "", errors.New("官方发行包的 npm 版本无效")
	}
	return strings.TrimPrefix(manifest.Version, "v"), nil
}
