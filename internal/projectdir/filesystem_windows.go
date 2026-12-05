package projectdir

import (
	"errors"
	"fmt"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

const fileCheckFlags = 0

// Windows volume mounts and junctions are reparse entries, not directories
// according to os.Lstat. The tree walk removes the named entry, not its target.
func directoryMountID(*os.File) (string, error) { return "", nil }

func nativeDirectoryIdentity(dir *os.File) (string, error) {
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(windows.Handle(dir.Fd()), &info); err != nil {
		return "", err
	}
	return fmt.Sprintf("%d:%d:%d", info.VolumeSerialNumber, info.FileIndexHigh, info.FileIndexLow), nil
}

func createPrivateDirectory(parent *os.Root, name string) (*os.Root, error) {
	rootHandle, err := parent.Open(".")
	if err != nil {
		return nil, err
	}
	defer rootHandle.Close()
	var flags uint32
	if err := windows.GetVolumeInformationByHandle(windows.Handle(rootHandle.Fd()), nil, 0, nil, nil, &flags, nil, 0); err != nil {
		return nil, err
	}
	if flags&windows.FILE_PERSISTENT_ACLS == 0 {
		return nil, errors.New("工作区文件系统不支持私有安装暂存目录")
	}
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, err
	}
	// Protect this DACL from the parent's permissions and apply it to files
	// and directories created inside staging as well.
	descriptor, err := windows.SecurityDescriptorFromString("D:P(A;OICI;FA;;;" + user.User.Sid.String() + ")")
	if err != nil {
		return nil, err
	}
	childName, err := windows.NewNTUnicodeString(name)
	if err != nil {
		return nil, err
	}
	attrs := windows.OBJECT_ATTRIBUTES{
		RootDirectory: windows.Handle(rootHandle.Fd()), ObjectName: childName,
		Attributes: windows.OBJ_CASE_INSENSITIVE, SecurityDescriptor: descriptor,
	}
	attrs.Length = uint32(unsafe.Sizeof(attrs))
	var handle windows.Handle
	var status windows.IO_STATUS_BLOCK
	// Keep the creation handle open without FILE_SHARE_DELETE until os.Root
	// has opened the new child. A parent writer cannot swap that entry in between.
	err = windows.NtCreateFile(&handle, windows.FILE_LIST_DIRECTORY|windows.SYNCHRONIZE, &attrs, &status,
		nil, 0, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, windows.FILE_CREATE,
		windows.FILE_DIRECTORY_FILE|windows.FILE_OPEN_REPARSE_POINT|windows.FILE_SYNCHRONOUS_IO_NONALERT, 0, 0)
	if err != nil {
		return nil, renameWindowsError(err)
	}
	defer windows.CloseHandle(handle)
	return parent.OpenRoot(name)
}

// Native FILE_RENAME_INFORMATION layout. A zero ReplaceIfExists keeps the
// destination entry intact. The destination name follows the header.
type fileRenameInformation struct {
	ReplaceIfExists uint32
	RootDirectory   windows.Handle
	FileNameLength  uint32
	FileName        [1]uint16
}

func renameNoReplace(from uintptr, oldName string, to uintptr, newName string, directory bool) error {
	sourceName, err := windows.NewNTUnicodeString(oldName)
	if err != nil {
		return err
	}
	targetName, err := windows.UTF16FromString(newName)
	if err != nil {
		return err
	}
	targetName = targetName[:len(targetName)-1]
	source := windows.OBJECT_ATTRIBUTES{
		RootDirectory: windows.Handle(from),
		ObjectName:    sourceName,
		Attributes:    windows.OBJ_CASE_INSENSITIVE,
	}
	source.Length = uint32(unsafe.Sizeof(source))
	var handle windows.Handle
	var status windows.IO_STATUS_BLOCK
	var entryType uint32 = windows.FILE_NON_DIRECTORY_FILE
	if directory {
		entryType = windows.FILE_DIRECTORY_FILE
	}
	err = windows.NtCreateFile(&handle, windows.DELETE|windows.SYNCHRONIZE, &source, &status,
		nil, 0, windows.FILE_SHARE_DELETE|windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE,
		windows.FILE_OPEN, windows.FILE_OPEN_REPARSE_POINT|entryType|windows.FILE_SYNCHRONOUS_IO_NONALERT, 0, 0)
	if err != nil {
		return renameWindowsError(err)
	}
	defer windows.CloseHandle(handle)

	var layout fileRenameInformation
	nameBytes := len(targetName) * 2
	buffer := make([]byte, int(unsafe.Offsetof(layout.FileName))+nameBytes)
	info := (*fileRenameInformation)(unsafe.Pointer(&buffer[0]))
	info.RootDirectory = windows.Handle(to)
	info.FileNameLength = uint32(nameBytes)
	copy(unsafe.Slice(&info.FileName[0], len(targetName)), targetName)
	err = windows.NtSetInformationFile(handle, &status, &buffer[0], uint32(len(buffer)), windows.FileRenameInformation)
	return renameWindowsError(err)
}

func renameWindowsError(err error) error {
	if status, ok := err.(windows.NTStatus); ok {
		return status.Errno()
	}
	return err
}

func executionBlocked(uintptr) (bool, error) {
	return false, nil
}
