package devtools

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"

	"devbox/internal/projectdir"
)

// InstallTool is the fixed identifier of a tool Devbox can install.
type InstallTool string

const (
	toolHomebrew   InstallTool = "homebrew"
	toolWinGet     InstallTool = "winget"
	toolChocolatey InstallTool = "chocolatey"
	toolUV         InstallTool = "uv"
	toolRG         InstallTool = "ripgrep"
	toolJQ         InstallTool = "jq"
	toolGit        InstallTool = "git"
	toolGH         InstallTool = "gh"
	toolPython     InstallTool = "python"
	toolNode       InstallTool = "node"
	toolNPM        InstallTool = "npm"
	toolPNPM       InstallTool = "pnpm"
	toolZsh        InstallTool = "zsh"
	toolPowerShell InstallTool = "powershell"
)

// InstallChannel identifies the platform installer used by a tool card.
type InstallChannel string

const (
	channelHomebrew      InstallChannel = "homebrew"
	channelHomebrewSetup InstallChannel = "homebrew_setup"
	channelWinGet        InstallChannel = "winget"
	channelAppInstaller  InstallChannel = "app_installer"
	channelChocolatey    InstallChannel = "chocolatey"
	channelAPT           InstallChannel = "apt"
	channelAstral        InstallChannel = "astral"
	channelNPM           InstallChannel = "npm"
)

// ToolInstallOption is the installation option exposed on this machine.
type ToolInstallOption struct {
	Tool    InstallTool    `json:"tool"`
	Channel InstallChannel `json:"channel"`
}

type installSpec struct {
	channel         InstallChannel
	platforms       []string // "darwin", "windows", "ubuntu"
	arches          []string // empty matches all architectures
	packageID       string   // brew formula, winget package ID, or npm package spec
	packages        []string // apt package names
	installerType   string   // optional winget --installer-type value
	kegOnly         bool     // homebrew keg-only formula under opt/<formula>/bin
	minNodeMajor    int      // minimum Node.js major version for npm channel
	companion       InstallTool
	verifyCompanion bool
}

type installRecipe struct {
	name         string
	bin          string
	detect       func(*Service, context.Context, bool) ([]ToolDetection, error)
	detectScoped func(*Service, context.Context, string) ([]ToolDetection, error)
	specs        []installSpec
	scopedSpecs  []installSpec
}

var installToolOrder = []InstallTool{
	toolHomebrew,
	toolWinGet,
	toolChocolatey,
	toolUV,
	toolRG,
	toolJQ,
	toolGit,
	toolGH,
	toolPython,
	toolNode,
	toolNPM,
	toolPNPM,
	toolZsh,
	toolPowerShell,
}

var installRecipes = map[InstallTool]installRecipe{
	toolHomebrew: {
		name:   "Homebrew",
		bin:    "brew",
		detect: (*Service).DetectHomebrew,
		specs: []installSpec{
			{channel: channelHomebrewSetup, platforms: []string{"darwin"}},
		},
	},
	toolWinGet: {
		name:   "WinGet",
		bin:    "winget.exe",
		detect: (*Service).DetectWinGet,
		specs: []installSpec{
			{channel: channelAppInstaller, platforms: []string{"windows"}},
		},
	},
	toolChocolatey: {
		name:   "Chocolatey",
		bin:    "choco.exe",
		detect: (*Service).DetectChocolatey,
		specs: []installSpec{
			{channel: channelChocolatey, platforms: []string{"windows"}},
		},
	},
	toolUV: {
		name:         "uv",
		bin:          "uv",
		detect:       (*Service).DetectUV,
		detectScoped: (*Service).detectScopedUV,
		specs: []installSpec{
			{channel: channelHomebrew, platforms: []string{"darwin"}, packageID: "uv"},
			{channel: channelWinGet, platforms: []string{"windows"}, packageID: "astral-sh.uv"},
			{channel: channelAstral, platforms: []string{"ubuntu"}, arches: []string{"amd64", "arm64"}},
		},
		scopedSpecs: []installSpec{
			{channel: channelAstral, platforms: []string{"darwin", "linux", "windows"}, arches: []string{"amd64", "arm64"}},
		},
	},
	toolRG: {
		name:   "ripgrep",
		bin:    "rg",
		detect: (*Service).DetectRG,
		specs: []installSpec{
			{channel: channelHomebrew, platforms: []string{"darwin"}, packageID: "ripgrep"},
			{channel: channelWinGet, platforms: []string{"windows"}, packageID: "BurntSushi.ripgrep.MSVC"},
			{channel: channelAPT, platforms: []string{"ubuntu"}, packages: []string{"ripgrep"}},
		},
	},
	toolJQ: {
		name:   "jq",
		bin:    "jq",
		detect: (*Service).DetectJQ,
		specs: []installSpec{
			{channel: channelHomebrew, platforms: []string{"darwin"}, packageID: "jq"},
			{channel: channelWinGet, platforms: []string{"windows"}, packageID: "jqlang.jq"},
			{channel: channelAPT, platforms: []string{"ubuntu"}, packages: []string{"jq"}},
		},
	},
	toolGit: {
		name:   "Git",
		bin:    "git",
		detect: (*Service).DetectGit,
		specs: []installSpec{
			{channel: channelHomebrew, platforms: []string{"darwin"}, packageID: "git"},
			{channel: channelWinGet, platforms: []string{"windows"}, packageID: "Git.Git"},
			{channel: channelAPT, platforms: []string{"ubuntu"}, packages: []string{"git"}},
		},
	},
	toolGH: {
		name:   "GitHub CLI",
		bin:    "gh",
		detect: (*Service).DetectGH,
		specs: []installSpec{
			{channel: channelHomebrew, platforms: []string{"darwin"}, packageID: "gh"},
			{channel: channelWinGet, platforms: []string{"windows"}, packageID: "GitHub.cli"},
			{channel: channelAPT, platforms: []string{"ubuntu"}, packages: []string{"gh"}},
		},
	},
	toolPython: {
		name:   "Python",
		bin:    "python3",
		detect: (*Service).DetectPython,
		specs: []installSpec{
			{channel: channelHomebrew, platforms: []string{"darwin"}, packageID: "python"},
			{channel: channelWinGet, platforms: []string{"windows"}, packageID: "Python.Python.3.14"},
			{channel: channelAPT, platforms: []string{"ubuntu"}, packages: []string{"python3"}},
		},
	},
	toolNode: {
		name:   "Node.js",
		bin:    "node",
		detect: (*Service).DetectNode,
		specs: []installSpec{
			{channel: channelHomebrew, platforms: []string{"darwin"}, packageID: "node@24", kegOnly: true, companion: toolNPM, verifyCompanion: true},
			{channel: channelWinGet, platforms: []string{"windows"}, packageID: "OpenJS.NodeJS.LTS", installerType: "wix", companion: toolNPM, verifyCompanion: true},
			{channel: channelAPT, platforms: []string{"ubuntu"}, packages: []string{"nodejs", "npm"}, companion: toolNPM, verifyCompanion: true},
		},
	},
	toolNPM: {
		name:   "npm",
		bin:    "npm",
		detect: (*Service).DetectNPM,
		specs: []installSpec{
			{channel: channelHomebrew, platforms: []string{"darwin"}, packageID: "node@24", kegOnly: true, companion: toolNode, verifyCompanion: true},
			{channel: channelWinGet, platforms: []string{"windows"}, packageID: "OpenJS.NodeJS.LTS", installerType: "wix", companion: toolNode, verifyCompanion: true},
			{channel: channelAPT, platforms: []string{"ubuntu"}, packages: []string{"npm"}, companion: toolNode},
		},
	},
	toolPNPM: {
		name:   "pnpm",
		bin:    "pnpm",
		detect: (*Service).DetectPNPM,
		specs: []installSpec{
			{channel: channelHomebrew, platforms: []string{"darwin"}, packageID: "pnpm"},
			{channel: channelWinGet, platforms: []string{"windows"}, packageID: "pnpm.pnpm"},
			{channel: channelNPM, platforms: []string{"ubuntu"}, packageID: "pnpm@12", minNodeMajor: 18},
		},
	},
	toolZsh: {
		name:   "Zsh",
		bin:    "zsh",
		detect: (*Service).DetectZsh,
		specs: []installSpec{
			{channel: channelAPT, platforms: []string{"ubuntu"}, packages: []string{"zsh"}},
		},
	},
	toolPowerShell: {
		name:   "PowerShell 7",
		bin:    "pwsh",
		detect: (*Service).DetectPowerShell,
		specs: []installSpec{
			{channel: channelWinGet, platforms: []string{"windows"}, packageID: "Microsoft.PowerShell"},
		},
	},
}

type hostPlatform struct {
	goos     string
	goarch   string
	distroID string
}

var detectHostPlatform = sync.OnceValue(func() hostPlatform {
	platform := hostPlatform{goos: runtime.GOOS, goarch: runtime.GOARCH}
	if runtime.GOOS != "linux" {
		return platform
	}
	data, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return platform
	}
	for line := range bytes.SplitSeq(data, []byte("\n")) {
		if id, ok := strings.CutPrefix(string(line), "ID="); ok {
			platform.distroID = strings.Trim(strings.TrimSpace(id), "\"'")
			break
		}
	}
	return platform
})

func (spec installSpec) matches(platform hostPlatform) bool {
	if len(spec.arches) > 0 && !slices.Contains(spec.arches, platform.goarch) {
		return false
	}
	for _, candidate := range spec.platforms {
		if candidate == platform.goos {
			return true
		}
		if platform.goos == "linux" && candidate == platform.distroID {
			return true
		}
	}
	return false
}

func (recipe installRecipe) matchingSpecs(platform hostPlatform) []installSpec {
	var matched []installSpec
	for _, spec := range recipe.specs {
		if spec.matches(platform) {
			matched = append(matched, spec)
		}
	}
	return matched
}

func (recipe installRecipe) matchingScopedSpecs(platform hostPlatform) []installSpec {
	var matched []installSpec
	for _, spec := range recipe.scopedSpecs {
		if spec.matches(platform) {
			matched = append(matched, spec)
		}
	}
	return matched
}

// GetToolInstallOptions lists the installation channels supported on this machine.
func (s *Service) GetToolInstallOptions() []ToolInstallOption {
	platform := detectHostPlatform()
	options := make([]ToolInstallOption, 0, len(installToolOrder))
	for _, tool := range installToolOrder {
		recipe := installRecipes[tool]
		for _, spec := range recipe.matchingSpecs(platform) {
			options = append(options, ToolInstallOption{Tool: tool, Channel: spec.channel})
		}
	}
	return options
}

// GetScopedToolInstallOptions lists the installation channels supported inside a scoped directory.
func (s *Service) GetScopedToolInstallOptions() []ToolInstallOption {
	platform := detectHostPlatform()
	options := make([]ToolInstallOption, 0, len(installToolOrder))
	for _, tool := range installToolOrder {
		recipe := installRecipes[tool]
		for _, spec := range recipe.matchingScopedSpecs(platform) {
			options = append(options, ToolInstallOption{Tool: tool, Channel: spec.channel})
		}
	}
	return options
}

func normalizeScope(project string) string {
	dir := strings.TrimSpace(project)
	if dir == "" {
		return ""
	}
	return filepath.Clean(dir)
}

// DetectScopedTool detects a tool within a scoped home directory, falling back to
// global detection when project is empty or the tool does not support directory isolation.
func (s *Service) DetectScopedTool(ctx context.Context, tool InstallTool, project string, refresh bool) ([]ToolDetection, error) {
	recipe, ok := installRecipes[tool]
	if !ok {
		return nil, errors.New("未知的工具类型。")
	}
	dir := normalizeScope(project)
	if dir != "" && recipe.detectScoped != nil {
		return recipe.detectScoped(s, ctx, dir)
	}
	return recipe.detect(s, ctx, refresh)
}

// StartToolInstall starts the default supported installation channel for a tool.
func (s *Service) StartToolInstall(ctx context.Context, tool InstallTool) (ToolInstallTask, error) {
	return s.StartToolInstallWithChannel(ctx, tool, "")
}

// StartToolInstallWithChannel starts a tool installation using a specific channel
// when provided, or the first supported channel for this platform otherwise.
func (s *Service) StartToolInstallWithChannel(ctx context.Context, tool InstallTool, channel InstallChannel) (ToolInstallTask, error) {
	return s.StartScopedToolAction(ctx, tool, channel, "", installAction)
}

// StartScopedToolAction starts an install, update, or uninstall task for a tool
// in either global scope (project == "") or a scoped directory.
func (s *Service) StartScopedToolAction(
	ctx context.Context,
	tool InstallTool,
	channel InstallChannel,
	project string,
	action ToolInstallAction,
) (ToolInstallTask, error) {
	recipe, ok := installRecipes[tool]
	if !ok {
		return ToolInstallTask{}, errors.New("当前平台没有适用的安装渠道。")
	}
	dir := normalizeScope(project)
	if action == "" {
		action = installAction
	}
	switch action {
	case installAction, updateAction, uninstallAction:
	default:
		return ToolInstallTask{}, errors.New("不支持的操作类型。")
	}

	var specs []installSpec
	if dir != "" {
		root, err := projectdir.Open(dir)
		if err != nil {
			return ToolInstallTask{}, err
		}
		_ = root.Close()
		specs = recipe.matchingScopedSpecs(detectHostPlatform())
	} else {
		if action != installAction {
			return ToolInstallTask{}, errors.New("全局模式暂不支持此操作。")
		}
		specs = recipe.matchingSpecs(detectHostPlatform())
	}

	var selected installSpec
	found := false
	for _, spec := range specs {
		if channel == "" || spec.channel == channel {
			selected = spec
			found = true
			break
		}
	}
	if !found {
		return ToolInstallTask{}, errors.New("当前平台没有适用的安装渠道。")
	}
	engine, ok := channelEngines[selected.channel]
	if !ok {
		return ToolInstallTask{}, errors.New("该安装渠道暂不支持直接执行。")
	}

	initialMessage := fmt.Sprintf("正在检查 %s 安装位置…", recipe.name)
	cancelMessage := engine.cancelMessage(recipe)
	switch action {
	case updateAction:
		initialMessage = fmt.Sprintf("正在检查 %s 更新…", recipe.name)
		cancelMessage = fmt.Sprintf("已取消 %s 更新。", recipe.name)
	case uninstallAction:
		initialMessage = fmt.Sprintf("正在准备移除 %s…", recipe.name)
		cancelMessage = fmt.Sprintf("已取消 %s 卸载。", recipe.name)
	}

	return s.installation.start(ctx, installTarget{tool: tool, project: dir}, action, selected.channel, initialMessage, cancelMessage, func(ctx context.Context, job *toolInstallJob) (ToolInstallStatus, string) {
		return engine.run(ctx, installContext{
			service: s,
			tool:    tool,
			project: dir,
			action:  action,
			recipe:  recipe,
			spec:    selected,
			job:     job,
		})
	})
}

// StartWinGetUpdate updates the current user's App Installer to a newer stable release.
func (s *Service) StartWinGetUpdate(ctx context.Context) (ToolInstallTask, error) {
	if runtime.GOOS != "windows" {
		return ToolInstallTask{}, errors.New("WinGet 更新仅适用于 Windows。")
	}
	recipe := installRecipes[toolWinGet]
	engine := channelEngines[channelAppInstaller]
	return s.installation.start(ctx, installTarget{tool: toolWinGet}, updateAction, channelAppInstaller, "正在检查当前 WinGet…", engine.cancelMessage(recipe), func(ctx context.Context, job *toolInstallJob) (ToolInstallStatus, string) {
		return engine.run(ctx, installContext{
			service: s,
			tool:    toolWinGet,
			action:  updateAction,
			recipe:  recipe,
			spec:    installSpec{channel: channelAppInstaller},
			job:     job,
		})
	})
}

// GetToolInstall reads the most recent local installation for a tool.
func (s *Service) GetToolInstall(tool InstallTool) *ToolInstallTask {
	return s.GetScopedToolInstall(tool, "")
}

// GetScopedToolInstall reads the most recent task for a tool in the given scope.
func (s *Service) GetScopedToolInstall(tool InstallTool, project string) *ToolInstallTask {
	return s.installation.get(installTarget{tool: tool, project: normalizeScope(project)})
}

// CancelToolInstall requests cancellation of the matching local installation.
func (s *Service) CancelToolInstall(tool InstallTool, id int) *ToolInstallTask {
	return s.CancelScopedToolInstall(tool, "", id)
}

// CancelScopedToolInstall requests cancellation of a scoped tool task.
func (s *Service) CancelScopedToolInstall(tool InstallTool, project string, id int) *ToolInstallTask {
	return s.installation.cancel(installTarget{tool: tool, project: normalizeScope(project)}, id)
}

func availableForInstall(tool InstallTool, result ToolDetection) bool {
	if result.Status != statusAvailable {
		return false
	}
	if tool != toolPowerShell {
		return true
	}
	major, _, _ := strings.Cut(result.Version, ".")
	version, _ := strconv.Atoi(major)
	return result.Source != sourceSystem && version >= 7
}
