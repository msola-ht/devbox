package desktop

import (
	"runtime"

	"devbox/internal/devtools"
)

type toolDefinition struct {
	id                   devtools.InstallTool
	name                 string
	description          string
	platform             string
	scopedStandalone     bool
	scopedBundledWith    devtools.InstallTool
	globalPrerequisite   devtools.InstallTool
	workspaceReplaceable bool
	relatedOnTaskDone    []devtools.InstallTool
	scopedRelatedChanges []devtools.InstallTool
}

type toolGroup struct {
	title  string
	paired bool
	tools  []toolDefinition
}

var toolGroups = []toolGroup{
	{title: "系统包管理器", paired: true, tools: []toolDefinition{
		{id: "homebrew", name: "Homebrew", description: "macOS 系统包管理器", platform: "darwin"},
		{id: "winget", name: "WinGet", description: "Windows App Installer 提供的包管理器", platform: "windows"},
		{id: "chocolatey", name: "Chocolatey", description: "Windows 软件包管理器", platform: "windows"},
	}},
	{title: "Shell 与脚本", paired: true, tools: []toolDefinition{
		{id: "zsh", name: "Zsh", description: "命令行 Shell 与脚本环境", platform: "unix"},
		{id: "powershell", name: "PowerShell", description: "命令行 Shell 与脚本环境", platform: "windows"},
	}},
	{title: "基础工具", tools: []toolDefinition{
		{id: "git", name: "Git", description: "版本控制工具"},
		{id: "gh", name: "gh", description: "GitHub 命令行工具", workspaceReplaceable: true},
		{id: "jq", name: "jq", description: "JSON 处理工具", workspaceReplaceable: true},
		{id: "ripgrep", name: "rg", description: "文本搜索工具", workspaceReplaceable: true},
	}},
	{title: "Python", tools: []toolDefinition{
		{id: "uv", name: "uv", description: "Python 包与项目管理工具", workspaceReplaceable: true, relatedOnTaskDone: []devtools.InstallTool{"python"}, scopedRelatedChanges: []devtools.InstallTool{"python"}},
		{id: "python", name: "Python", description: "Python 3 解释器", scopedStandalone: true},
	}},
	{title: "JavaScript", tools: []toolDefinition{
		{id: "node", name: "Node.js", description: "JavaScript 运行时", relatedOnTaskDone: []devtools.InstallTool{"npm"}},
		{id: "npm", name: "npm", description: "JavaScript 包管理器", scopedBundledWith: "node", globalPrerequisite: "node", relatedOnTaskDone: []devtools.InstallTool{"node"}},
		{id: "pnpm", name: "pnpm", description: "JavaScript 包管理器"},
	}},
}

func (t toolDefinition) visible() bool {
	return t.platform == "" || t.platform == runtime.GOOS ||
		t.platform == "unix" && (runtime.GOOS == "darwin" || runtime.GOOS == "linux")
}

func (t toolDefinition) isBundledInWorkspace(project string) bool {
	return project != "" && t.scopedBundledWith != ""
}

func toolDisplayName(id devtools.InstallTool) string {
	for _, group := range toolGroups {
		for _, tool := range group.tools {
			if tool.id == id {
				return tool.name
			}
		}
	}
	return string(id)
}

var toolStatusLabels = map[devtools.ToolStatus]string{
	"available":           "已就绪",
	"not_found":           "未检测到",
	"failed":              "检测失败",
	"unsupported":         "不适用",
	"project_unavailable": "工作区不可用",
	"unverified":          "来源待确认",
	"execution_blocked":   "禁止执行",
}

func toolStatusLabel(status devtools.ToolStatus) string {
	if label, ok := toolStatusLabels[status]; ok {
		return label
	}
	return string(status)
}

type channelMeta struct {
	label                   string
	help                    string
	docOnly                 bool
	workspaceLabel          string
	preservesDirOnUninstall bool
	showsPathDir            bool
}

var toolChannels = map[devtools.InstallChannel]channelMeta{
	"homebrew":       {label: "通过 Homebrew 安装", help: "https://docs.brew.sh/Installation"},
	"homebrew_setup": {label: "查看 Homebrew 安装说明", help: "https://docs.brew.sh/Installation", docOnly: true},
	"winget":         {label: "通过 WinGet 安装", help: "https://learn.microsoft.com/windows/package-manager/winget/#install-winget"},
	"app_installer":  {label: "安装 WinGet", help: "https://learn.microsoft.com/windows/package-manager/winget/#install-winget"},
	"chocolatey":     {label: "安装 Chocolatey", help: "https://chocolatey.org/install"},
	"apt":            {label: "通过 APT 安装", help: "https://documentation.ubuntu.com/server/how-to/software/package-management/"},
	"astral":         {label: "安装到用户工具目录"},
	"npm":            {label: "通过 npm 安装到用户目录"},
	"github_release": {label: "从官方发行包安装"},
	"node_release":   {label: "从 Node.js 官方发行包安装", preservesDirOnUninstall: true, showsPathDir: true},
	"pnpm_release":   {label: "从 pnpm 官方发行包安装", preservesDirOnUninstall: true, showsPathDir: true},
	"portable_git":   {label: "安装 PortableGit", workspaceLabel: "安装 PortableGit", preservesDirOnUninstall: true, showsPathDir: true},
	"python_uv":      {label: "通过 uv 创建工作区虚拟环境"},
}

func toolChannelInfo(channel devtools.InstallChannel) channelMeta {
	if meta, ok := toolChannels[channel]; ok {
		return meta
	}
	if channel == "" {
		return channelMeta{label: "安装"}
	}
	return channelMeta{label: "通过 " + string(channel) + " 安装"}
}

func channelIsDocOnly(tool devtools.InstallTool, channel devtools.InstallChannel, failed bool) bool {
	if toolChannelInfo(channel).docOnly {
		return true
	}
	return tool == "chocolatey" && failed
}

type taskOutcome uint8

const (
	taskOutcomeNone taskOutcome = iota
	taskOutcomeActive
	taskOutcomeSuccess
	taskOutcomeWarning
	taskOutcomeError
	taskOutcomeCanceled
)

func taskOutcomeOf(task *devtools.ToolInstallTask) taskOutcome {
	if task == nil {
		return taskOutcomeNone
	}
	switch task.Status {
	case "running", "canceling":
		return taskOutcomeActive
	case "succeeded":
		return taskOutcomeSuccess
	case "missing_homebrew", "missing_installer", "not_detected":
		return taskOutcomeWarning
	case "failed":
		return taskOutcomeError
	case "canceled":
		return taskOutcomeCanceled
	default:
		return taskOutcomeNone
	}
}

func taskActive(task *devtools.ToolInstallTask) bool {
	return taskOutcomeOf(task) == taskOutcomeActive
}

func cancelTaskLabel(task *devtools.ToolInstallTask) string {
	if task == nil {
		return "取消任务"
	}
	switch task.Action {
	case "install":
		return "取消安装"
	case "update":
		return "取消更新"
	case "uninstall":
		return "取消卸载"
	case "replace":
		return "取消替换"
	case "switch_node":
		return "取消切换"
	case "restore_node":
		return "取消切回"
	case "restore_venv":
		return "取消恢复"
	case "delete_venv_backup":
		return "取消删除"
	default:
		return "取消任务"
	}
}
