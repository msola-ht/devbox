package projectdir

import (
	"context"
	"errors"
	"os"
	"path/filepath"
)

// Open opens a confirmed, canonical workspace directory.
func Open(project string) (*os.Root, error) {
	return OpenContext(context.Background(), project)
}

// OpenContext checks for cancellation between filesystem operations.
func OpenContext(ctx context.Context, project string) (*os.Root, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !filepath.IsAbs(project) {
		return nil, errors.New("请选择工作区目录。")
	}
	root, err := os.OpenRoot(project)
	if err != nil {
		return nil, err
	}
	if err := CheckLocationContext(ctx, root); err != nil {
		_ = root.Close()
		return nil, err
	}
	return root, nil
}

// CheckLocationContext verifies that the selected path still names the opened
// directory, checking for cancellation between filesystem operations.
func CheckLocationContext(ctx context.Context, root *os.Root) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	path := root.Name()
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	current, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	opened, err := root.Stat(".")
	if err != nil {
		return err
	}
	if resolved != path || !os.SameFile(current, opened) {
		return errors.New("目录路径已变化，请重新选择目录。")
	}
	return ctx.Err()
}
