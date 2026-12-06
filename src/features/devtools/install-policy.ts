import type { InstallChannel, InstallTool, ToolDetection, ToolInstallAction } from "@/mygo";

interface InstallHelpLink {
  label: string;
  href: string;
}

type ChannelDescriptor =
  | {
      kind: "guide";
      label: string;
      help: InstallHelpLink;
    }
  | {
      kind: "managed";
      label: string;
      help?: InstallHelpLink;
      downloadProgress?: boolean;
      workspaceCommands?: string;
    };

const channelDescriptors: Record<InstallChannel, ChannelDescriptor> = {
  homebrew: {
    kind: "managed",
    label: "通过 Homebrew 安装",
    help: { label: "Homebrew 安装说明", href: "https://docs.brew.sh/Installation" },
  },
  homebrew_setup: {
    kind: "guide",
    label: "查看 Homebrew 安装说明",
    help: { label: "查看 Homebrew 安装说明", href: "https://docs.brew.sh/Installation" },
  },
  winget: {
    kind: "managed",
    label: "通过 WinGet 安装",
    help: {
      label: "WinGet 安装说明",
      href: "https://learn.microsoft.com/windows/package-manager/winget/#install-winget",
    },
  },
  app_installer: {
    kind: "managed",
    label: "安装 WinGet",
    help: {
      label: "WinGet 官方说明",
      href: "https://learn.microsoft.com/windows/package-manager/winget/#install-winget",
    },
  },
  chocolatey: {
    kind: "managed",
    label: "安装 Chocolatey",
    help: { label: "Chocolatey 官方安装说明", href: "https://chocolatey.org/install" },
  },
  apt: {
    kind: "managed",
    label: "通过 APT 安装",
    help: {
      label: "APT 安装说明",
      href: "https://documentation.ubuntu.com/server/how-to/software/package-management/",
    },
  },
  astral: {
    kind: "managed",
    label: "安装到用户工具目录",
    downloadProgress: true,
  },
  npm: {
    kind: "managed",
    label: "通过 npm 安装到用户目录",
  },
  github_release: {
    kind: "managed",
    label: "从官方发行包安装",
    downloadProgress: true,
  },
  node_release: {
    kind: "managed",
    label: "从 Node.js 官方发行包安装",
    downloadProgress: true,
    workspaceCommands: "node、npm 和 npx",
  },
  pnpm_release: {
    kind: "managed",
    label: "从 pnpm 官方发行包安装",
    downloadProgress: true,
    workspaceCommands: "pnpm",
  },
  portable_git: {
    kind: "managed",
    label: "从官方发行包安装",
    downloadProgress: true,
    workspaceCommands: "git",
  },
  python_uv: {
    kind: "managed",
    label: "使用工作区 uv",
    downloadProgress: true,
  },
};

interface ToolPolicyDescriptor {
  companion?: InstallTool;
  scopedCompanion?: InstallTool;
  prerequisite?: {
    tool: InstallTool;
    hint: string;
  };
  supportsMaintenance?: boolean;
  showHelpOnFailure?: boolean;
  explicitAriaLabel?: boolean;
  scopedReplaceDescription?: string;
  scopedActionLabels?: Partial<Record<ToolInstallAction, string>>;
  targetName?: (name: string, channel: InstallChannel) => string;
  isAvailable?: (results: ToolDetection[]) => boolean;
  canInstallWhenAvailable?: boolean;
  showHelpWithoutAction?: (results: ToolDetection[]) => boolean;
}

const toolDescriptors: Partial<Record<InstallTool, ToolPolicyDescriptor>> = {
  git: {
    targetName: (name, channel) => (channel === "portable_git" ? "PortableGit" : name),
  },
  uv: {
    scopedCompanion: "python",
    scopedReplaceDescription:
      "已有入口的来源待确认。继续会用核验后的官方版本替换目标目录中已有的 uv 和 uvx。",
  },
  ripgrep: {
    scopedReplaceDescription:
      "已有入口的来源待确认。继续会用核验后的官方版本替换目标目录中已有的 rg。",
  },
  python: {
    scopedActionLabels: {
      install: "创建",
      update: "切换",
      uninstall: "移除",
    },
  },
  node: {
    companion: "npm",
    targetName: () => "Node.js 和 npm",
    explicitAriaLabel: true,
  },
  npm: {
    companion: "node",
    prerequisite: {
      tool: "node",
      hint: "随 Node.js 一并安装",
    },
    targetName: (name, channel) => (channel === "apt" ? name : "Node.js 和 npm"),
    explicitAriaLabel: true,
  },
  powershell: {
    targetName: () => "PowerShell 7",
    explicitAriaLabel: true,
    canInstallWhenAvailable: true,
    isAvailable: (results) =>
      results.some(
        (result) =>
          result.status === "available" &&
          result.source !== "system" &&
          Number(result.version.split(".")[0]) >= 7,
      ),
  },
  winget: {
    supportsMaintenance: true,
    showHelpOnFailure: true,
    explicitAriaLabel: true,
  },
  chocolatey: {
    showHelpOnFailure: true,
    explicitAriaLabel: true,
    showHelpWithoutAction: (results) => results.some(({ status }) => status === "failed"),
  },
};

export function getChannelDescriptor(channel: InstallChannel): ChannelDescriptor {
  return channelDescriptors[channel];
}

export function actionUsesDownloadProgress(action: ToolInstallAction | undefined): boolean {
  return (
    action === "install" ||
    action === "update" ||
    action === "replace" ||
    action === "switch_node"
  );
}

export function getScopedActionLabelOverride(
  tool: InstallTool,
  action: ToolInstallAction,
): string | undefined {
  return toolDescriptors[tool]?.scopedActionLabels?.[action];
}

export function getCompanionTool(tool: InstallTool, scoped = false): InstallTool | undefined {
  const descriptor = toolDescriptors[tool];
  if (!descriptor) return undefined;
  return scoped ? (descriptor.scopedCompanion ?? descriptor.companion) : descriptor.companion;
}

export function getPrerequisite(tool: InstallTool) {
  return toolDescriptors[tool]?.prerequisite;
}

export function getChannelInstallLabel(
  tool: InstallTool,
  channel: InstallChannel,
  name: string,
): string {
  const descriptor = toolDescriptors[tool];
  const channelInfo = channelDescriptors[channel];
  const target = descriptor?.targetName ? descriptor.targetName(name, channel) : name;
  return target !== name ? `${channelInfo.label} ${target}` : channelInfo.label;
}

function isToolAvailableForInstall(tool: InstallTool, results: ToolDetection[]): boolean {
  const customCheck = toolDescriptors[tool]?.isAvailable;
  if (customCheck) return customCheck(results);
  return results.some((result) => result.status === "available");
}

interface ToolInstallPolicy {
  target: string;
  installLabel: string;
  replaceDescription?: string;
  startingInstallMessage: string;
  startingUpdateMessage: string;
  startingUninstallMessage: string;
  busyLabel: string;
  resultPrefix: string;
  updateLabel?: string;
  uninstallLabel?: string;
  canInstall: boolean;
  canUpdate: boolean;
  canUninstall: boolean;
  canStart: boolean;
  showHelpWithoutAction: boolean;
  showHelpOnFailure: boolean;
  explicitAriaLabel: boolean;
  help?: InstallHelpLink;
  prerequisiteHint?: string;
}

export function deriveInstallPolicy(params: {
  tool: InstallTool;
  channel: InstallChannel;
  name: string;
  results: ToolDetection[];
  prerequisiteMissing: boolean;
  scoped?: boolean;
}): ToolInstallPolicy {
  const { tool, channel, name, results, prerequisiteMissing, scoped = false } = params;
  const descriptor = toolDescriptors[tool];
  const channelInfo = channelDescriptors[channel];
  const available = isToolAvailableForInstall(tool, results);

  if (scoped) {
    const target = descriptor?.targetName?.(name, channel) ?? name;
    const projectUnavailable = results.some(({ status }) => status === "project_unavailable");
    const hasUnverifiedInstallation = results.some(({ status }) => status === "unverified");
    const canInstall =
      !projectUnavailable &&
      !available &&
      (hasUnverifiedInstallation || results.some(({ status }) => status === "not_found"));
    const canUpdate = !projectUnavailable && available;
    const canUninstall =
      !projectUnavailable && (available || results.some(({ status }) => status === "execution_blocked"));
    return {
      target,
      installLabel: hasUnverifiedInstallation
        ? "用官方版本替换"
        : target === name ? "安装到当前目录" : `安装 ${target}`,
      replaceDescription: hasUnverifiedInstallation
        ? (descriptor?.scopedReplaceDescription ??
          `已有入口的来源待确认。继续会用核验后的官方版本替换目标目录中已有的 ${name}。`)
        : undefined,
      startingInstallMessage: hasUnverifiedInstallation
        ? `正在准备替换 ${target}…`
        : `正在启动 ${target} 目录安装…`,
      startingUpdateMessage: `正在检查 ${target} 更新…`,
      startingUninstallMessage: `正在移除 ${target}…`,
      busyLabel: "处理中",
      resultPrefix: "上次操作结果",
      updateLabel: target === name ? "更新" : `更新 ${target}`,
      uninstallLabel: target === name ? "卸载" : `卸载 ${target}`,
      canInstall,
      canUpdate,
      canUninstall,
      canStart: canInstall || canUpdate || canUninstall,
      showHelpWithoutAction: false,
      showHelpOnFailure: false,
      explicitAriaLabel: target !== name,
    };
  }

  const supportsMaintenance = descriptor?.supportsMaintenance ?? false;
  const showHelpWithoutAction = descriptor?.showHelpWithoutAction?.(results) ?? false;
  const canInstall =
    !prerequisiteMissing &&
    !available &&
    !showHelpWithoutAction &&
    results.some(
      ({ status }) =>
        status === "not_found" ||
        status === "failed" ||
        (Boolean(descriptor?.canInstallWhenAvailable) && status === "available"),
    );
  const canUpdate = supportsMaintenance && available;
  const canStart = canInstall || canUpdate;
  const target = descriptor?.targetName ? descriptor.targetName(name, channel) : name;
  const repair =
    supportsMaintenance && (available || results.some(({ status }) => status === "failed"));
  const installLabel = repair ? `修复 ${name}` : getChannelInstallLabel(tool, channel, name);

  return {
    target,
    installLabel,
    startingInstallMessage: repair ? `正在启动 ${name} 修复…` : `正在启动 ${target} 安装…`,
    startingUpdateMessage: `正在启动 ${name} 更新…`,
    startingUninstallMessage: `正在移除 ${name}…`,
    busyLabel: supportsMaintenance ? "正在维护" : "正在安装",
    resultPrefix: supportsMaintenance ? "上次操作结果" : "上次安装结果",
    updateLabel: supportsMaintenance ? `更新 ${name}` : undefined,
    canInstall,
    canUpdate,
    canUninstall: false,
    canStart,
    showHelpWithoutAction,
    showHelpOnFailure: descriptor?.showHelpOnFailure ?? false,
    explicitAriaLabel: descriptor?.explicitAriaLabel ?? false,
    help: channelInfo.help,
    prerequisiteHint:
      prerequisiteMissing && !available ? descriptor?.prerequisite?.hint : undefined,
  };
}
