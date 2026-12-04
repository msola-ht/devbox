package devtools

import (
	"debug/pe"
	"sync"

	"golang.org/x/sys/windows"
)

var workspacePythonHost = sync.OnceValue(func() string {
	version := windows.RtlGetVersion()
	if version.MajorVersion < 10 {
		return ""
	}
	var process, native uint16
	if windows.IsWow64Process2(windows.CurrentProcess(), &process, &native) != nil {
		return ""
	}
	switch native {
	case pe.IMAGE_FILE_MACHINE_AMD64:
		return "x86_64"
	case pe.IMAGE_FILE_MACHINE_ARM64:
		if version.BuildNumber >= 22000 {
			return "aarch64"
		}
	}
	return ""
})

func workspacePythonPlatform() (string, bool) {
	arch := workspacePythonHost()
	return arch, arch != ""
}
