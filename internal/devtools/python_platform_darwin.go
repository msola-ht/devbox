package devtools

import (
	"runtime"
	"sync"

	"golang.org/x/sys/unix"
)

var workspacePythonHost = sync.OnceValue(func() string {
	version, err := unix.Sysctl("kern.osproductversion")
	if err != nil || !platformVersionAtLeast(version, 13, 0) {
		return ""
	}
	arm, _ := unix.SysctlUint32("hw.optional.arm64")
	if runtime.GOARCH == "arm64" || arm == 1 {
		return "aarch64"
	}
	return "x86_64"
})

func workspacePythonPlatform() (string, bool) {
	arch := workspacePythonHost()
	return arch, arch != ""
}
