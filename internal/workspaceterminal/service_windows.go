package workspaceterminal

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"devbox/internal/devtools"
	"devbox/internal/localcmd"
	"devbox/internal/projectdir"
)

type Service struct{}

// Open starts an independent Windows PowerShell session for the confirmed workspace.
func (Service) Open(ctx context.Context, project string) error {
	workspace, err := projectdir.OpenContext(ctx, project)
	if err != nil {
		return fmt.Errorf("无法打开工作区目录：%w", err)
	}
	defer workspace.Close()

	prepare, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	paths, err := devtools.InspectWorkspaceTerminalPaths(prepare, workspace)
	if err := ctx.Err(); err != nil {
		return err
	}
	if errors.Is(prepare.Err(), context.DeadlineExceeded) {
		return errors.New("准备工作区终端超时，请重试")
	}
	if err != nil {
		return err
	}
	env, err := terminalEnvironment(os.Environ(), paths)
	if err != nil {
		return err
	}
	powershell, err := localcmd.SystemWindowsPowerShellPath()
	if err != nil {
		return fmt.Errorf("无法定位系统 Windows PowerShell：%w", err)
	}
	if err := paths.Recheck(ctx, workspace); err != nil {
		return err
	}
	if err := projectdir.CheckLocationContext(ctx, workspace); err != nil {
		return fmt.Errorf("无法使用工作区目录：%w", err)
	}
	return startConsole(powershell, workspace.Name(), env)
}
