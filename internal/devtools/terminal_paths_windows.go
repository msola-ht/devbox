package devtools

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"devbox/internal/configfile"
)

type terminalBundle struct {
	tool      InstallTool
	name      string
	directory string
	entry     string
	links     map[string]string
	inspect   func(context.Context, *os.Root) scopedBundleObservation
}

type terminalBundleSnapshot struct {
	terminalBundle
	entries scopedEntrySnapshot
}

// WorkspaceTerminalPaths contains the directories managed by Devbox and the
// subset verified for the new terminal session.
type WorkspaceTerminalPaths struct {
	Managed  []string
	Verified []string
	bundles  []terminalBundleSnapshot
}

// InspectWorkspaceTerminalPaths checks active installations without using card caches or executing tools.
func InspectWorkspaceTerminalPaths(ctx context.Context, workspace *os.Root) (WorkspaceTerminalPaths, error) {
	nodeEntry, _, _ := nodeBundlePaths()
	bundles := []terminalBundle{
		{tool: toolGit, name: scopedPortableGit.name, directory: portableGitBundle, entry: portableGitEntry, inspect: inspectPortableGitState},
		{tool: toolNode, name: "Node.js 和 npm", directory: nodeBundleName, entry: nodeEntry, links: nodeReleaseLinks, inspect: inspectNodeBundleState},
		{tool: toolPNPM, name: scopedPNPMBundle.name, directory: pnpmBundleName, entry: pnpmEntryName(), inspect: inspectPNPMBundleState},
	}
	var paths WorkspaceTerminalPaths
	for _, bundle := range bundles {
		if err := ctx.Err(); err != nil {
			return WorkspaceTerminalPaths{}, err
		}
		dir := filepath.Dir(filepath.Join(workspace.Name(), workspaceBundleStore, bundle.directory, bundle.entry))
		paths.Managed = append(paths.Managed, dir)
		observed := bundle.inspect(ctx, workspace)
		switch observed.result.Status {
		case statusNotFound:
			_, found, err := configfile.Read(scopedRecordName(bundle.tool, workspace))
			if err != nil {
				return WorkspaceTerminalPaths{}, fmt.Errorf("无法读取 %s 的安装记录：%w", bundle.name, err)
			}
			if found {
				return WorkspaceTerminalPaths{}, fmt.Errorf("%s 的安装目录缺失。请先在开发工具页重新检测并处理该安装", bundle.name)
			}
		case statusAvailable:
			snapshot := terminalBundleSnapshot{terminalBundle: bundle, entries: observed.entries}
			if err := snapshot.verify(ctx, workspace, observed.tree); err != nil {
				return WorkspaceTerminalPaths{}, err
			}
			paths.Verified = append(paths.Verified, dir)
			paths.bundles = append(paths.bundles, snapshot)
		default:
			return WorkspaceTerminalPaths{}, fmt.Errorf("无法将 %s 加入工作区终端：%s", bundle.name, observed.result.Message)
		}
	}
	return paths, nil
}

// Recheck verifies the identities of provisioned directories just before launch.
func (paths WorkspaceTerminalPaths) Recheck(ctx context.Context, workspace *os.Root) error {
	for _, snapshot := range paths.bundles {
		if err := snapshot.verify(ctx, workspace, ""); err != nil {
			return err
		}
	}
	return nil
}

func (snapshot terminalBundleSnapshot) verify(ctx context.Context, workspace *os.Root, tree string) error {
	store, err := openBundleStoreForAction(ctx, workspace, snapshot.entries.bin, false)
	if err != nil {
		return fmt.Errorf("无法核验 %s 的工作区安装：%w", snapshot.name, err)
	}
	defer store.Close()
	expected := bundleDirectoryFromSnapshot(snapshot.entries)
	if tree != "" {
		if err := verifyWorkspaceBundleTree(ctx, store, snapshot.directory, expected, tree, snapshot.links); err != nil {
			return fmt.Errorf("无法核验 %s 的工作区安装：%w。请先在开发工具页重新检测", snapshot.name, err)
		}
		return nil
	}
	if err := checkScopedBinaryDirectory(store, snapshot.directory, expected); err != nil {
		return fmt.Errorf("无法使用 %s 的工作区安装：%w", snapshot.name, err)
	}
	return nil
}
