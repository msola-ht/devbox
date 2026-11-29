//go:build windows

package localcmd

import (
	"os"
	"path/filepath"
)

// WindowsPowerShellPath returns the canonical path to Windows PowerShell.
func WindowsPowerShellPath() string {
	root := os.Getenv("SystemRoot")
	if root == "" {
		root = os.Getenv("WINDIR")
	}
	if root == "" {
		return "powershell.exe"
	}
	return filepath.Join(root, "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
}

// WindowsPowerShellArgs builds non-interactive arguments for running a script.
func WindowsPowerShellArgs(script string) []string {
	return []string{"-NoLogo", "-NoProfile", "-NonInteractive", "-Command", script}
}
