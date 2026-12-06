package workspaceterminal

import (
	"context"
	"fmt"
	"os"
	"syscall"

	"devbox/internal/devtools"
	"devbox/internal/localcmd"

	"golang.org/x/sys/windows"
)

func launch(ctx context.Context, workspace *os.Root, paths devtools.WorkspaceTerminalPaths) error {
	env, err := terminalEnvironment(os.Environ(), paths)
	if err != nil {
		return err
	}
	powershell, err := localcmd.SystemWindowsPowerShellPath()
	if err != nil {
		return fmt.Errorf("无法定位系统 Windows PowerShell：%w", err)
	}
	if err := checkWorkspaceForLaunch(ctx, workspace, paths); err != nil {
		return err
	}
	return startConsole(powershell, workspace.Name(), env)
}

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
