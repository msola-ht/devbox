package workspaceterminal

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"devbox/internal/devtools"
)

func terminalEnvironment(inherited []string, paths devtools.WorkspaceTerminalPaths) (env []string, sessionPath string, err error) {
	env = make([]string, 0, len(inherited)+1)
	var inheritedPath string
	for _, entry := range inherited {
		key, value, _ := strings.Cut(entry, "=")
		if strings.EqualFold(key, "PATH") {
			inheritedPath = value
		} else {
			env = append(env, entry)
		}
	}
	pathEntries := make([]string, 0, len(paths.Verified))
	for _, dir := range paths.Verified {
		if strings.ContainsRune(dir, os.PathListSeparator) {
			return nil, "", fmt.Errorf("工作区工具路径 %s 含有分号，无法加入终端 PATH", dir)
		}
		pathEntries = append(pathEntries, dir)
	}
	for _, dir := range filepath.SplitList(inheritedPath) {
		if !filepath.IsAbs(dir) || slices.ContainsFunc(paths.Managed, func(managed string) bool {
			return strings.EqualFold(filepath.Clean(dir), filepath.Clean(managed))
		}) {
			continue
		}
		if strings.ContainsRune(dir, os.PathListSeparator) {
			dir = "\"" + dir + "\""
		}
		pathEntries = append(pathEntries, dir)
	}
	sessionPath = strings.Join(pathEntries, string(os.PathListSeparator))
	return append(env, "PATH="+sessionPath), sessionPath, nil
}
