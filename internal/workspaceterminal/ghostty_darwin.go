//go:build !ios

package workspaceterminal

import (
	"os"

	"devbox/internal/devtools"
)

const ghosttyZshBootstrap = `  if [[ -n ${GHOSTTY_RESOURCES_DIR-} && ${ZDOTDIR-} == "$GHOSTTY_RESOURCES_DIR/shell-integration/zsh" ]]; then
    dotdir=GHOSTTY_ZSH_ZDOTDIR
  fi
`

func launchGhostty(workspace *os.Root, paths devtools.WorkspaceTerminalPaths, bundleID string, beforeHandoff func() error) error {
	return launchLoginZsh(workspace.Name(), paths, ghosttyZshBootstrap, func(startupFile string) error {
		if err := beforeHandoff(); err != nil {
			return err
		}
		// On macOS, Ghostty receives startup arguments in a new app instance.
		// The trailing /. protects directory names ending in whitespace.
		return runTerminalHandoff("/usr/bin/open", "-n", "-b", bundleID, "--args",
			"--working-directory="+workspace.Name()+"/.",
			"--initial-window=true", "--window-save-state=never", "--quit-after-last-window-closed=true",
			"--initial-command="+loginZshCommand(startupFile),
		)
	})
}
