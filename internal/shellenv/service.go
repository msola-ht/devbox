package shellenv

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"devbox/internal/localcmd"
	"devbox/internal/runtimeenv"
)

const (
	blockStart = "# >>> devbox path >>>"
	blockEnd   = "# <<< devbox path <<<"
)

var errMalformedBlock = errors.New("Shell 配置文件中的 Devbox PATH 标记块不完整，请手动检查后再试。")

// PathStatus describes whether a tool directory is in PATH or managed in the user's shell profile.
type PathStatus struct {
	Supported     bool   `json:"supported"`
	Dir           string `json:"dir"`
	InProcessPath bool   `json:"inProcessPath"`
	InProfile     bool   `json:"inProfile"`
	Managed       bool   `json:"managed"`
	ProfilePath   string `json:"profilePath"`
	ExportCommand string `json:"exportCommand"`
	BackupPath    string `json:"backupPath,omitempty"`
}

type shellProfile struct {
	home      string
	fullPath  string
	display   string
	supported bool
}

// Service manages opt-in Devbox PATH entries inside the user's shell profile.
type Service struct {
	mu      sync.Mutex
	env     *runtimeenv.Service
	commits profileCommits
}

// NewService creates a shell environment helper backed by runtimeenv.Service.
func NewService(env *runtimeenv.Service) *Service {
	return &Service{env: env}
}

// GetPathStatus inspects whether dir is already in PATH or managed by Devbox in the login shell profile.
func (s *Service) GetPathStatus(ctx context.Context, dir string, refresh bool) (PathStatus, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.inspect(ctx, dir, refresh)
}

// AddPath adds dir to the Devbox-managed block in the user's shell profile.
func (s *Service) AddPath(ctx context.Context, dir string) (PathStatus, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.update(ctx, dir, true)
}

// RemovePath removes dir from the Devbox-managed block in the user's shell profile.
func (s *Service) RemovePath(ctx context.Context, dir string) (PathStatus, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.update(ctx, dir, false)
}

func (s *Service) inspect(ctx context.Context, dir string, refresh bool) (PathStatus, error) {
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		return PathStatus{Supported: false, Dir: dir}, nil
	}
	clean, err := sanitizeDir(dir)
	if err != nil {
		return PathStatus{}, err
	}
	profile, err := s.resolveProfile(ctx, refresh)
	if err != nil {
		return PathStatus{}, err
	}
	if !profile.supported {
		return PathStatus{Supported: false, Dir: clean}, nil
	}
	snapshot, err := readProfile(ctx, profile.fullPath)
	if err != nil {
		return PathStatus{}, err
	}
	managedDirs, err := parseManagedDirs(snapshot.content)
	if err != nil {
		return PathStatus{}, err
	}
	return buildPathStatus(clean, profile, snapshot.content, managedDirs), nil
}

func (s *Service) update(ctx context.Context, dir string, add bool) (PathStatus, error) {
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		return PathStatus{}, errors.New("当前平台不支持自动写入 Shell PATH 配置。")
	}
	clean, err := sanitizeDir(dir)
	if err != nil {
		return PathStatus{}, err
	}
	if add {
		info, statErr := os.Stat(clean)
		if statErr != nil || !info.IsDir() {
			return PathStatus{}, errors.New("目标目录不存在或无法访问。")
		}
	}
	profile, err := s.resolveProfile(ctx, false)
	if err != nil {
		return PathStatus{}, err
	}
	if !profile.supported {
		return PathStatus{}, errors.New("当前默认登录 Shell 暂不支持自动写入 PATH，请手动配置。")
	}
	targetFile, err := resolveWritableTarget(profile.fullPath)
	if err != nil {
		return PathStatus{}, fmt.Errorf("无法定位 %s 的写入目标（%v）。", profile.display, err)
	}
	snapshot, err := readProfile(ctx, targetFile)
	if err != nil {
		return PathStatus{}, fmt.Errorf("无法读取 %s（%v）。", profile.display, err)
	}
	content := snapshot.content
	nextContent, managedDirs, changed, err := rewriteManagedBlock(content, clean, add)
	if err != nil {
		return PathStatus{}, err
	}
	var backupPath string
	if changed {
		backupPath, err = s.writeProfile(ctx, targetFile, snapshot, nextContent)
		if err != nil {
			return PathStatus{}, fmt.Errorf("无法写入 %s（%v）。", profile.display, err)
		}
		content = nextContent
	}
	status := buildPathStatus(clean, profile, content, managedDirs)
	status.BackupPath = backupPath
	return status, nil
}

func buildPathStatus(clean string, profile shellProfile, content string, managedDirs []string) PathStatus {
	managed := slices.Contains(managedDirs, clean)
	return PathStatus{
		Supported:     true,
		Dir:           clean,
		InProcessPath: isDirInEnvPath(clean),
		InProfile:     managed || profileMentionsDir(content, clean, profile.home),
		Managed:       managed,
		ProfilePath:   profile.display,
		ExportCommand: formatExportLine(clean),
	}
}

func (s *Service) resolveProfile(ctx context.Context, refresh bool) (shellProfile, error) {
	info, err := s.env.Get(ctx, refresh)
	if err != nil {
		return shellProfile{}, err
	}
	shell := strings.TrimSpace(info.LoginShell)
	if shell == "" {
		return shellProfile{}, errors.New("无法确定默认登录 Shell，请检查系统账户的 Shell 设置后重试，或手动配置 PATH。")
	}
	home := info.HomeDir
	if home == "" {
		home, err = os.UserHomeDir()
		if err != nil {
			return shellProfile{}, errors.New("无法确定用户主目录。")
		}
	}
	if !filepath.IsAbs(home) {
		return shellProfile{}, errors.New("用户主目录不是绝对路径，请手动配置 PATH。")
	}
	profileDir := home
	var name string
	switch filepath.Base(shell) {
	case "zsh":
		name = ".zshrc"
		profileDir, err = resolveZshDirectory(ctx, shell)
		if err != nil {
			return shellProfile{}, err
		}
	case "bash":
		if runtime.GOOS == "darwin" {
			name, err = bashLoginProfile(ctx, home)
			if err != nil {
				return shellProfile{}, err
			}
		} else {
			name = ".bashrc"
		}
	case "sh", "dash", "ash", "ksh":
		name = ".profile"
	default:
		// Non-POSIX shells such as fish/csh/tcsh use incompatible syntax/profile files.
		return shellProfile{home: home, supported: false}, nil
	}
	fullPath := filepath.Join(profileDir, name)
	display := fullPath
	if filepath.Clean(profileDir) == filepath.Clean(home) {
		display = "~/" + name
	}
	return shellProfile{
		home:      home,
		fullPath:  fullPath,
		display:   display,
		supported: true,
	}, nil
}

// A non-interactive Zsh reads .zshenv, where ZDOTDIR is commonly set, without
// loading interactive plugins from .zshrc. Delimit the result from startup output.
func resolveZshDirectory(ctx context.Context, shell string) (string, error) {
	if !filepath.IsAbs(shell) {
		return "", errors.New("默认 Zsh 不是绝对路径，请手动配置 PATH。")
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	const marker = "\x00devbox-zdotdir\x00"
	output, err := localcmd.Output(ctx, shell, []string{"-c", `printf '\000devbox-zdotdir\000%s\000' "${ZDOTDIR-$HOME}"`}, nil)
	if err != nil {
		return "", fmt.Errorf("无法读取 Zsh 配置目录，请重试或手动配置 PATH（%w）。", err)
	}
	_, result, found := strings.Cut(string(output), marker)
	dir, _, terminated := strings.Cut(result, "\x00")
	if !found || !terminated || !filepath.IsAbs(dir) {
		return "", errors.New("Zsh 未返回有效的绝对配置目录，请手动配置 PATH。")
	}
	return dir, nil
}

func resolveWritableTarget(profilePath string) (string, error) {
	info, err := os.Lstat(profilePath)
	if errors.Is(err, fs.ErrNotExist) {
		return profilePath, nil
	}
	if err != nil {
		return "", err
	}
	target := profilePath
	if info.Mode()&os.ModeSymlink != 0 {
		resolved, err := filepath.EvalSymlinks(profilePath)
		if err != nil {
			return "", errors.New("配置文件符号链接无效或目标不存在")
		}
		targetInfo, err := os.Stat(resolved)
		if err != nil {
			return "", err
		}
		info = targetInfo
		target = resolved
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("配置文件不是普通文件")
	}
	return target, nil
}

func sanitizeDir(dir string) (string, error) {
	trimmed := strings.TrimSpace(dir)
	if trimmed == "" || !filepath.IsAbs(trimmed) {
		return "", errors.New("需要提供有效的绝对目录路径。")
	}
	clean := filepath.Clean(trimmed)
	if strings.ContainsAny(clean, "\r\n\x00\"`$\\':") {
		return "", errors.New("目录路径包含不支持的特殊字符，请手动配置 PATH。")
	}
	return clean, nil
}

func formatExportLine(dir string) string {
	return fmt.Sprintf(`export PATH="%s:$PATH"`, dir)
}

func parseExportDir(line string) (string, bool) {
	trimmed := strings.TrimSpace(line)
	const prefix = `export PATH="`
	const suffix = `:$PATH"`
	if !strings.HasPrefix(trimmed, prefix) || !strings.HasSuffix(trimmed, suffix) {
		return "", false
	}
	dir := strings.TrimSuffix(strings.TrimPrefix(trimmed, prefix), suffix)
	if dir == "" {
		return "", false
	}
	return filepath.Clean(dir), true
}

func dirProfileCandidates(dir, home string) []string {
	candidates := []string{dir}
	if home == "" {
		return candidates
	}
	cleanHome := filepath.Clean(home)
	rel, err := filepath.Rel(cleanHome, dir)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		if resolvedHome, symErr := filepath.EvalSymlinks(cleanHome); symErr == nil {
			rel, err = filepath.Rel(resolvedHome, dir)
		}
	}
	if err == nil && rel != "." && !strings.HasPrefix(rel, "..") {
		unixRel := filepath.ToSlash(rel)
		candidates = append(candidates, "$HOME/"+unixRel, "${HOME}/"+unixRel, "~/"+unixRel)
	}
	return candidates
}

func profileMentionsDir(content, dir, home string) bool {
	candidates := dirProfileCandidates(dir, home)
	for line := range strings.SplitSeq(content, "\n") {
		code, _, _ := strings.Cut(line, "#")
		trimmed := strings.TrimSpace(code)
		if trimmed == "" {
			continue
		}
		if !strings.Contains(trimmed, "PATH") && !strings.Contains(trimmed, "path") {
			continue
		}
		for _, candidate := range candidates {
			if containsDirBoundary(trimmed, candidate) {
				return true
			}
		}
	}
	return false
}

func containsDirBoundary(line, dir string) bool {
	for offset := 0; offset < len(line); {
		idx := strings.Index(line[offset:], dir)
		if idx < 0 {
			return false
		}
		start := offset + idx
		end := start + len(dir)
		beforeOK := start == 0 || isPathBoundary(line[start-1])
		afterOK := end == len(line) || isPathBoundary(line[end])
		if beforeOK && afterOK {
			return true
		}
		offset = start + len(dir)
	}
	return false
}

func isPathBoundary(b byte) bool {
	switch b {
	case ' ', '\t', '"', '\'', ':', '=', '(', ')', ';':
		return true
	default:
		return false
	}
}

func isDirInEnvPath(target string) bool {
	resolvedTarget, _ := filepath.EvalSymlinks(target)
	for _, entry := range filepath.SplitList(os.Getenv("PATH")) {
		if entry == "" {
			continue
		}
		cleanEntry := filepath.Clean(entry)
		if cleanEntry == target {
			return true
		}
		if resolvedTarget != "" {
			if resolvedEntry, err := filepath.EvalSymlinks(cleanEntry); err == nil && resolvedEntry == resolvedTarget {
				return true
			}
		}
	}
	return false
}

func parseManagedDirs(content string) ([]string, error) {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	startIdx, endIdx, found, err := findManagedBlock(lines)
	if err != nil || !found {
		return nil, err
	}
	var dirs []string
	for _, line := range lines[startIdx+1 : endIdx] {
		if dir, ok := parseExportDir(line); ok {
			dirs = append(dirs, dir)
		}
	}
	return dirs, nil
}

func findManagedBlock(lines []string) (startIdx, endIdx int, found bool, err error) {
	startIdx, endIdx = -1, -1
	for i, line := range lines {
		switch strings.TrimSpace(line) {
		case blockStart:
			if startIdx >= 0 {
				return -1, -1, false, errMalformedBlock
			}
			startIdx = i
		case blockEnd:
			if startIdx < 0 || endIdx >= 0 {
				return -1, -1, false, errMalformedBlock
			}
			endIdx = i
		}
	}
	if startIdx >= 0 && endIdx < 0 {
		return -1, -1, false, errMalformedBlock
	}
	if startIdx >= 0 {
		return startIdx, endIdx, true, nil
	}
	return -1, -1, false, nil
}

func rewriteManagedBlock(content, targetDir string, add bool) (next string, dirs []string, changed bool, err error) {
	normalized := strings.ReplaceAll(content, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	if len(lines) == 1 && lines[0] == "" {
		lines = nil
	}
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}

	startIdx, endIdx, found, err := findManagedBlock(lines)
	if err != nil {
		return "", nil, false, err
	}
	if found {
		for _, line := range lines[startIdx+1 : endIdx] {
			if dir, ok := parseExportDir(line); ok && !slices.Contains(dirs, dir) {
				dirs = append(dirs, dir)
			}
		}
	}

	if add {
		if slices.Contains(dirs, targetDir) {
			return content, dirs, false, nil
		}
		dirs = append(dirs, targetDir)
	} else {
		if !slices.Contains(dirs, targetDir) {
			return content, dirs, false, nil
		}
		dirs = slices.DeleteFunc(dirs, func(dir string) bool { return dir == targetDir })
	}

	var block []string
	if len(dirs) > 0 {
		block = append(block, blockStart)
		for _, dir := range dirs {
			block = append(block, formatExportLine(dir))
		}
		block = append(block, blockEnd)
	}

	var out []string
	if found {
		before := lines[:startIdx]
		after := lines[endIdx+1:]
		if len(block) == 0 {
			for len(before) > 0 && strings.TrimSpace(before[len(before)-1]) == "" &&
				(len(after) == 0 || strings.TrimSpace(after[0]) == "") {
				before = before[:len(before)-1]
			}
			out = append(out, before...)
			out = append(out, after...)
		} else {
			out = append(out, before...)
			out = append(out, block...)
			out = append(out, after...)
		}
	} else if len(block) > 0 {
		out = append(out, lines...)
		if len(out) > 0 && strings.TrimSpace(out[len(out)-1]) != "" {
			out = append(out, "")
		}
		out = append(out, block...)
	} else {
		out = lines
	}

	if len(out) == 0 {
		return "", dirs, true, nil
	}
	return strings.Join(out, "\n") + "\n", dirs, true, nil
}
