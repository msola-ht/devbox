package devtools

import (
	"context"
	"path/filepath"
	"runtime"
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
