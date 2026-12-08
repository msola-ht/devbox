//go:build !windows && (!darwin || ios)

package workspaceterminal

import (
	"context"
	"errors"
)

var errUnsupported = errors.New("工作区终端目前仅支持 macOS 和 Windows")

func (*Service) GetSettings(context.Context) (TerminalSettings, error) {
	return TerminalSettings{}, errUnsupported
}

func (*Service) SaveTerminal(string) error {
	return errUnsupported
}

func (*Service) Open(context.Context, string, func(string) error) error {
	return errUnsupported
}
