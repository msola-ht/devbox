package projectdir

import (
	"os"

	"golang.org/x/sys/unix"
)

const fileCheckFlags = unix.O_NONBLOCK

// A 0700 mode clears the group-class mask for any inherited POSIX access ACL.
func checkPrivateDirectoryACL(*os.Root) error { return nil }

func renameNoReplace(from uintptr, oldName string, to uintptr, newName string, _ bool) error {
	return unix.Renameat2(int(from), oldName, int(to), newName, unix.RENAME_NOREPLACE)
}

func executionBlocked(fd uintptr) (bool, error) {
	var stat unix.Statfs_t
	err := unix.Fstatfs(int(fd), &stat)
	return stat.Flags&unix.ST_NOEXEC != 0, err
}
