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

	"github.com/egoist/mygo"
)

// Open starts an independent terminal session and reports the host before handing it off.
func (s *Service) Open(ctx context.Context, project string, handoff *mygo.Channel[string]) error {
	return OpenWorkspace(ctx, s, project, handoff.Send)
}

// OpenWorkspace starts a session with the given pre-delivery notification.
func OpenWorkspace(ctx context.Context, s *Service, project string, handoff func(string) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	host, err := s.readHost()
	if err != nil {
		return err
	}
	target, err := host.resolve()
	if err != nil {
		return err
	}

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
	beforeHandoff := func() error {
		if err := checkWorkspaceForLaunch(ctx, workspace, paths); err != nil {
			return err
		}
		if err := handoff(host.label); err != nil {
			return err
		}
		return ctx.Err()
	}
	if err := host.launch(workspace, paths, target, beforeHandoff); err != nil {
		return fmt.Errorf("通过 %s 打开工作区失败：%w", host.label, err)
	}
	return nil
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
