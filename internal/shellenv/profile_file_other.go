//go:build !darwin && !linux

package shellenv

import "errors"

const profileOpenFlags = 0

func swapProfileFiles(string, string) error {
	return errors.ErrUnsupported
}
