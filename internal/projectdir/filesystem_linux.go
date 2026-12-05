package projectdir

import (
	"errors"
	"fmt"
	"os"
	"strings"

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

func directoryMountID(dir *os.File) (string, error) {
	// fdinfo exposes the mount ID even for bind mounts on the same device and
	// on Ubuntu 20.04 kernels predating STATX_MNT_ID.
	data, err := os.ReadFile(fmt.Sprintf("/proc/self/fdinfo/%d", dir.Fd()))
	if err != nil {
		return "", err
	}
	for line := range strings.SplitSeq(string(data), "\n") {
		if id, ok := strings.CutPrefix(line, "mnt_id:"); ok && strings.TrimSpace(id) != "" {
			return strings.TrimSpace(id), nil
		}
	}
	return "", errors.New("无法核验目录挂载边界")
}
