package devtools

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"devbox/internal/configfile"
	"devbox/internal/projectdir"
)

// WorkspacePythonBackup describes a verified saved environment, not an install candidate.
type WorkspacePythonBackup struct {
	ID        string `json:"id"`
	Version   string `json:"version"`
	SavedAt   int64  `json:"savedAt"`
	Available bool   `json:"available"`
	Deleting  bool   `json:"deleting"`
}

type workspacePythonBackupRecord struct {
	Venv             workspaceVenvRecord `json:"venv"`
	SavedAt          time.Time           `json:"savedAt"`
	DeletingIdentity string              `json:"deletingIdentity,omitempty"`
}

const (
	venvBackupPrefix        = ".devbox-venv-"
	pythonBackupOld         = "old"
	pythonBackupDeleting    = "deleting"
	pythonBackupReadTimeout = 2 * time.Second
)

func inspectWorkspacePythonBackups(ctx context.Context, workspace *os.Root, inspection *scopedToolInspection) {
	if inspection.result.Status == statusFailed || inspection.result.Status == statusProjectUnavailable {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, pythonBackupReadTimeout)
	defer cancel()
	backups, snapshots, err := listWorkspacePythonBackups(ctx, workspace)
	options := &WorkspacePythonOptions{Backups: backups}
	if err != nil {
		options.BackupMessage = "未能读取全部环境备份，可以重新检测。"
	}
	inspection.result.WorkspacePython = options
	inspection.relatedEntries = snapshots
}

func pythonBackupRecords(workspace *os.Root) string {
	return strings.TrimSuffix(scopedRecordName(toolPython, workspace), ".json") + "-backups"
}

func pythonBackupRecordName(workspace *os.Root, id string) string {
	return filepath.Join(pythonBackupRecords(workspace), id+".json")
}

func listWorkspacePythonBackups(ctx context.Context, workspace *os.Root) ([]WorkspacePythonBackup, map[string]scopedRelatedEntry, error) {
	backups := []WorkspacePythonBackup{}
	path, err := configfile.Path(pythonBackupRecords(workspace))
	if err != nil {
		return backups, nil, err
	}
	entries, err := os.ReadDir(path)
	if errors.Is(err, fs.ErrNotExist) {
		return backups, nil, nil
	}
	if err != nil {
		return backups, nil, err
	}
	snapshots := make(map[string]scopedRelatedEntry)
	for _, entry := range entries {
		if ctx.Err() != nil {
			break
		}
		id, ok := strings.CutSuffix(entry.Name(), ".json")
		if !ok || !entry.Type().IsRegular() || !strings.HasPrefix(id, venvBackupPrefix) {
			continue
		}
		backup, dir, err := openWorkspacePythonBackup(workspace, id)
		if err != nil {
			// Missing or modified directories must not become selectable.
			continue
		}
		_ = dir.parent.Close()
		deleting := dir.name == pythonBackupDeleting
		snapshots[id] = scopedRelatedEntry{dir.name, dir.info}
		backups = append(backups, WorkspacePythonBackup{
			ID: id, Version: backup.Venv.Version, SavedAt: backup.SavedAt.UnixMilli(),
			Available: !deleting && backup.Venv.baseAvailable(), Deleting: deleting,
		})
	}
	slices.SortStableFunc(backups, func(a, b WorkspacePythonBackup) int {
		return cmp.Compare(b.SavedAt, a.SavedAt)
	})
	return backups, snapshots, ctx.Err()
}

func openWorkspacePythonBackup(workspace *os.Root, id string) (workspacePythonBackupRecord, bundleDirectory, error) {
	var backup workspacePythonBackupRecord
	if !strings.HasPrefix(id, venvBackupPrefix) || filepath.Base(id) != id || !filepath.IsLocal(id) {
		return backup, bundleDirectory{}, errors.New("无效的环境备份。")
	}
	data, found, err := configfile.Read(pythonBackupRecordName(workspace, id))
	if err != nil {
		return backup, bundleDirectory{}, err
	}
	if !found || json.Unmarshal(data, &backup) != nil || !backup.Venv.valid() || backup.SavedAt.IsZero() {
		return backup, bundleDirectory{}, errors.New("这个环境备份已不存在或无法核验，请重新检测。")
	}
	parent, _, err := openVerifiedChild(workspace, id)
	if err != nil {
		return backup, bundleDirectory{}, err
	}
	slot := pythonBackupOld
	child, info, err := openVerifiedChild(parent, slot)
	if errors.Is(err, fs.ErrNotExist) {
		slot = pythonBackupDeleting
		child, info, err = openVerifiedChild(parent, slot)
	}
	if err != nil {
		_ = parent.Close()
		return backup, bundleDirectory{}, err
	}
	defer child.Close()
	if slot == pythonBackupOld {
		err = backup.Venv.verifyInstance(child)
	} else {
		var identity string
		identity, err = projectdir.DirectoryIdentity(parent, slot, info)
		if err == nil && (backup.DeletingIdentity == "" || identity != backup.DeletingIdentity) {
			err = errUnmanagedVenv
		}
	}
	if err != nil {
		_ = parent.Close()
		return backup, bundleDirectory{}, err
	}
	return backup, bundleDirectory{parent, slot, info}, nil
}

func removePythonBackupRecord(workspace *os.Root, id string) error {
	path, err := configfile.Path(pythonBackupRecordName(workspace, id))
	if err == nil {
		err = os.Remove(path)
	}
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

func finishPythonBackupUse(ctx context.Context, job *toolInstallJob, workspace *os.Root, id string, parent *os.Root) {
	info, err := parent.Stat(".")
	if err == nil && projectdir.CheckLocationContext(ctx, parent) == nil {
		_ = parent.Close()
		if checkScopedBinaryDirectory(workspace, id, info) == nil {
			// Only remove an empty container. Leftover files are never swept.
			_ = workspace.Remove(id)
		}
	}
	if err := removePythonBackupRecord(workspace, id); err != nil {
		fmt.Fprintf(&job.output, "无法清理备份记录：%v\n", err)
	}
}

func (i *toolInstallation) deleteWorkspacePythonBackup(ctx context.Context, job *toolInstallJob, workspace *os.Root, id string, backup workspacePythonBackupRecord, dir bundleDirectory) (ToolInstallStatus, string) {
	if err := errors.Join(projectdir.CheckLocationContext(ctx, workspace),
		projectdir.CheckLocationContext(ctx, dir.parent)); err != nil {
		return installFailed, err.Error()
	}
	if !i.closeCancellation(ctx, job, "正在删除环境备份…") {
		return installCanceled, ""
	}
	defer close(job.commitDone)
	ctx = context.WithoutCancel(ctx)
	if dir.name == pythonBackupOld {
		identity, err := projectdir.DirectoryIdentity(dir.parent, dir.name, dir.info)
		if err != nil {
			return installFailed, err.Error()
		}
		backup.DeletingIdentity = identity
		if err := configfile.Write(pythonBackupRecordName(workspace, id), backup); err != nil {
			return installFailed, "无法记录删除状态，未改动备份：" + err.Error()
		}
		moved, _, err := moveBundleIntoStage(dir.parent, dir.name, dir.parent, pythonBackupDeleting, dir.info)
		if err != nil {
			return installFailed, err.Error()
		}
		if err := backup.Venv.verify(ctx, dir.parent, pythonBackupDeleting, moved); err != nil {
			_, _, restoreErr := moveBundleIntoStage(dir.parent, pythonBackupDeleting, dir.parent, dir.name, moved)
			return installFailed, errors.Join(err, restoreErr).Error()
		}
	}
	if err := projectdir.RemoveVerifiedTree(dir.parent, pythonBackupDeleting, dir.info); err != nil {
		return installFailed, "尚未删完。关闭正在使用该环境的程序或处理提示后，可在列表里继续删除：" + err.Error()
	}
	finishPythonBackupUse(ctx, job, workspace, id, dir.parent)
	return installSucceeded, "已永久删除所选环境备份。"
}
