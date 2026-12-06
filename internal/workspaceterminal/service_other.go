//go:build !windows && (!darwin || ios)

package workspaceterminal

import (
	"context"
	"errors"
)

type Service struct{}

func (Service) Open(ctx context.Context, project string) error {
	return errors.New("工作区终端目前仅支持 macOS 和 Windows")
}
