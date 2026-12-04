package devtools

import (
	"sync"

	"golang.org/x/sys/unix"
)

var macOSSupportsNodeRelease = sync.OnceValue(func() bool {
	version, err := unix.Sysctl("kern.osproductversion")
	return err == nil && platformVersionAtLeast(version, 13, 5)
})

func nodeReleaseSupported(hostPlatform) bool {
	return macOSSupportsNodeRelease()
}
