//go:build windows

package localcmd

import (
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

const windowsPowerShellRelativePath = `WindowsPowerShell\v1.0\powershell.exe`

// WindowsPowerShellPath returns the canonical path to Windows PowerShell.
func WindowsPowerShellPath() string {
	root := os.Getenv("SystemRoot")
	if root == "" {
		root = os.Getenv("WINDIR")
	}
	if root == "" {
		return "powershell.exe"
	}
	return filepath.Join(root, "System32", windowsPowerShellRelativePath)
}

// SystemWindowsPowerShellPath resolves the system executable independently of the caller's environment.
func SystemWindowsPowerShellPath() (string, error) {
	dir, err := windows.GetSystemDirectory()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, windowsPowerShellRelativePath), nil
}

// WindowsPowerShellArgs builds non-interactive arguments for running a script.
func WindowsPowerShellArgs(script string) []string {
	return []string{"-NoLogo", "-NoProfile", "-NonInteractive", "-Command", script}
}
