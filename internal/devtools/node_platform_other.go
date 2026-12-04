//go:build !darwin && !windows

package devtools

func nodeReleaseSupported(platform hostPlatform) bool {
	return platform.goos == "linux" && platform.distroID == "ubuntu" && nodePlatformAtLeast(platform.distroVersion, 20, 4)
}
