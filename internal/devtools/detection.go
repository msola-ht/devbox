package devtools

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"devbox/internal/localcmd"
	"devbox/internal/projectdir"
	"devbox/internal/readcache"
)

// Service exposes local developer tool detection and installation.
type Service struct {
	chocolatey         readcache.Cache[[]ToolDetection]
	git                readcache.Cache[[]ToolDetection]
	homebrew           readcache.Cache[[]ToolDetection]
	homebrewPaths      homebrewEntries
	pwsh               readcache.Cache[[]ToolDetection]
	python             readcache.Cache[[]ToolDetection]
	winget             readcache.Cache[[]ToolDetection]
	installation       toolInstallation
	zsh                readcache.Cache[[]ToolDetection]
	detectionMu        sync.Mutex
	globalBinary       map[InstallTool]*readcache.Cache[[]ToolDetection]
	scopedCache        map[installTarget]*readcache.Cache[scopedToolDetection]
	scopedRevision     atomic.Int64
	nodeBackupFailures sync.Map // installTarget -> *nodeBackupFailure

	onToolEntriesChanged func(ToolEntriesChange)
}

func (s *Service) globalBinaryCacheFor(tool InstallTool) *readcache.Cache[[]ToolDetection] {
	s.detectionMu.Lock()
	defer s.detectionMu.Unlock()
	if s.globalBinary == nil {
		s.globalBinary = make(map[InstallTool]*readcache.Cache[[]ToolDetection])
	}
	cache := s.globalBinary[tool]
	if cache == nil {
		cache = &readcache.Cache[[]ToolDetection]{}
		s.globalBinary[tool] = cache
	}
	return cache
}

func (s *Service) invalidateGlobalBinaryTool(tool InstallTool) {
	s.detectionMu.Lock()
	delete(s.globalBinary, tool)
	s.detectionMu.Unlock()
	s.onToolEntriesChanged(ToolEntriesChange{Tool: tool})
}

type scopedToolInspection struct {
	result         ToolDetection
	companion      ToolDetection
	entries        scopedEntrySnapshot
	replaceDigests []string
	entryKey       string
	relatedEntries map[string]scopedRelatedEntry
	nodeBackup     *nodeBundleBackup
}

type scopedRelatedEntry struct {
	slot string
	info fs.FileInfo
}

type scopedToolDetection struct {
	scopedToolInspection
	directory fs.FileInfo
	checkedAt time.Time
}

const scopedDetectionTimeout = 5 * time.Second

func (s *Service) detectInDirectory(ctx context.Context, target installTarget, refresh bool, inspect func(context.Context, *os.Root) scopedToolInspection, supplement func(context.Context, *os.Root, *scopedToolInspection)) (scopedToolDetection, error) {
	if err := ctx.Err(); err != nil {
		return scopedToolDetection{}, err
	}
	cache := s.scopedCacheFor(target)
	before, found := cache.Peek()
	if found && !refresh {
		return before, nil
	}
	probeCtx, cancel := context.WithTimeout(ctx, scopedDetectionTimeout)
	defer cancel()
	cacheCtx := probeCtx
	if supplement != nil {
		cacheCtx = ctx
	}
	shared := target.tool == toolUV || scopedCompanion(target.tool) != ""
	return cache.Read(cacheCtx, refresh, 0, func(context.Context) (scopedToolDetection, error) {
		previous, _ := cache.Peek()
		// Cards can request a shared detection concurrently. A result
		// published while waiting for the slot already satisfies this request.
		if shared && previous.checkedAt.After(before.checkedAt) {
			return previous, nil
		}
		var inspection scopedToolInspection
		root, err := projectdir.OpenContext(probeCtx, target.project)
		var directory fs.FileInfo
		if err == nil {
			defer root.Close()
			directory, err = root.Stat(".")
		}
		if err == nil {
			inspection = inspect(probeCtx, root)
		} else {
			inspection.result = ToolDetection{Status: statusProjectUnavailable, Message: err.Error()}
		}
		if err := probeCtx.Err(); err != nil {
			return scopedToolDetection{}, err
		}
		if root != nil && err == nil && supplement != nil {
			supplement(ctx, root, &inspection)
		}
		if err := ctx.Err(); err != nil {
			return scopedToolDetection{}, err
		}
		if inspection.result.Status == statusProjectUnavailable {
			directory = nil
		}
		if directory != nil {
			if previous.directory != nil && os.SameFile(directory, previous.directory) &&
				previous.result.Status == inspection.result.Status && previous.result.Version == inspection.result.Version &&
				previous.companion.Version == inspection.companion.Version &&
				previous.entryKey == inspection.entryKey &&
				previous.entries.same(inspection.entries) && slices.Equal(previous.replaceDigests, inspection.replaceDigests) &&
				maps.EqualFunc(previous.relatedEntries, inspection.relatedEntries, func(a, b scopedRelatedEntry) bool {
					return a.slot == b.slot && os.SameFile(a.info, b.info)
				}) {
				inspection.result.ProjectRevision = previous.result.ProjectRevision
			} else {
				inspection.result.ProjectRevision = int(s.scopedRevision.Add(1))
			}
			inspection.companion.ProjectRevision = inspection.result.ProjectRevision
		}
		return scopedToolDetection{scopedToolInspection: inspection, directory: directory, checkedAt: time.Now()}, nil
	})
}

func (s *Service) scopedCacheFor(target installTarget) *readcache.Cache[scopedToolDetection] {
	s.detectionMu.Lock()
	defer s.detectionMu.Unlock()
	if s.scopedCache == nil {
		s.scopedCache = make(map[installTarget]*readcache.Cache[scopedToolDetection])
	}
	cache := s.scopedCache[target]
	if cache == nil {
		cache = &readcache.Cache[scopedToolDetection]{}
		s.scopedCache[target] = cache
	}
	return cache
}

func (s *Service) scopedDetectionForRevision(target installTarget, revision int) scopedToolDetection {
	s.detectionMu.Lock()
	defer s.detectionMu.Unlock()
	cache := s.scopedCache[target]
	if cache == nil || revision == 0 {
		return scopedToolDetection{}
	}
	observed, _ := cache.Peek()
	if observed.result.ProjectRevision != revision {
		return scopedToolDetection{}
	}
	return observed
}

func (s *Service) invalidateScopedDetection(target installTarget) {
	s.detectionMu.Lock()
	defer s.detectionMu.Unlock()
	delete(s.scopedCache, target)
}

func (s *Service) detectVersionedTool(ctx context.Context, tool InstallTool, bin, prefix string, paths []string, environment ...string) ([]ToolDetection, error) {
	location := s.homebrewPaths.location(tool)
	paths = location.paths(append(macOSBinPaths(bin), paths...))
	return detectTools(ctx, bin, fmt.Sprintf("在已检查的路径中没有找到 %s。", bin),
		location.probe(func(ctx context.Context, path string) ToolDetection {
			return detectVersion(ctx, path, prefix, environment...)
		}), paths...)
}

// ToolStatus describes the outcome of detecting a tool.
type ToolStatus string

const (
	statusAvailable          ToolStatus = "available"
	statusNotFound           ToolStatus = "not_found"
	statusFailed             ToolStatus = "failed"
	statusUnsupported        ToolStatus = "unsupported"
	statusProjectUnavailable ToolStatus = "project_unavailable"
	statusUnverified         ToolStatus = "unverified"
	statusExecutionBlocked   ToolStatus = "execution_blocked"
)

// ToolDetection reports availability and details of a local tool installation.
type ToolDetection struct {
	Status          ToolStatus              `json:"status"`
	Path            string                  `json:"path"`
	Version         string                  `json:"version"`
	Source          ToolSource              `json:"source"`
	Message         string                  `json:"message"`
	ProjectRevision int                     `json:"projectRevision,omitempty"`
	WorkspaceNode   *WorkspaceNodeOptions   `json:"workspaceNode,omitempty"`
	WorkspacePython *WorkspacePythonOptions `json:"workspacePython,omitempty"`

	resolvedPath string
}

func pathFailure(path string, err error) ToolDetection {
	message := fmt.Sprintf("无法访问命令入口（%v）。", err)
	if errors.Is(err, exec.ErrDot) {
		message = "应用的 PATH 通过相对路径指向此命令，请改用绝对路径。"
	}
	return ToolDetection{Status: statusFailed, Path: path, Message: message}
}

func detectVersion(ctx context.Context, path, prefix string, environment ...string) ToolDetection {
	output, err := runCommand(ctx, path, []string{"--version"}, environment...)
	version, found := strings.CutPrefix(firstOutputLine(output), prefix)
	if !found {
		version = ""
	}
	return versionDetection(path, strings.TrimSpace(version), err)
}

func firstOutputLine(output []byte) string {
	line, _, _ := strings.Cut(strings.TrimSpace(string(output)), "\n")
	return strings.TrimSpace(line)
}

func versionDetection(path, version string, err error) ToolDetection {
	if err != nil {
		return versionFailure(path, err)
	}
	if version == "" {
		return ToolDetection{
			Status:  statusFailed,
			Path:    path,
			Message: "命令未返回可识别的版本。",
		}
	}
	resolvedPath, _ := filepath.EvalSymlinks(path)
	return ToolDetection{
		Status: statusAvailable, Path: path, Version: version,
		Source: sourceForExecutable(resolvedPath), resolvedPath: resolvedPath,
	}
}

func versionFailure(path string, err error) ToolDetection {
	message := "读取版本超时，请重试。"
	if !errors.Is(err, context.DeadlineExceeded) {
		detail := err.Error()
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			if stderr := strings.TrimSpace(string(exitErr.Stderr)); stderr != "" {
				detail = stderr
			}
		}
		message = fmt.Sprintf("无法读取版本（%s）。", detail)
	}
	return ToolDetection{Status: statusFailed, Path: path, Message: message}
}

func runCommand(ctx context.Context, path string, args []string, environment ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var env []string
	if len(environment) > 0 {
		env = append(os.Environ(), environment...)
	}
	return localcmd.Output(ctx, path, args, env)
}
