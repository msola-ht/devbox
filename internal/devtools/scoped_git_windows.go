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

	"devbox/internal/configfile"
	"devbox/internal/projectdir"
)

const portableGitBundle = "git"
const portableGitEntry = `cmd\git.exe`

var scopedPortableGit = scopedBundleTool{
	name: "PortableGit", directory: portableGitBundle,
	recoveryHint: "可将整个 Git 目录移作备份，再重新检测和安装。",
}

type portableGitRecord struct {
	Version  string `json:"version"`
	Arch     string `json:"arch"`
	Identity string `json:"identity"`
	Entries  string `json:"entries"`
	Tree     string `json:"tree"`
}

type portableGitState struct {
	store, directory fs.FileInfo
	record           portableGitRecord
}

func inspectPortableGit(ctx context.Context, workspace *os.Root) scopedToolInspection {
	return inspectPortableGitState(ctx, workspace).scopedToolInspection
}

func inspectPortableGitState(ctx context.Context, workspace *os.Root) scopedBundleObservation {
	state, err := readPortableGit(ctx, workspace)
	var observation scopedBundleObservation
	if locationErr := projectdir.CheckLocationContext(ctx, workspace); locationErr != nil {
		observation.result = ToolDetection{Status: statusProjectUnavailable, Message: locationErr.Error()}
		return observation
	}
	if err != nil {
		observation.result = scopedPortableGit.readFailure(ctx, workspace, state.store, state.directory, err)
		return observation
	}
	observation.entries.bin = state.store
	if state.directory == nil {
		observation.result = ToolDetection{Status: statusNotFound, Message: "当前工作区未安装 PortableGit。"}
		return observation
	}
	observation.entries.files = []fs.FileInfo{state.directory}
	observation.entryKey = state.record.Identity + ":" + state.record.Entries + ":" + state.record.Tree
	observation.tree = state.record.Tree
	observation.result = ToolDetection{
		Status: statusAvailable, Version: state.record.Version,
		Path: filepath.Join(workspace.Name(), workspaceBundleStore, portableGitBundle, portableGitEntry),
	}
	return observation
}

func readPortableGit(ctx context.Context, workspace *os.Root) (portableGitState, error) {
	store, info, err := openBundleStore(ctx, workspace, false)
	if errors.Is(err, fs.ErrNotExist) {
		return portableGitState{}, nil
	}
	if err != nil {
		return portableGitState{}, err
	}
	defer store.Close()
	state := portableGitState{store: info}
	bundle, info, err := openVerifiedChild(store, portableGitBundle)
	if errors.Is(err, fs.ErrNotExist) {
		return state, nil
	}
	if err != nil {
		return state, err
	}
	defer bundle.Close()
	state.directory = info
	data, found, err := configfile.Read(scopedRecordName(toolGit, workspace))
	if err != nil {
		return state, err
	}
	if !found || json.Unmarshal(data, &state.record) != nil || state.record.Arch != portableGitArch() ||
		state.record.Identity == "" || state.record.Entries == "" || state.record.Tree == "" {
		return state, errors.New("该目录没有与当前平台匹配的 Devbox 安装记录")
	}
	if _, valid := parsePortableGitVersion(state.record.Version); !valid {
		return state, errors.New("PortableGit 安装记录版本无效")
	}
	return state, state.record.verifyEntries(ctx, store, portableGitBundle, bundle, info)
}

func (record portableGitRecord) verifyEntries(ctx context.Context, parent *os.Root, name string, bundle *os.Root, info fs.FileInfo) error {
	identity, err := projectdir.DirectoryIdentity(parent, name, info)
	if err != nil || identity != record.Identity {
		return errors.New("PortableGit 目录身份与安装记录不一致")
	}
	entries, err := portableGitEntryDigest(ctx, bundle, record.Arch)
	if err != nil {
		return err
	}
	if entries != record.Entries {
		return errors.New("PortableGit 或随附工具的关键文件已变化")
	}
	return projectdir.CheckLocationContext(ctx, bundle)
}

func (record portableGitRecord) verifyPublished(ctx context.Context, parent *os.Root, name string, expected fs.FileInfo) error {
	ctx, cancel := context.WithTimeout(ctx, scopedDetectionTimeout)
	defer cancel()
	bundle, info, err := openVerifiedChild(parent, name)
	if err != nil {
		return err
	}
	defer bundle.Close()
	if !os.SameFile(info, expected) {
		return errors.New("已发布的 PortableGit 目录已变化")
	}
	return record.verifyEntries(ctx, parent, name, bundle, info)
}

func portableGitEntryDigest(ctx context.Context, bundle *os.Root, arch string) (string, error) {
	native := portableGitRuntime(arch)
	paths := []string{
		portableGitEntry, filepath.Join(native, `bin\git.exe`),
		filepath.Join(native, `libexec\git-core\git-remote-https.exe`), `usr\bin\bash.exe`, portableGitMountTable,
	}
	digest := sha256.New()
	for _, name := range paths {
		if err := hashRequiredBundleFile(ctx, bundle, digest, filepath.ToSlash(name), false); err != nil {
			return "", err
		}
	}
	if err := checkPortableGitMountTable(bundle); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", digest.Sum(nil)), nil
}
