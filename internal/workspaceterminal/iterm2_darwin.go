//go:build !ios

package workspaceterminal

import (
	"errors"
	"os"
	"strings"

	"devbox/internal/devtools"
)

const iterm2BundleID = "com.googlecode.iterm2"

const iterm2ZshBootstrap = `  if [[ -n ${ITERM_INJECT_SHELL_INTEGRATION-} ]]; then
    dotdir=IT2_ORIG_ZDOTDIR
  fi
`

const iterm2CreateWindow = `on run argv
  set launchCommand to item 1 of argv
  tell application id "` + iterm2BundleID + `"
    create window with default profile command launchCommand
  end tell
end run`

func launchITerm2(workspace *os.Root, paths devtools.WorkspaceTerminalPaths, _ string, beforeHandoff func() error) error {
	return launchLoginZsh(workspace.Name(), paths, iterm2ZshBootstrap, func(startupFile string) error {
		if err := beforeHandoff(); err != nil {
			return err
		}
		err := runTerminalHandoff("/usr/bin/osascript", "-e", iterm2CreateWindow, loginZshCommand(startupFile))
		if err != nil && strings.HasSuffix(err.Error(), "(-1743)") {
			return errors.New("macOS 未允许 Devbox 控制 iTerm2，请在「系统设置 → 隐私与安全性 → 自动化」中允许后重试")
		}
		return err
	})
}
