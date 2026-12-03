package devtools

import (
	"context"
	"os"
	"path/filepath"
	"runtime"

	"devbox/internal/projectdir"
	"devbox/internal/readcache"
)

const scopedUVExecutionBlockedMessage = "安装已通过校验，所在文件系统禁止执行。请选择允许运行程序的目录。"

// DetectUV returns cached or newly detected uv executables.
func (s *Service) DetectUV(ctx context.Context, refresh bool) ([]ToolDetection, error) {
	var paths []string
	if runtime.GOOS == "linux" {
		if dir := userBinDir(); dir != "" {
			paths = append(paths, filepath.Join(dir, "uv"))
		}
	}
	return s.globalUVCache().Read(ctx, refresh, 0, func(ctx context.Context) ([]ToolDetection, error) {
		return s.detectVersionedTool(ctx, toolUV, "uv", "uv ", paths)
	})
}

func (s *Service) globalUVCache() *readcache.Cache[[]ToolDetection] {
	s.detectionMu.Lock()
	defer s.detectionMu.Unlock()
	if s.uv == nil {
		s.uv = &readcache.Cache[[]ToolDetection]{}
	}
	return s.uv
}

func (s *Service) invalidateGlobalUV() {
	s.detectionMu.Lock()
	s.uv = nil
	s.detectionMu.Unlock()
	s.onUVEntriesChanged("")
}

func detectScopedUVAtRoot(ctx context.Context, root *os.Root) (ToolDetection, error) {
	probeCtx, cancel := context.WithTimeout(ctx, scopedDetectionTimeout)
	defer cancel()
	result := inspectScopedUV(probeCtx, root)
	return result, probeCtx.Err()
}

func inspectScopedUV(ctx context.Context, root *os.Root) ToolDetection {
	state, err := readScopedUV(ctx, root)
	if locationErr := projectdir.CheckLocationContext(ctx, root); locationErr != nil {
		return ToolDetection{Status: statusProjectUnavailable, Message: locationErr.Error()}
	}
	if err != nil {
		return ToolDetection{Status: statusFailed, Message: err.Error()}
	}
	if !state.hasFiles() {
		return ToolDetection{
			Status:  statusNotFound,
			Message: "当前指定目录未安装 uv。",
		}
	}
	names := scopedUVNames()
	path := filepath.Join(root.Name(), scopedUVBin, names[0])
	if state.version == "" {
		if state.files[0] == nil {
			path = filepath.Join(root.Name(), scopedUVBin, names[1])
		}
		return ToolDetection{
			Status:  statusUnverified,
			Path:    path,
			Message: "已有 uv 或 uvx 入口，来源待确认。可在管理中用官方版本替换。",
		}
	}
	if state.executionBlocked {
		return ToolDetection{
			Status:  statusExecutionBlocked,
			Path:    path,
			Version: state.version,
			Message: scopedUVExecutionBlockedMessage,
		}
	}
	return ToolDetection{Status: statusAvailable, Path: path, Version: state.version}
}
