package projectdir

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/egoist/mygo"
)

// Service exposes workspace directory operations to MyGo.
type Service struct{}

// EnsureDefaultDirectory creates or reuses the default workspace and returns its canonical path.
func (Service) EnsureDefaultDirectory(ctx context.Context) (string, error) {
	path, err := ensureDefaultDirectory(ctx)
	if err != nil {
		return "", fmt.Errorf("无法使用默认工作区：%w", err)
	}
	return path, nil
}

func (Service) ValidateDirectory(ctx context.Context, path string) error {
	root, err := OpenContext(ctx, path)
	if err != nil {
		return err
	}
	return root.Close()
}

// OpenDirectory validates and opens an existing directory in the system file manager.
func (Service) OpenDirectory(ctx context.Context, path string) error {
	root, err := OpenContext(ctx, path)
	if err != nil {
		return err
	}
	_ = root.Close()
	if err := ctx.Err(); err != nil {
		return err
	}
	return mygo.Shell.OpenPath(path)
}

func (Service) SelectDirectory() (string, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Title: "选择工作区目录", Directory: true, CreateDirectories: true})
	if err != nil || len(paths) == 0 {
		return "", err
	}
	return filepath.EvalSymlinks(paths[0])
}
