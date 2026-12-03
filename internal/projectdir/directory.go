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
	resolved, err := filepath.EvalSymlinks(project)
	if err != nil {
		return nil, err
	}
	if resolved != project {
		return nil, errors.New("目录路径已变化，请重新选择目录。")
	}
	return os.OpenRoot(project)
}
