package devtools

import (
	"context"
	"path/filepath"
	"runtime"
	"time"

	"devbox/internal/projectdir"
)

// DetectUV returns cached or newly detected uv executables.
func (s *Service) DetectUV(ctx context.Context, refresh bool) ([]ToolDetection, error) {
	var paths []string
	if runtime.GOOS == "linux" {
		if dir := userBinDir(); dir != "" {
			paths = append(paths, filepath.Join(dir, "uv"))
		}
	}
	return s.uv.Read(ctx, refresh, 0, func(ctx context.Context) ([]ToolDetection, error) {
		return s.detectVersionedTool(ctx, toolUV, "uv", "uv ", paths)
	})
}

func (s *Service) detectScopedUV(ctx context.Context, homeDir string) ([]ToolDetection, error) {
	root, err := projectdir.Open(homeDir)
	if err != nil {
		return []ToolDetection{{
			Status:  statusProjectUnavailable,
			Message: err.Error(),
		}}, ctx.Err()
	}
	defer root.Close()
	probeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	state, err := readScopedUV(probeCtx, root)
	if canceled := ctx.Err(); canceled != nil {
		return nil, canceled
	}
	if err != nil {
		return []ToolDetection{{Status: statusFailed, Message: err.Error()}}, nil
	}
	if err := projectdir.CheckLocation(root); err != nil {
		return []ToolDetection{{Status: statusProjectUnavailable, Message: err.Error()}}, nil
	}
	if !state.hasFiles() {
		return []ToolDetection{{
			Status:  statusNotFound,
			Message: "当前指定目录未安装 uv。",
		}}, nil
	}
	names := scopedUVNames()
	path := filepath.Join(homeDir, scopedUVBin, names[0])
	if state.version == "" {
		if state.files[0] == nil {
			path = filepath.Join(homeDir, scopedUVBin, names[1])
		}
		return []ToolDetection{{
			Status:  statusUnverified,
			Path:    path,
			Message: "已有 uv 或 uvx 入口，来源待确认。可在管理中用官方版本替换。",
		}}, nil
	}
	if state.executionBlocked {
		return []ToolDetection{{
			Status:  statusExecutionBlocked,
			Path:    path,
			Version: state.version,
			Message: "安装已通过校验，所在文件系统禁止执行。请选择允许运行程序的目录。",
		}}, ctx.Err()
	}
	return []ToolDetection{{Status: statusAvailable, Path: path, Version: state.version}}, ctx.Err()
}
