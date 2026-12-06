//go:build !windows

package devtools

import (
	"context"
	"os"
)

func portableGitReleaseSupported(hostPlatform) bool { return false }

func inspectPortableGit(context.Context, *os.Root) scopedToolInspection {
	return scopedToolInspection{result: ToolDetection{Status: statusUnsupported, Message: "工作区 PortableGit 仅支持 Windows。"}}
}

func (portableGitEngine) run(context.Context, installContext) (ToolInstallStatus, string) {
	return installFailed, "工作区 PortableGit 仅支持 Windows。"
}
