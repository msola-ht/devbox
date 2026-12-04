package projectdir

import (
	"context"
	"errors"
	"os"
	"path/filepath"
)

// ensureDefaultDirectory prepares the default workspace after an explicit request.
func ensureDefaultDirectory(ctx context.Context) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(home) {
		return "", errors.New("无法确定用户主目录的绝对路径。")
	}

	path := filepath.Join(home, ".heforge-devbox")
	resolved, err := filepath.EvalSymlinks(path)
	if errors.Is(err, os.ErrNotExist) {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		if err := os.Mkdir(path, 0700); err != nil && !errors.Is(err, os.ErrExist) {
			return "", err
		}
		resolved, err = filepath.EvalSymlinks(path)
	}
	if err != nil {
		return "", err
	}
	root, err := OpenContext(ctx, resolved)
	if err != nil {
		return "", err
	}
	return resolved, root.Close()
}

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
