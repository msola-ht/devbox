package projectdir

import (
	"path/filepath"

	"github.com/egoist/mygo"
)

// Service exposes workspace directory selection and system file manager hooks to MyGo.
type Service struct{}

func (Service) DefaultDirectory() (string, error) {
	return Default()
}

func (Service) CreateDefaultDirectory() (string, error) {
	return EnsureDefault()
}

func (Service) ValidateDirectory(path string) error {
	root, err := Open(path)
	if err != nil {
		return err
	}
	return root.Close()
}

func (Service) OpenDefaultDirectory() (string, error) {
	path, err := EnsureDefault()
	if err != nil {
		return "", err
	}
	return path, mygo.Shell.OpenPath(path)
}

// OpenDirectory validates and opens an existing workspace directory in the system file manager.
func (Service) OpenDirectory(path string) error {
	root, err := Open(path)
	if err != nil {
		return err
	}
	_ = root.Close()
	return mygo.Shell.OpenPath(path)
}

func (Service) SelectDirectory() (string, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Title: "选择项目工作目录", Directory: true, CreateDirectories: true})
	if err != nil || len(paths) == 0 {
		return "", err
	}
	return filepath.EvalSymlinks(paths[0])
}
