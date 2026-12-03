//go:build !darwin && !linux && !windows

package projectdir

import "errors"

func renameNoReplace(uintptr, string, uintptr, string) error {
	return errors.ErrUnsupported
}

func executionBlocked(uintptr) (bool, error) {
	return false, nil
}
