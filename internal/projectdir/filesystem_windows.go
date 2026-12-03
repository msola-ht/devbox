package projectdir

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

const fileCheckFlags = 0

// Native FILE_RENAME_INFORMATION layout. A zero ReplaceIfExists keeps the
// destination entry intact. The destination name follows the header.
type fileRenameInformation struct {
	ReplaceIfExists uint32
	RootDirectory   windows.Handle
	FileNameLength  uint32
	FileName        [1]uint16
}

func renameNoReplace(from uintptr, oldName string, to uintptr, newName string) error {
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
	err = windows.NtCreateFile(&handle, windows.DELETE|windows.SYNCHRONIZE, &source, &status,
		nil, 0, windows.FILE_SHARE_DELETE|windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE,
		windows.FILE_OPEN, windows.FILE_OPEN_REPARSE_POINT|windows.FILE_NON_DIRECTORY_FILE|windows.FILE_SYNCHRONOUS_IO_NONALERT, 0, 0)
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
