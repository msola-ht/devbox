package devtools

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"devbox/internal/localcmd"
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
		}}, nil
	}
	_ = root.Close()

	uvName, _ := uvBinaryNames()
	uvPath := filepath.Join(homeDir, ".local", "bin", uvName)
	info, err := os.Stat(uvPath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return []ToolDetection{{
				Status:  statusNotFound,
				Message: "当前指定目录未安装 uv。",
			}}, nil
		}
		return []ToolDetection{pathFailure(uvPath, err)}, nil
	}
	if info.IsDir() {
		return []ToolDetection{{
			Status:  statusFailed,
			Path:    uvPath,
			Message: "目标入口是目录，无法作为可执行文件运行。",
		}}, nil
	}

	env, err := projectdir.ApplyHomeEnv(nil, homeDir)
	if err != nil {
		return []ToolDetection{{
			Status:  statusProjectUnavailable,
			Message: err.Error(),
		}}, nil
	}
	return []ToolDetection{detectVersionWithEnv(ctx, uvPath, "uv ", env)}, nil
}

func detectVersionWithEnv(ctx context.Context, path, prefix string, env []string) ToolDetection {
	probeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	output, err := localcmd.Output(probeCtx, path, []string{"--version"}, env)
	version, found := strings.CutPrefix(firstOutputLine(output), prefix)
	if !found {
		version = ""
	}
	return versionDetection(path, strings.TrimSpace(version), err)
}
