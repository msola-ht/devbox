package projectdir

import (
	"os"
	"path/filepath"
)

// OpenFileForCheck opens an entry for identity and content checks. On Unix an
// entry replaced by a FIFO must not block open while waiting for a writer.
func OpenFileForCheck(root *os.Root, name string) (*os.File, error) {
	return root.OpenFile(name, os.O_RDONLY|fileCheckFlags, 0)
}

// CreatePrivateDirectory creates and opens a new direct child whose contents
// are accessible to the installing user, not other users of the parent.
func CreatePrivateDirectory(parent *os.Root, name string) (*os.Root, error) {
	if !directChildName(name) {
		return nil, os.ErrInvalid
	}
	return createPrivateDirectory(parent, name)
}

func directChildName(name string) bool {
	return filepath.IsLocal(name) && filepath.Base(name) == name && name != "."
}

// RenameNoReplace moves a direct child between opened directories. An occupied
// destination is an error.
func RenameNoReplace(from *os.Root, oldName string, to *os.Root, newName string) error {
	return renameEntryNoReplace(from, oldName, to, newName, false)
}

// RenameDirectoryNoReplace moves a direct child directory without replacing an entry.
func RenameDirectoryNoReplace(from *os.Root, oldName string, to *os.Root, newName string) error {
	return renameEntryNoReplace(from, oldName, to, newName, true)
}

func renameEntryNoReplace(from *os.Root, oldName string, to *os.Root, newName string, directory bool) error {
	if !directChildName(oldName) || !directChildName(newName) {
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
	if err := renameNoReplace(source.Fd(), oldName, target.Fd(), newName, directory); err != nil {
		return &os.LinkError{Op: "rename", Old: filepath.Join(from.Name(), oldName), New: filepath.Join(to.Name(), newName), Err: err}
	}
	return nil
}

// ExecutionBlocked checks whether the filesystem containing an entry has
// disabled execution. It does not run the entry.
func ExecutionBlocked(file *os.File) (bool, error) {
	return executionBlocked(file.Fd())
}
