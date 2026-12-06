package workspaceterminal

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"devbox/internal/devtools"
	"devbox/internal/localcmd"

	"golang.org/x/sys/windows"
)

var terminalHosts = []terminalHost{
	{id: defaultTerminalID, label: "系统默认终端", locate: locateWindowsPowerShell, launch: launchPowerShellConsole},
	{id: "windows-terminal", label: "Windows Terminal", locate: locateWindowsTerminal, launch: launchWindowsTerminal},
}

func locateWindowsPowerShell() (string, error) {
	path, err := localcmd.SystemWindowsPowerShellPath()
	if err != nil {
		return "", err
	}
	return checkExecutable(path)
}

func locateWindowsTerminal() (string, error) {
	localData, err := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, windows.KF_FLAG_DEFAULT)
	if err != nil {
		return "", err
	}
	path, err := checkExecutable(filepath.Join(localData, "Microsoft", "WindowsApps", "wt.exe"))
	if errors.Is(err, os.ErrNotExist) {
		return "", errors.New("系统未找到 wt.exe 应用执行别名")
	}
	return path, err
}

func checkExecutable(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	// The WindowsApps launcher may be an application execution reparse point.
	if info.IsDir() {
		return "", fmt.Errorf("%s 是目录", path)
	}
	return path, nil
}

func launchPowerShellConsole(workspace *os.Root, paths devtools.WorkspaceTerminalPaths, executable string, beforeHandoff func() error) error {
	env, _, err := terminalEnvironment(os.Environ(), paths)
	if err != nil {
		return err
	}
	return startWindowsSession(workspace.Name(), env, windows.CREATE_NEW_CONSOLE, []string{executable, "-NoLogo", "-NoProfile"}, beforeHandoff)
}

func launchWindowsTerminal(workspace *os.Root, paths devtools.WorkspaceTerminalPaths, executable string, beforeHandoff func() error) error {
	powershell, err := locateWindowsPowerShell()
	if err != nil {
		return fmt.Errorf("无法定位系统 Windows PowerShell：%w", err)
	}
	env, sessionPath, err := terminalEnvironment(os.Environ(), paths)
	if err != nil {
		return err
	}

	// Apply PATH inside PowerShell after Windows Terminal applies its profile environment.
	// Base64 keeps the value a single literal through both wt and PowerShell parsers.
	encodedPath := base64.StdEncoding.EncodeToString([]byte(sessionPath))
	command := `$env:Path=[Text.Encoding]::UTF8.GetString([Convert]::FromBase64String('` + encodedPath + `'))`
	// The workspace reaches wt as the process working directory, separate from its command line.
	// new-tab and -d are supported by Windows Terminal 1.0.
	args := []string{executable, "new-tab", "-d", ".", strings.ReplaceAll(powershell, ";", `\;`),
		"-NoLogo", "-NoProfile", "-NoExit", "-Command", command}
	commandLine, err := windows.UTF16FromString(windows.ComposeCommandLine(args))
	if err != nil {
		return err
	}
	const maxCommandLine = 32767 // CreateProcessW limit, including the terminating NUL.
	if len(commandLine) > maxCommandLine {
		return errors.New("工作区会话 PATH 超出 Windows Terminal 启动长度限制，请缩短 PATH 或选择系统默认终端")
	}
	return startWindowsSession(workspace.Name(), env, 0, args, beforeHandoff)
}

func startWindowsSession(directory string, env []string, creationFlags uint32, args []string, beforeHandoff func() error) error {
	if err := beforeHandoff(); err != nil {
		return err
	}
	_, handle, err := syscall.StartProcess(args[0], args, &syscall.ProcAttr{
		Dir: directory,
		Env: env,
		// StartProcess sets STARTF_USESTDHANDLES. A new console replaces null
		// standard handles with its own even when that flag is set.
		Files: []uintptr{0, 0, 0},
		Sys: &syscall.SysProcAttr{
			CreationFlags:    creationFlags,
			NoInheritHandles: true,
		},
	})
	if err != nil {
		return err
	}
	_ = windows.CloseHandle(windows.Handle(handle))
	return nil
}
