package devtools

import (
	"fmt"
	"runtime"
)

var uvReleaseSource = githubBinarySource{
	name: "uv", repo: "astral-sh/uv", acceptLegacyAsset: runtime.GOOS != "linux",
	asset: func(string) (githubBinaryAsset, error) {
		asset, err := rustGitHubArchive("uv")
		if runtime.GOOS == "windows" {
			asset.memberDirectory = ""
			asset.zipMatchBasename = true
		}
		return asset, err
	},
}

var uvWorkspaceRelease = scopedGitHubRelease{tool: scopedUV, source: uvReleaseSource}

var ripgrepWorkspaceRelease = scopedGitHubRelease{
	tool: scopedRipgrep,
	source: githubBinarySource{
		name: "ripgrep", repo: "BurntSushi/ripgrep",
		asset: func(version string) (githubBinaryAsset, error) {
			asset, err := rustGitHubArchive("ripgrep-" + version)
			asset.certutilChecksum = runtime.GOOS == "windows"
			return asset, err
		},
	},
}

var jqWorkspaceRelease = scopedGitHubRelease{
	tool: scopedJQ,
	source: githubBinarySource{
		name: "jq", repo: "jqlang/jq", versionPrefix: "jq-",
		asset: func(string) (githubBinaryAsset, error) {
			platform := runtime.GOOS
			if platform == "darwin" {
				platform = "macos"
			}
			return githubBinaryAsset{
				name: executableName("jq-" + platform + "-" + runtime.GOARCH), checksumList: "sha256sum.txt",
			}, nil
		},
	},
}

var ghWorkspaceRelease = scopedGitHubRelease{
	tool: scopedGH,
	source: githubBinarySource{
		name: "GitHub CLI", repo: "cli/cli", versionPrefix: "v",
		asset: func(version string) (githubBinaryAsset, error) {
			prefix := "gh_" + version + "_"
			asset := githubBinaryAsset{checksumList: prefix + "checksums.txt"}
			switch runtime.GOOS {
			case "darwin":
				base := prefix + "macOS_" + runtime.GOARCH
				asset.name = base + ".zip"
				asset.memberDirectory = base + "/bin"
			case "linux":
				base := prefix + "linux_" + runtime.GOARCH
				asset.name = base + ".tar.gz"
				asset.memberDirectory = base + "/bin"
			case "windows":
				asset.name = prefix + "windows_" + runtime.GOARCH + ".zip"
				asset.memberDirectory = "bin"
			}
			return asset, nil
		},
	},
}

func rustGitHubArchive(prefix string) (githubBinaryAsset, error) {
	var arch string
	switch runtime.GOARCH {
	case "arm64":
		arch = "aarch64"
	case "amd64":
		arch = "x86_64"
	default:
		return githubBinaryAsset{}, fmt.Errorf("当前架构 %s 不支持此安装渠道", runtime.GOARCH)
	}
	base := prefix + "-" + arch
	extension := ".tar.gz"
	switch runtime.GOOS {
	case "darwin":
		base += "-apple-darwin"
	case "linux":
		base += "-unknown-linux-musl"
	case "windows":
		base += "-pc-windows-msvc"
		extension = ".zip"
	default:
		return githubBinaryAsset{}, fmt.Errorf("当前平台 %s 不支持此安装渠道", runtime.GOOS)
	}
	return githubBinaryAsset{name: base + extension, memberDirectory: base}, nil
}
