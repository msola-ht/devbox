//go:build darwin || linux

package projectdir

import (
	"fmt"
	"os"

	"golang.org/x/sys/unix"
)

func nativeDirectoryIdentity(dir *os.File) (string, error) {
	var stat unix.Stat_t
	if err := unix.Fstat(int(dir.Fd()), &stat); err != nil {
		return "", err
	}
	return fmt.Sprintf("%d:%d", stat.Dev, stat.Ino), nil
}
