//go:build !ios

package workspaceterminal

import (
	"errors"
	"os"
	"runtime"
	"sync"

	"devbox/internal/devtools"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

var terminalHosts = []terminalHost{
	macTerminalHost(defaultTerminalID, "终端（系统自带）", "com.apple.Terminal", launchCommandFile),
	macTerminalHost("iterm2", "iTerm2", iterm2BundleID, launchITerm2),
	macTerminalHost("ghostty", "Ghostty", "com.mitchellh.ghostty", launchGhostty),
}

func macTerminalHost(id, label, bundleID string, launch func(*os.Root, devtools.WorkspaceTerminalPaths, string, func() error) error) terminalHost {
	return terminalHost{
		id:    id,
		label: label,
		locate: func() (string, error) {
			if err := findTerminalApplication(bundleID); err != nil {
				return "", err
			}
			return bundleID, nil
		},
		launch: launch,
	}
}

var loadAppKit = sync.OnceValue(func() error {
	_, err := purego.Dlopen("/System/Library/Frameworks/AppKit.framework/AppKit", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	return err
})

func findTerminalApplication(bundleID string) error {
	if err := loadAppKit(); err != nil {
		return err
	}
	// NSWorkspace supports this lookup on any thread. Keep the pool on its OS thread.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(objc.RegisterName("new"))
	defer pool.Send(objc.RegisterName("drain"))
	identifier := objc.ID(objc.GetClass("NSString")).Send(objc.RegisterName("stringWithUTF8String:"), bundleID)
	workspace := objc.ID(objc.GetClass("NSWorkspace")).Send(objc.RegisterName("sharedWorkspace"))
	if workspace.Send(objc.RegisterName("URLForApplicationWithBundleIdentifier:"), identifier) == 0 {
		return errors.New("系统未找到此应用")
	}
	return nil
}
