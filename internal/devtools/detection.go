package devtools

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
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
	chocolatey     readcache.Cache[[]ToolDetection]
	gh             readcache.Cache[[]ToolDetection]
	git            readcache.Cache[[]ToolDetection]
	homebrew       readcache.Cache[[]ToolDetection]
	homebrewPaths  homebrewEntries
	jq             readcache.Cache[[]ToolDetection]
	node           readcache.Cache[[]ToolDetection]
	npm            readcache.Cache[[]ToolDetection]
	pnpm           readcache.Cache[[]ToolDetection]
	pwsh           readcache.Cache[[]ToolDetection]
	python         readcache.Cache[[]ToolDetection]
	rg             readcache.Cache[[]ToolDetection]
	uv             *readcache.Cache[[]ToolDetection]
	winget         readcache.Cache[[]ToolDetection]
	installation   toolInstallation
	zsh            readcache.Cache[[]ToolDetection]
	detectionMu    sync.Mutex
	scopedCache    map[installTarget]*readcache.Cache[scopedToolDetection]
	scopedRevision atomic.Int64

	onUVEntriesChanged func(project string)
}

type scopedToolDetection struct {
	result    ToolDetection
	directory fs.FileInfo
}

const scopedDetectionTimeout = 5 * time.Second

func (s *Service) detectInDirectory(ctx context.Context, target installTarget, refresh bool, inspect func(context.Context, *os.Root) ToolDetection) ([]ToolDetection, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	cache := s.scopedCacheFor(target)
	if observed, found := cache.Peek(); found && !refresh {
		return []ToolDetection{observed.result}, nil
	}
	probeCtx, cancel := context.WithTimeout(ctx, scopedDetectionTimeout)
	defer cancel()
	observed, err := cache.Read(probeCtx, refresh, 0, func(probeCtx context.Context) (scopedToolDetection, error) {
		result := ToolDetection{Status: statusProjectUnavailable}
		root, err := projectdir.OpenContext(probeCtx, target.project)
		var directory fs.FileInfo
		if err == nil {
			defer root.Close()
			directory, err = root.Stat(".")
		}
		if err == nil {
			result = inspect(probeCtx, root)
		} else {
			result.Message = err.Error()
		}
		if err := probeCtx.Err(); err != nil {
			return scopedToolDetection{}, err
		}
		if result.Status == statusProjectUnavailable {
			directory = nil
		}
		if directory != nil {
			previous, _ := cache.Peek()
			if previous.directory != nil && os.SameFile(directory, previous.directory) {
				result.ProjectRevision = previous.result.ProjectRevision
			} else {
				result.ProjectRevision = int(s.scopedRevision.Add(1))
			}
		}
		return scopedToolDetection{result: result, directory: directory}, nil
	})
	if err != nil {
		return nil, err
	}
	return []ToolDetection{observed.result}, nil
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

func (s *Service) scopedDirectory(target installTarget, revision int) fs.FileInfo {
	s.detectionMu.Lock()
	defer s.detectionMu.Unlock()
	cache := s.scopedCache[target]
	if cache == nil || revision == 0 {
		return nil
	}
	observed, _ := cache.Peek()
	if observed.result.ProjectRevision != revision {
		return nil
	}
	return observed.directory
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
	Status          ToolStatus `json:"status"`
	Path            string     `json:"path"`
	Version         string     `json:"version"`
	Source          ToolSource `json:"source"`
	Message         string     `json:"message"`
	ProjectRevision int        `json:"projectRevision,omitempty"`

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
