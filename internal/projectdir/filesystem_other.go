//go:build !darwin && !linux && !windows

package projectdir

import (
	"errors"
	"os"
)

const fileCheckFlags = 0

func createPrivateDirectory(*os.Root, string) (*os.Root, error) {
	return nil, errors.ErrUnsupported
}

func renameNoReplace(uintptr, string, uintptr, string, bool) error {
	return errors.ErrUnsupported
}

func executionBlocked(uintptr) (bool, error) {
	return false, nil
}
