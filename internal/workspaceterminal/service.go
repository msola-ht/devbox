//go:build windows || (darwin && !ios)

package workspaceterminal

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"devbox/internal/devtools"
	"devbox/internal/projectdir"
)

type Service struct{}

// Open starts an independent terminal session for the confirmed workspace.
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
	return launch(ctx, workspace, paths)
}

func checkWorkspaceForLaunch(ctx context.Context, workspace *os.Root, paths devtools.WorkspaceTerminalPaths) error {
	if err := paths.Recheck(ctx, workspace); err != nil {
		return err
	}
	if err := projectdir.CheckLocationContext(ctx, workspace); err != nil {
		return fmt.Errorf("无法使用工作区目录：%w", err)
	}
	return nil
}
