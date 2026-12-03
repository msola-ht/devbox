package projectdir

import (
	"errors"
	"os"
	"path/filepath"
)

// Open opens a confirmed, canonical workspace directory.
func Open(project string) (*os.Root, error) {
	if !filepath.IsAbs(project) {
		return nil, errors.New("请选择指定目录。")
	}
	root, err := os.OpenRoot(project)
	if err != nil {
		return nil, err
	}
	if err := CheckLocation(root); err != nil {
		_ = root.Close()
		return nil, err
	}
	return root, nil
}

// CheckLocation verifies that the selected path still names the opened directory.
func CheckLocation(root *os.Root) error {
	path := root.Name()
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return err
	}
	current, err := os.Lstat(path)
	if err != nil {
		return err
	}
	opened, err := root.Stat(".")
	if err != nil {
		return err
	}
	if resolved != path || !os.SameFile(current, opened) {
		return errors.New("目录路径已变化，请重新选择目录。")
	}
	return nil
}
