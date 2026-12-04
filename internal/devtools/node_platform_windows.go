package devtools

import "golang.org/x/sys/windows"

func nodeReleaseSupported(hostPlatform) bool {
	return windows.RtlGetVersion().MajorVersion >= 10
}
