package devtools

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"devbox/internal/projectdir"
)

const workspaceVenv = ".venv"

// WorkspacePythonCandidate identifies one build offered by a workspace channel.
type WorkspacePythonCandidate struct {
	ID      string `json:"id"`
	Series  string `json:"series"`
	Version string `json:"version"`
}

// WorkspacePythonOptions describes creation and switching independently of ownership.
type WorkspacePythonOptions struct {
	Candidates []WorkspacePythonCandidate `json:"candidates"`
	Message    string                     `json:"message"`
}

type workspacePythonChannel struct {
	id      InstallChannel
	options func(context.Context, *Service, string, bool) ([]WorkspacePythonCandidate, string)
	prepare func(context.Context, *toolInstallation, *toolInstallJob, *os.Root, *os.Root, string) (preparedVenv, error)
}

type preparedVenv struct {
	root          *os.Root
	version, base string
}

func (s *Service) detectWorkspacePython(ctx context.Context, project string, refresh bool) ([]ToolDetection, error) {
	observed, err := s.detectInDirectory(ctx, scopedInstallTarget(toolPython, project), refresh, inspectWorkspacePython)
	if err != nil {
		return nil, err
	}
	result := observed.result
	options := WorkspacePythonOptions{Candidates: []WorkspacePythonCandidate{}}
	result.WorkspacePython = &options
	if result.Status != statusAvailable && result.Status != statusExecutionBlocked && result.Status != statusNotFound {
		return []ToolDetection{result}, nil
	}
	for _, channel := range workspacePythonChannels {
		candidates, message := channel.options(ctx, s, project, refresh)
		if options.Message == "" {
			options.Message = message
		}
		for _, candidate := range candidates {
			if candidate.ID != observed.entryKey {
				options.Candidates = append(options.Candidates, candidate)
			}
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(options.Candidates) > 0 {
		options.Message = ""
	}
	return []ToolDetection{result}, nil
}

// StartWorkspacePythonAction creates, switches, or removes only a standard workspace environment.
func (s *Service) StartWorkspacePythonAction(ctx context.Context, project string, action ToolInstallAction, candidateID string, projectRevision int) (ToolInstallTask, error) {
	if project == "" {
		return ToolInstallTask{}, errors.New("请先选择工作区。")
	}
	target := scopedInstallTarget(toolPython, project)
	observed := s.scopedDetectionForRevision(target, projectRevision)
	if observed.directory == nil {
		return ToolInstallTask{}, errors.New("工作区状态已变化，请重新检测后再确认。")
	}
	managed := observed.result.Status == statusAvailable || observed.result.Status == statusExecutionBlocked
	var channel workspacePythonChannel
	var selected WorkspacePythonCandidate
	switch action {
	case installAction, updateAction:
		if (action == installAction && observed.result.Status != statusNotFound) || (action == updateAction && !managed) {
			return ToolInstallTask{}, errors.New("只能创建空缺的环境或切换 Devbox 受管环境。")
		}
		if candidateID == "" || candidateID == observed.entryKey {
			return ToolInstallTask{}, errors.New("请选择不同的 Python 构建。")
		}
		message := "所选 Python 构建不可用，请重新选择。"
		for _, candidateChannel := range workspacePythonChannels {
			candidates, reason := candidateChannel.options(ctx, s, project, false)
			if reason != "" {
				message = reason
			}
			for _, candidate := range candidates {
				if candidate.ID == candidateID {
					channel, selected = candidateChannel, candidate
					break
				}
			}
			if selected.ID != "" {
				break
			}
		}
		if selected.ID == "" {
			return ToolInstallTask{}, errors.New(message)
		}
	case uninstallAction:
		if !managed || candidateID != "" {
			return ToolInstallTask{}, errors.New("只能移除 Devbox 受管环境。")
		}
	default:
		return ToolInstallTask{}, errors.New("不支持的工作区 Python 操作。")
	}
	return s.installation.start(ctx, target, action, channel.id, "正在检查工作区 .venv…", "已取消工作区 Python 操作。", func(ctx context.Context, job *toolInstallJob) (ToolInstallStatus, string) {
		defer s.invalidateScopedDetection(target)
		return s.runWorkspacePython(ctx, job, target, observed, channel, selected)
	})
}

func (s *Service) runWorkspacePython(ctx context.Context, job *toolInstallJob, target installTarget, observed scopedToolDetection, channel workspacePythonChannel, selected WorkspacePythonCandidate) (ToolInstallStatus, string) {
	workspace, err := projectdir.OpenContext(ctx, target.project)
	if err != nil {
		return installFailed, err.Error()
	}
	defer workspace.Close()
	opened, err := workspace.Stat(".")
	if err != nil || !os.SameFile(observed.directory, opened) {
		return installFailed, "工作区目录已变化，请重新选择。"
	}
	current, err := readWorkspaceVenv(ctx, workspace)
	if err != nil {
		return installFailed, err.Error()
	}
	var expected fs.FileInfo
	if len(observed.entries.files) != 0 {
		expected = observed.entries.files[0]
	}
	if (current.directory != nil && current.record.Instance == "") ||
		!sameScopedBinaryDir(current.directory, expected) || current.record.Build != observed.entryKey {
		return installFailed, ".venv 已变化，请重新检测并确认。"
	}

	install := &s.installation
	change := workspaceBundleChange{
		name: workspaceVenv, recordName: scopedRecordName(toolPython, workspace), original: current.directory,
		verifyOld: current.record.verify,
	}
	var prepared preparedVenv
	if selected.ID != "" {
		scratch, clean, err := makePythonScratch()
		if err != nil {
			return installFailed, err.Error()
		}
		defer clean()
		prepared, err = channel.prepare(ctx, install, job, workspace, scratch, selected.ID)
		if err != nil {
			return installFailed, err.Error()
		}
		defer prepared.root.Close()
	}

	stage, err := makeWorkspaceBundleStage(workspace, "venv")
	if err != nil {
		return installFailed, err.Error()
	}
	defer stage.finish(&job.output)
	message := "正在移除 .venv…"
	if prepared.root != nil {
		next := workspaceVenvRecord{
			Instance: rand.Text(), Build: selected.ID, Version: prepared.version, Base: prepared.base,
		}
		err = stage.prepare(func(root *os.Root) error {
			if err := copyPreparedVenv(ctx, prepared, root); err != nil {
				return err
			}
			if err := writeVenvInstance(root, next.Instance); err != nil {
				return err
			}
			keys, err := readVenvKeys(ctx, root, next.Base)
			if err == nil {
				next.Keys = keys
			}
			return err
		})
		if err != nil {
			return installFailed, err.Error()
		}
		change.record, change.verifyPublished = next, next.verify
		message = "正在发布 .venv…"
		if expected != nil {
			if err := current.record.verify(ctx, workspace, workspaceVenv, expected); err != nil {
				return installFailed, err.Error()
			}
			message = "正在替换 .venv…"
		}
	}
	recovery, _, err := install.commitWorkspaceBundle(ctx, job, workspace, stage, change, message)
	if err != nil {
		return installFailed, err.Error()
	}
	if prepared.root == nil {
		return installSucceeded, "已移除工作区 .venv。" + recovery
	}
	return installSucceeded, fmt.Sprintf("工作区 .venv 已使用 Python %s。%s", prepared.version, recovery)
}
