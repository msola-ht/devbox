//go:build darwin || linux

package projectdir

import (
	"errors"
	"os"
	"syscall"
)

func createPrivateDirectory(parent *os.Root, name string) (*os.Root, error) {
	if err := parent.Mkdir(name, 0700); err != nil {
		return nil, err
	}
	child, err := parent.OpenRoot(name)
	if err != nil {
		return nil, err
	}
	info, err := child.Stat(".")
	if err == nil {
		var entry os.FileInfo
		entry, err = parent.Lstat(name)
		if err == nil && (!entry.IsDir() || !os.SameFile(info, entry) ||
			info.Mode().Perm() != 0700 || info.Sys().(*syscall.Stat_t).Uid != uint32(os.Geteuid())) {
			err = errors.New("无法确认暂存目录由当前用户独占")
		}
	}
	if err == nil {
		err = checkPrivateDirectoryACL(child)
	}
	if err != nil {
		_ = child.Close()
		return nil, err
	}
	return child, nil
}
