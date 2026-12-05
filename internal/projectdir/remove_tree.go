package projectdir

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// DirectoryIdentity records the native identity of a known direct child
// across process restarts and same-volume renames.
func DirectoryIdentity(parent *os.Root, name string, expected fs.FileInfo) (string, error) {
	if !directChildName(name) {
		return "", os.ErrInvalid
	}
	dir, err := parent.Open(name)
	if err != nil {
		return "", err
	}
	defer dir.Close()
	info, err := dir.Stat()
	if err != nil {
		return "", err
	}
	if !info.IsDir() || !os.SameFile(info, expected) {
		return "", fmt.Errorf("目录 %s 已变化", name)
	}
	return nativeDirectoryIdentity(dir)
}

// RemoveVerifiedTree removes a known direct child without walking links or crossing mounts.
func RemoveVerifiedTree(parent *os.Root, name string, expected fs.FileInfo) error {
	if !directChildName(name) {
		return os.ErrInvalid
	}
	parentDir, err := parent.Open(".")
	if err != nil {
		return err
	}
	mount, err := directoryMountID(parentDir)
	_ = parentDir.Close()
	if err != nil {
		return err
	}
	return removeVerifiedDirectory(parent, name, expected, mount)
}

func removeVerifiedDirectory(parent *os.Root, name string, expected fs.FileInfo, mount string) error {
	root, err := parent.OpenRoot(name)
	if err != nil {
		return err
	}
	defer root.Close()
	dir, err := root.Open(".")
	if err != nil {
		return err
	}
	defer dir.Close()
	info, err := dir.Stat()
	if err != nil {
		return err
	}
	if !os.SameFile(info, expected) {
		return fmt.Errorf("目录 %s 已变化，未删除", root.Name())
	}
	currentMount, err := directoryMountID(dir)
	if err != nil {
		return err
	}
	if currentMount != mount {
		return fmt.Errorf("备份包含挂载目录，请先卸载：%s", root.Name())
	}
	entries, err := dir.ReadDir(-1)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		childName := entry.Name()
		child, err := root.Lstat(childName)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if child.IsDir() {
			err = removeVerifiedDirectory(root, childName, child, mount)
		} else {
			// Remove only the named entry; symlinks and reparse points are not opened.
			err = root.Remove(childName)
		}
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	_ = dir.Close()
	_ = root.Close()
	current, err := parent.Lstat(name)
	if err != nil {
		return err
	}
	if !os.SameFile(current, expected) {
		return fmt.Errorf("目录 %s 已变化，未删除", root.Name())
	}
	return parent.Remove(name)
}
