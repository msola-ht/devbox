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
	"regexp"
	"runtime"
	"strings"
	"time"

	"devbox/internal/configfile"
	"devbox/internal/projectdir"
)

const nodeBundleName = "node"
const nodeBundleRecoveryHint = "请恢复原文件并迁出额外内容，或将整个 .local/opt/node 移作备份后重新检测并安装"

// WorkspaceNodeOptions describes the installable LTS lines and the local previous version.
type WorkspaceNodeOptions struct {
	Majors          []int            `json:"majors"`
	DefaultMajor    int              `json:"defaultMajor"`
	PreviousVersion string           `json:"previousVersion,omitempty"`
	PreviousIssue   *NodeBackupIssue `json:"previousIssue,omitempty"`
}

// NodeBackupIssue describes why an earlier runtime cannot be restored.
type NodeBackupIssue struct {
	Message string `json:"message"`
	Path    string `json:"path,omitempty"`
}

type nodeBundleRecord struct {
	nodeBundleFiles
	Previous *nodeBundleBackup `json:"previous,omitempty"`
}

type nodeBundleFiles struct {
	Version string `json:"version"`
	NPM     string `json:"npm"`
	Asset   string `json:"asset"`
	Entries string `json:"entries"`
	Tree    string `json:"tree"`
}

func (f nodeBundleFiles) valid() bool {
	return knownNodeMajor(parseNodeVersion(f.Version)[0]) && javascriptVersion.MatchString(f.NPM) &&
		f.Asset == "node-"+f.Version+nodeAssetSuffix() && f.Tree != "" && f.Entries != ""
}

type nodeBundleBackup struct {
	Stage string          `json:"stage"`
	Files nodeBundleFiles `json:"files"`
}

type nodeBackupFailure struct {
	key string
	err error
}

var nodeBackupStage = regexp.MustCompile(`^\.devbox-node-[A-Z2-7]{26,}$`)

func (b *nodeBundleBackup) key() string {
	return b.Stage + "/" + b.Files.Tree
}

func (b *nodeBundleBackup) open(store *os.Root) (bundleDirectory, error) {
	if b == nil || !nodeBackupStage.MatchString(b.Stage) || !b.Files.valid() {
		return bundleDirectory{}, errors.New("没有可核验的上一套 Node.js 运行时")
	}
	stage, _, err := openVerifiedChild(store, b.Stage)
	if err != nil {
		return bundleDirectory{}, err
	}
	previous, info, err := openVerifiedChild(stage, "old")
	if err != nil {
		_ = stage.Close()
		return bundleDirectory{}, err
	}
	_ = previous.Close()
	return bundleDirectory{parent: stage, name: "old", info: info}, nil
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

func inspectNodeBundle(ctx context.Context, workspace *os.Root) scopedToolInspection {
	return inspectNodeBundleState(ctx, workspace).scopedToolInspection
}

func inspectNodeBundleState(ctx context.Context, workspace *os.Root) scopedBundleObservation {
	state, err := readNodeBundle(ctx, workspace)
	var observed scopedBundleObservation
	if locationErr := projectdir.CheckLocationContext(ctx, workspace); locationErr != nil {
		observed.result = ToolDetection{Status: statusProjectUnavailable, Message: locationErr.Error()}
		return observed
	}
	if err != nil {
		location, message := nodeBundleReadFailure(ctx, workspace, state, err)
		observed.result = ToolDetection{Status: statusFailed, Path: location, Message: message}
		return observed
	}
	if state.entry == nil {
		observed.result = ToolDetection{Status: statusNotFound, Message: "当前工作区未安装 Node.js 和 npm。"}
		return observed
	}
	nodePath, npmPath, _ := nodeBundlePaths()
	base := filepath.Join(workspace.Name(), workspaceBundleStore, nodeBundleName)
	status, message := statusAvailable, ""
	if state.blocked {
		status, message = statusExecutionBlocked, scopedBinaryExecutionBlockedMessage
	}
	observed.scopedToolInspection = scopedToolInspection{
		result:     ToolDetection{Status: status, Version: state.record.Version, Path: filepath.Join(base, nodePath), Message: message},
		companion:  ToolDetection{Status: status, Version: state.record.NPM, Path: filepath.Join(base, npmPath), Message: message},
		entries:    scopedEntrySnapshot{bin: state.store, files: []fs.FileInfo{state.entry}},
		entryKey:   state.record.Tree,
		nodeBackup: state.record.Previous,
	}
	observed.tree = state.record.Tree
	return observed
}

func (s *Service) inspectWorkspaceNodeBackup(ctx context.Context, target installTarget, workspace *os.Root, inspection *scopedToolInspection, refresh bool) {
	previous := inspection.nodeBackup
	if previous == nil || inspection.result.Status != statusAvailable {
		return
	}
	probeCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	options := &WorkspaceNodeOptions{}
	inspection.result.WorkspaceNode = options
	store, err := openBundleStoreForAction(probeCtx, workspace, inspection.entries.bin, false)
	if err != nil {
		options.PreviousIssue = &NodeBackupIssue{Message: fmt.Sprintf("无法查看上一套 Node.js 运行时：%v", err)}
		return
	}
	defer store.Close()
	saved, err := previous.open(store)
	if err == nil {
		defer saved.parent.Close()
		err = projectdir.CheckLocationContext(probeCtx, saved.parent)
	}
	if err != nil {
		options.PreviousIssue = &NodeBackupIssue{Message: fmt.Sprintf("无法查看上一套 Node.js 运行时：%v", err)}
		return
	}
	key := previous.key()
	value, _ := s.nodeBackupFailures.Load(target)
	if failure, ok := value.(*nodeBackupFailure); ok && failure.key == key {
		if refresh {
			err = verifyWorkspaceBundleTree(ctx, saved.parent, saved.name, saved.info, previous.Files.Tree, nodeReleaseLinks)
			if err == nil {
				s.nodeBackupFailures.CompareAndDelete(target, failure)
			}
		} else {
			err = failure.err
		}
		if err != nil {
			pathCtx, cancelPath := context.WithTimeout(ctx, 2*time.Second)
			defer cancelPath()
			options.PreviousIssue = &NodeBackupIssue{
				Message: fmt.Sprintf("上一套 Node.js 运行时无法切回：%v", err),
				Path:    bundleRecoveryPath(pathCtx, workspace, filepath.Join(previous.Stage, saved.name), inspection.entries.bin, saved.info),
			}
			return
		}
	}
	inspection.relatedEntries = map[string]scopedRelatedEntry{
		key: {slot: saved.name, info: saved.info},
	}
	options.PreviousVersion = previous.Files.Version
}

func (s *Service) rememberNodeBackupFailure(target installTarget, previous *nodeBundleBackup, err error) {
	if !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
		s.nodeBackupFailures.Store(target, &nodeBackupFailure{key: previous.key(), err: err})
	}
}

func nodeBundleReadFailure(ctx context.Context, workspace *os.Root, state nodeBundleState, err error) (string, string) {
	message := fmt.Sprintf("无法管理工作区 Node.js 和 npm：%v。现有内容已保留。", err)
	if location := bundleRecoveryPath(ctx, workspace, nodeBundleName, state.store, state.entry); location != "" {
		return location, fmt.Sprintf("%s%s。", message, nodeBundleRecoveryHint)
	}
	return "", message
}

type nodeBundleState struct {
	store   fs.FileInfo
	entry   fs.FileInfo
	record  nodeBundleRecord
	blocked bool
}

func readNodeBundle(ctx context.Context, workspace *os.Root) (nodeBundleState, error) {
	store, storeInfo, err := openBundleStore(ctx, workspace, false)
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
	if !found || json.Unmarshal(data, &state.record) != nil || !state.record.nodeBundleFiles.valid() {
		return state, errors.New("该目录没有与当前平台匹配的 Devbox 安装记录")
	}
	key, err := nodeEntryDigest(ctx, bundle)
	if err != nil {
		return state, fmt.Errorf("无法校验 Node.js 或 npm 入口：%w", err)
	}
	if key != state.record.Entries {
		return state, errors.New("Node.js 或 npm 入口已变化")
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
		if err := hashBundleEntry(ctx, bundle, h, rel, info, nodeReleaseLinks); err != nil {
			return "", err
		}
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

func nodeTreeDigest(ctx context.Context, bundle *os.Root) (string, error) {
	return bundleTreeDigest(ctx, bundle, nodeReleaseLinks)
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
