package projectdir

import "golang.org/x/sys/unix"

const fileCheckFlags = unix.O_NONBLOCK

func renameNoReplace(from uintptr, oldName string, to uintptr, newName string) error {
	return unix.Renameat2(int(from), oldName, int(to), newName, unix.RENAME_NOREPLACE)
}

func executionBlocked(fd uintptr) (bool, error) {
	var stat unix.Statfs_t
	err := unix.Fstatfs(int(fd), &stat)
	return stat.Flags&unix.ST_NOEXEC != 0, err
}
