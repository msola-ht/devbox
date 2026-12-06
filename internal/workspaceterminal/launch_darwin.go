//go:build !ios

package workspaceterminal

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"devbox/internal/devtools"
)

func launch(ctx context.Context, workspace *os.Root, paths devtools.WorkspaceTerminalPaths) error {
	script, err := terminalCommand(workspace.Name(), paths)
	if err != nil {
		return err
	}
	file, err := os.CreateTemp("", "devbox-terminal-*.command")
	if err != nil {
		return fmt.Errorf("无法创建终端启动文件：%w", err)
	}
	name := file.Name()
	handedOff := false
	defer func() {
		if !handedOff {
			_ = os.Remove(name)
		}
	}()

	_, writeErr := file.WriteString(script)
	chmodErr := file.Chmod(0700)
	closeErr := file.Close()
	if err := errors.Join(writeErr, chmodErr, closeErr); err != nil {
		return fmt.Errorf("无法写入终端启动文件：%w", err)
	}
	if err := checkWorkspaceForLaunch(ctx, workspace, paths); err != nil {
		return err
	}
	// After dispatch, Terminal owns the session and consumes the command file asynchronously.
	output, err := exec.Command("/usr/bin/open", "-b", "com.apple.Terminal", name).CombinedOutput()
	if err != nil {
		if detail := strings.TrimSpace(string(output)); detail != "" {
			return fmt.Errorf("无法打开 macOS 终端：%s", detail)
		}
		return fmt.Errorf("无法打开 macOS 终端：%w", err)
	}
	handedOff = true
	return nil
}

func terminalCommand(directory string, paths devtools.WorkspaceTerminalPaths) (string, error) {
	var script strings.Builder
	script.WriteString("#!/bin/zsh -f\n/bin/rm -f -- \"$0\"\n")
	fmt.Fprintf(&script, "builtin cd -P -- %s || exit 1\n", quoteShellWord(directory))
	script.WriteString("managed=(")
	for _, dir := range paths.Managed {
		fmt.Fprintf(&script, " %s", quoteShellWord(dir))
	}
	script.WriteString(" )\nworkspace_path=(")
	for _, dir := range paths.Verified {
		if strings.ContainsRune(dir, os.PathListSeparator) {
			return "", fmt.Errorf("工作区工具路径 %s 含有冒号，无法加入终端 PATH", dir)
		}
		fmt.Fprintf(&script, " %s", quoteShellWord(dir))
	}
	script.WriteString(` )
for entry in "${path[@]}"; do
  [[ $entry = /* ]] || continue
  for dir in "${managed[@]}"; do
    if [[ ${entry:a} = "$dir" || "$entry" -ef "$dir" ]]; then
      continue 2
    fi
  done
  workspace_path+=("$entry")
done
path=("${workspace_path[@]}")
export PATH
exec /bin/zsh -fi
`)
	return script.String(), nil
}

func quoteShellWord(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'"'"'`) + "'"
}
