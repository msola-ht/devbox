//go:build !darwin && !windows

package devtools

import (
	"os"
	"runtime"
)

func workspacePythonPlatform() (string, bool) {
	platform := detectHostPlatform()
	if platform.goos != "linux" || platform.distroID != "ubuntu" || !platformVersionAtLeast(platform.distroVersion, 20, 4) {
		return "", false
	}
	var arch, loader string
	switch runtime.GOARCH {
	case "amd64":
		arch, loader = "x86_64", "/lib64/ld-linux-x86-64.so.2"
	case "arm64":
		arch, loader = "aarch64", "/lib/ld-linux-aarch64.so.1"
	default:
		return "", false
	}
	_, err := os.Stat(loader)
	return arch, err == nil
}
