package projectdir

import (
	"path/filepath"

	"github.com/egoist/mygo"
)

// Service exposes scoped directory selection, validation, and file manager hooks to MyGo.
type Service struct{}

func (Service) ValidateDirectory(path string) error {
	root, err := Open(path)
	if err != nil {
		return err
	}
	return root.Close()
}

// OpenDirectory validates and opens an existing directory in the system file manager.
func (Service) OpenDirectory(path string) error {
	root, err := Open(path)
	if err != nil {
		return err
	}
	_ = root.Close()
	return mygo.Shell.OpenPath(path)
}

func (Service) SelectDirectory() (string, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Title: "选择工作区目录", Directory: true, CreateDirectories: true})
	if err != nil || len(paths) == 0 {
		return "", err
	}
	return filepath.EvalSymlinks(paths[0])
}
