//go:build !ios

package workspaceterminal

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"devbox/internal/devtools"
)

func launchCommandFile(workspace *os.Root, paths devtools.WorkspaceTerminalPaths, bundleID string, beforeHandoff func() error) error {
	return launchLoginZsh(workspace.Name(), paths, "", func(startupFile string) error {
		name := filepath.Join(filepath.Dir(startupFile), "Devbox.command")
		script := "#!/bin/zsh -f\n/bin/rm -f -- \"$0\"\nexec " + loginZshCommand(startupFile) + "\n"
		if err := os.WriteFile(name, []byte(script), 0700); err != nil {
			return fmt.Errorf("无法写入终端启动文件：%w", err)
		}
		if err := beforeHandoff(); err != nil {
			return err
		}
		return runTerminalHandoff("/usr/bin/open", "-b", bundleID, name)
	})
}

func runTerminalHandoff(executable string, args ...string) error {
	output, err := exec.Command(executable, args...).CombinedOutput()
	if err != nil {
		if detail := strings.TrimSpace(string(output)); detail != "" {
			return errors.New(detail)
		}
		return err
	}
	return nil
}

func loginZshCommand(startupFile string) string {
	// launchLoginZsh generates this path with characters that need no quoting.
	return "/bin/zsh -f " + startupFile
}

func terminalPathSetup(paths devtools.WorkspaceTerminalPaths) (string, error) {
	var script strings.Builder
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
`)
	return script.String(), nil
}

func quoteShellWord(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'"'"'`) + "'"
}
