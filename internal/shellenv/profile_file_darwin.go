package shellenv

import "golang.org/x/sys/unix"

const profileOpenFlags = unix.O_NONBLOCK

func swapProfileFiles(a, b string) error {
	return unix.RenameatxNp(unix.AT_FDCWD, a, unix.AT_FDCWD, b, unix.RENAME_SWAP)
}
