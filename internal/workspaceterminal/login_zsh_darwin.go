//go:build !ios

package workspaceterminal

import (
	"fmt"
	"os"
	"path/filepath"

	"devbox/internal/devtools"
)

func launchLoginZsh(directory string, paths devtools.WorkspaceTerminalPaths, bootstrap string, handoff func(string) error) error {
	pathSetup, err := terminalPathSetup(paths)
	if err != nil {
		return err
	}
	// Use a private directory and a path that needs no shell quoting.
	startupDir, err := os.MkdirTemp("/private/tmp", "devbox-terminal-*")
	if err != nil {
		return fmt.Errorf("无法创建终端会话启动目录：%w", err)
	}
	handedOff := false
	defer func() {
		if !handedOff {
			_ = os.RemoveAll(startupDir)
		}
	}()

	startupFile := filepath.Join(startupDir, ".zshenv")
	if err := os.WriteFile(startupFile, []byte(loginZshStartup(directory, bootstrap, pathSetup)), 0600); err != nil {
		return fmt.Errorf("无法写入终端会话启动文件：%w", err)
	}
	if err := handoff(startupFile); err != nil {
		return err
	}
	handedOff = true
	return nil
}

func loginZshStartup(directory, bootstrap, pathSetup string) string {
	// The host executes this file as a script. The resulting login shell
	// sources it once as .zshenv, through the host's integration if enabled.
	workspace := quoteShellWord(directory)
	return `if [[ ! -o interactive ]]; then
  if ! builtin cd -P -- ` + workspace + `; then
    /bin/rm -f -- "$0"
    /bin/rmdir -- "${0:a:h}"
    exit 1
  fi
  dotdir=ZDOTDIR
` + bootstrap + `  unset DEVBOX_ORIGINAL_ZDOTDIR
  if [[ -v $dotdir ]]; then
    export DEVBOX_ORIGINAL_ZDOTDIR=${(P)dotdir}
  fi
  export "$dotdir=${0:a:h}"
  exec /bin/zsh -il
fi

/bin/rm -f -- "$ZDOTDIR/.zshenv"
/bin/rmdir -- "$ZDOTDIR"
if [[ -v DEVBOX_ORIGINAL_ZDOTDIR ]]; then
  export ZDOTDIR=$DEVBOX_ORIGINAL_ZDOTDIR
else
  unset ZDOTDIR
fi
unset DEVBOX_ORIGINAL_ZDOTDIR

_devbox_workspace_ready() {
  emulate -L zsh
  unfunction _devbox_workspace_ready
  if [[ $PWD != ` + workspace + ` ]]; then
    builtin cd -P -- ` + workspace + ` || exit 1
  fi
  local -a managed workspace_path
  local dir entry
` + pathSetup + `}

_devbox_workspace_first_line() {
  emulate -L zsh
  add-zle-hook-widget -d line-init _devbox_workspace_first_line
  zle -D _devbox_workspace_first_line
  unfunction _devbox_workspace_first_line
  _devbox_workspace_ready
  zle reset-prompt
}

_devbox_workspace_first_precmd() {
  add-zsh-hook -d precmd _devbox_workspace_first_precmd
  unfunction _devbox_workspace_first_precmd
  if [[ ! -o zle || ! -t 0 ]]; then
    unfunction _devbox_workspace_first_line
    _devbox_workspace_ready
    return
  fi
  # ZLE starts after the first round of precmd hooks, which can activate other runtimes.
  autoload -Uz add-zle-hook-widget
  zle -N _devbox_workspace_first_line
  add-zle-hook-widget line-init _devbox_workspace_first_line
}

if [[ -r "${ZDOTDIR-$HOME}/.zshenv" ]]; then
  source -- "${ZDOTDIR-$HOME}/.zshenv"
fi
autoload -Uz add-zsh-hook
add-zsh-hook precmd _devbox_workspace_first_precmd
`
}
