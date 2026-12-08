package desktop

import (
	"runtime"

	"devbox/internal/devtools"
)

type toolDefinition struct {
	id          devtools.InstallTool
	name        string
	description string
	platform    string
}

type toolGroup struct {
	title  string
	paired bool
	tools  []toolDefinition
}

var toolGroups = []toolGroup{
	{title: "系统包管理器", paired: true, tools: []toolDefinition{
		{"homebrew", "Homebrew", "macOS 系统包管理器", "darwin"},
		{"winget", "WinGet", "Windows App Installer 提供的包管理器", "windows"},
		{"chocolatey", "Chocolatey", "Windows 软件包管理器", "windows"},
	}},
	{title: "Shell 与脚本", paired: true, tools: []toolDefinition{
		{"zsh", "Zsh", "命令行 Shell 与脚本环境", "unix"},
		{"powershell", "PowerShell", "命令行 Shell 与脚本环境", "windows"},
	}},
	{title: "基础工具", tools: []toolDefinition{
		{"git", "Git", "版本控制工具", ""},
		{"gh", "gh", "GitHub 命令行工具", ""},
		{"jq", "jq", "JSON 处理工具", ""},
		{"ripgrep", "rg", "文本搜索工具", ""},
	}},
	{title: "Python", tools: []toolDefinition{
		{"uv", "uv", "Python 包与项目管理工具", ""},
		{"python", "Python", "Python 3 解释器", ""},
	}},
	{title: "JavaScript", tools: []toolDefinition{
		{"node", "Node.js", "JavaScript 运行时", ""},
		{"npm", "npm", "JavaScript 包管理器", ""},
		{"pnpm", "pnpm", "JavaScript 包管理器", ""},
	}},
}

func (t toolDefinition) visible() bool {
	return t.platform == "" || t.platform == runtime.GOOS ||
		t.platform == "unix" && (runtime.GOOS == "darwin" || runtime.GOOS == "linux")
}

var toolStatusLabels = map[devtools.ToolStatus]string{
	"available": "已就绪", "not_found": "未检测到", "failed": "检测失败",
	"unsupported": "不适用", "project_unavailable": "工作区不可用",
	"unverified": "来源待确认", "execution_blocked": "禁止执行",
}

var toolChannels = map[devtools.InstallChannel]struct {
	label string
	help  string
}{
	"homebrew":       {"通过 Homebrew 安装", "https://docs.brew.sh/Installation"},
	"homebrew_setup": {"查看 Homebrew 安装说明", "https://docs.brew.sh/Installation"},
	"winget":         {"通过 WinGet 安装", "https://learn.microsoft.com/windows/package-manager/winget/#install-winget"},
	"app_installer":  {"安装 WinGet", "https://learn.microsoft.com/windows/package-manager/winget/#install-winget"},
	"chocolatey":     {"安装 Chocolatey", "https://chocolatey.org/install"},
	"apt":            {"通过 APT 安装", "https://documentation.ubuntu.com/server/how-to/software/package-management/"},
	"astral":         {"安装到用户工具目录", ""},
	"npm":            {"通过 npm 安装到用户目录", ""},
	"github_release": {"从官方发行包安装", ""},
	"node_release":   {"从 Node.js 官方发行包安装", ""},
	"pnpm_release":   {"从 pnpm 官方发行包安装", ""},
	"portable_git":   {"安装 PortableGit", ""},
}
