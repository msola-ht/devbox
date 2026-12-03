package projectdir

import (
	"os"
	"path/filepath"
)

// RenameNoReplace moves a direct child between opened directories. An occupied
// destination is an error.
func RenameNoReplace(from *os.Root, oldName string, to *os.Root, newName string) error {
	if !filepath.IsLocal(oldName) || filepath.Base(oldName) != oldName || oldName == "." ||
		!filepath.IsLocal(newName) || filepath.Base(newName) != newName || newName == "." {
		return os.ErrInvalid
	}
	source, err := from.Open(".")
	if err != nil {
		return err
	}
	defer source.Close()
	target, err := to.Open(".")
	if err != nil {
		return err
	}
	defer target.Close()
	if err := renameNoReplace(source.Fd(), oldName, target.Fd(), newName); err != nil {
		return &os.LinkError{Op: "rename", Old: filepath.Join(from.Name(), oldName), New: filepath.Join(to.Name(), newName), Err: err}
	}
	return nil
}

// ExecutionBlocked checks whether the filesystem containing an entry has
// disabled execution. It does not run the entry.
func ExecutionBlocked(file *os.File) (bool, error) {
	return executionBlocked(file.Fd())
}
