import {
  DevToolsService,
  type InstallChannel,
  type InstallTool,
  type ToolDetection,
  type ToolInstallTask,
} from "@/mygo";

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
  },
  npm: {
    kind: "managed",
    label: "通过 npm 安装到用户目录",
  },
};

export type ProjectScopeBehavior = "isolated" | "global_only";

interface ToolPolicyDescriptor {
  projectScope?: ProjectScopeBehavior;
  companion?: InstallTool;
  prerequisite?: {
    tool: InstallTool;
    hint: string;
  };
  supportsMaintenance?: boolean;
  showHelpOnFailure?: boolean;
  explicitAriaLabel?: boolean;
  targetName?: (name: string, channel: InstallChannel) => string;
  isAvailable?: (results: ToolDetection[]) => boolean;
  canInstallWhenAvailable?: boolean;
  showHelpWithoutAction?: (results: ToolDetection[]) => boolean;
  startUpdate?: () => Promise<ToolInstallTask>;
}

const toolDescriptors: Partial<Record<InstallTool, ToolPolicyDescriptor>> = {
  gh: {
    projectScope: "isolated",
  },
  jq: {
    projectScope: "isolated",
  },
  ripgrep: {
    projectScope: "isolated",
  },
  python: {
    projectScope: "isolated",
  },
  uv: {
    projectScope: "isolated",
  },
  node: {
    projectScope: "isolated",
    companion: "npm",
    targetName: () => "Node.js 和 npm",
    explicitAriaLabel: true,
  },
  npm: {
    projectScope: "isolated",
    companion: "node",
    prerequisite: {
      tool: "node",
      hint: "随 Node.js 一并安装",
    },
    targetName: (name, channel) => (channel === "apt" ? name : "Node.js 和 npm"),
    explicitAriaLabel: true,
  },
  pnpm: {
    projectScope: "isolated",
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
    startUpdate: () => DevToolsService.startWinGetUpdate(),
  },
  chocolatey: {
    showHelpOnFailure: true,
    explicitAriaLabel: true,
    showHelpWithoutAction: (results) => results.some(({ status }) => status === "failed"),
  },
};

export function getProjectScopeBehavior(tool: InstallTool): ProjectScopeBehavior {
  return toolDescriptors[tool]?.projectScope ?? "global_only";
}

export function getChannelDescriptor(channel: InstallChannel): ChannelDescriptor {
  return channelDescriptors[channel];
}

export function getCompanionTool(tool: InstallTool): InstallTool | undefined {
  return toolDescriptors[tool]?.companion;
}

export function getPrerequisite(tool: InstallTool) {
  return toolDescriptors[tool]?.prerequisite;
}

export function getToolUpdateStarter(tool: InstallTool) {
  return toolDescriptors[tool]?.startUpdate;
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
  startingInstallMessage: string;
  startingUpdateMessage: string;
  busyLabel: string;
  resultPrefix: string;
  updateLabel?: string;
  canInstall: boolean;
  canUpdate: boolean;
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
}): ToolInstallPolicy {
  const { tool, channel, name, results, prerequisiteMissing } = params;
  const descriptor = toolDescriptors[tool];
  const channelInfo = channelDescriptors[channel];
  const supportsMaintenance = descriptor?.supportsMaintenance ?? false;
  const showHelpWithoutAction = descriptor?.showHelpWithoutAction?.(results) ?? false;
  const available = isToolAvailableForInstall(tool, results);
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
    busyLabel: supportsMaintenance ? "正在维护" : "正在安装",
    resultPrefix: supportsMaintenance ? "上次操作结果" : "上次安装结果",
    updateLabel: supportsMaintenance ? `更新 ${name}` : undefined,
    canInstall,
    canUpdate,
    canStart,
    showHelpWithoutAction,
    showHelpOnFailure: descriptor?.showHelpOnFailure ?? false,
    explicitAriaLabel: descriptor?.explicitAriaLabel ?? false,
    help: channelInfo.help,
    prerequisiteHint:
      prerequisiteMissing && !available ? descriptor?.prerequisite?.hint : undefined,
  };
}
