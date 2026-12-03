package projectdir

import (
	"os"
	"runtime"
	"strings"
)

// ApplyHomeEnv returns an environment slice with user home variables overridden
// to homeDir. When homeDir is empty (global mode), baseEnv is returned as-is
// (or os.Environ() when baseEnv is nil).
//
// On macOS and Linux it overrides HOME. On Windows it overrides USERPROFILE and HOME.
func ApplyHomeEnv(baseEnv []string, homeDir string) ([]string, error) {
	if baseEnv == nil {
		baseEnv = os.Environ()
	}
	dir := strings.TrimSpace(homeDir)
	if dir == "" {
		return baseEnv, nil
	}
	root, err := Open(dir)
	if err != nil {
		return nil, err
	}
	_ = root.Close()
	return overrideHomeEnv(baseEnv, dir, runtime.GOOS), nil
}

func overrideHomeEnv(environ []string, homeDir, goos string) []string {
	isWindows := goos == "windows"
	filtered := make([]string, 0, len(environ)+2)
	for _, entry := range environ {
		name, _, _ := strings.Cut(entry, "=")
		if isWindows {
			switch strings.ToUpper(name) {
			case "HOME", "USERPROFILE":
				continue
			}
		} else if name == "HOME" {
			continue
		}
		filtered = append(filtered, entry)
	}
	if isWindows {
		return append(filtered, "USERPROFILE="+homeDir, "HOME="+homeDir)
	}
	return append(filtered, "HOME="+homeDir)
}
