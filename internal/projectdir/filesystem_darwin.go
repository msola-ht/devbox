package projectdir

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"sync"

	"github.com/ebitengine/purego"
	"golang.org/x/sys/unix"
)

const fileCheckFlags = unix.O_NONBLOCK

func directoryMountID(dir *os.File) (string, error) {
	var stat unix.Statfs_t
	if err := unix.Fstatfs(int(dir.Fd()), &stat); err != nil {
		return "", err
	}
	return fmt.Sprint(stat.Fsid.Val), nil
}

type darwinACLCalls struct {
	get   func(int32) uintptr
	free  func(uintptr) int32
	errno func() *int32
}

var darwinACL = sync.OnceValues(func() (darwinACLCalls, error) {
	var calls darwinACLCalls
	for _, symbol := range []struct {
		name string
		dest any
	}{
		{"acl_get_fd", &calls.get},
		{"acl_free", &calls.free},
		{"__error", &calls.errno},
	} {
		address, err := purego.Dlsym(purego.RTLD_DEFAULT, symbol.name)
		if err != nil {
			return darwinACLCalls{}, err
		}
		purego.RegisterFunc(symbol.dest, address)
	}
	return calls, nil
})

func checkPrivateDirectoryACL(root *os.Root) error {
	directory, err := root.Open(".")
	if err != nil {
		return err
	}
	defer directory.Close()
	calls, err := darwinACL()
	if err != nil {
		return fmt.Errorf("无法检查暂存目录的访问控制列表：%w", err)
	}
	// Darwin checks inherited ACL entries before the mode bits. Read the
	// extended ACL of this open directory, and capture libc's thread-local errno.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	acl := calls.get(int32(directory.Fd()))
	if acl != 0 {
		calls.free(acl)
		return errors.New("暂存目录带有访问控制列表，请选择可建立私有暂存目录的工作区")
	}
	if errno := unix.Errno(*calls.errno()); errno != unix.ENOENT {
		return fmt.Errorf("无法检查暂存目录的访问控制列表：%w", errno)
	}
	return nil
}

func renameNoReplace(from uintptr, oldName string, to uintptr, newName string, _ bool) error {
	return unix.RenameatxNp(int(from), oldName, int(to), newName, unix.RENAME_EXCL)
}

func executionBlocked(fd uintptr) (bool, error) {
	var stat unix.Statfs_t
	err := unix.Fstatfs(int(fd), &stat)
	return stat.Flags&unix.MNT_NOEXEC != 0, err
}
