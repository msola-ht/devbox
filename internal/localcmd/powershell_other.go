//go:build !windows

package localcmd

// WindowsPowerShellPath returns an empty path on non-Windows platforms.
func WindowsPowerShellPath() string {
	return ""
}

// WindowsPowerShellArgs builds non-interactive arguments for running a PowerShell script.
func WindowsPowerShellArgs(script string) []string {
	return []string{"-NoLogo", "-NoProfile", "-NonInteractive", "-Command", script}
}
