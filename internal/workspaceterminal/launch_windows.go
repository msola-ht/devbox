package workspaceterminal

import (
	"fmt"
	"syscall"

	"golang.org/x/sys/windows"
)

func startConsole(executable, directory string, env []string) error {
	_, handle, err := syscall.StartProcess(executable, []string{executable, "-NoLogo", "-NoProfile"}, &syscall.ProcAttr{
		Dir: directory,
		Env: env,
		// StartProcess sets STARTF_USESTDHANDLES. A new console replaces null
		// standard handles with its own even when that flag is set.
		Files: []uintptr{0, 0, 0},
		Sys: &syscall.SysProcAttr{
			CreationFlags:    windows.CREATE_NEW_CONSOLE,
			NoInheritHandles: true,
		},
	})
	if err != nil {
		return fmt.Errorf("无法启动 Windows PowerShell：%w", err)
	}
	_ = windows.CloseHandle(windows.Handle(handle))
	return nil
}
