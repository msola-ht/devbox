//go:build !darwin && !linux && !windows

package devtools

import (
	"context"
	"errors"
	"os"
)

func pnpmReleaseSupported(hostPlatform) bool { return false }

func checkPNPMExecutable(context.Context, *os.File) error {
	return errors.New("当前平台没有工作区 pnpm 发行包")
}
