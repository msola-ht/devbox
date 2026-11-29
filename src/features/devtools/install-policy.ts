import type { InstallChannel, InstallTool, ToolDetection } from "@/mygo";

export interface InstallHelpLink {
  label: string;
  href: string;
}

export const installLabels: Record<InstallChannel, string> = {
  homebrew: "通过 Homebrew 安装",
  homebrew_setup: "查看 Homebrew 安装说明",
  winget: "通过 WinGet 安装",
  app_installer: "安装 WinGet",
  chocolatey: "安装 Chocolatey",
  apt: "通过 APT 安装",
  astral: "安装到用户工具目录",
  npm: "通过 npm 安装到用户目录",
};

export const installHelpLinks: Partial<Record<InstallChannel, InstallHelpLink>> = {
  homebrew: { label: "Homebrew 安装说明", href: "https://docs.brew.sh/Installation" },
  homebrew_setup: { label: "查看 Homebrew 安装说明", href: "https://docs.brew.sh/Installation" },
  winget: {
    label: "WinGet 安装说明",
    href: "https://learn.microsoft.com/windows/package-manager/winget/#install-winget",
  },
  app_installer: {
    label: "WinGet 官方说明",
    href: "https://learn.microsoft.com/windows/package-manager/winget/#install-winget",
  },
  chocolatey: { label: "Chocolatey 官方安装说明", href: "https://chocolatey.org/install" },
  apt: {
    label: "APT 安装说明",
    href: "https://documentation.ubuntu.com/server/how-to/software/package-management/",
  },
};

export const companionTools: Partial<Record<InstallTool, InstallTool>> = {
  node: "npm",
  npm: "node",
};

export const requiredToolForInstall: Partial<Record<InstallTool, InstallTool>> = {
  npm: "node",
};

export function isGuideOnlyChannel(channel: InstallChannel): boolean {
  return channel === "homebrew_setup";
}

export function isToolAvailableForInstall(tool: InstallTool, results: ToolDetection[]): boolean {
  return results.some((result) => {
    if (result.status !== "available") return false;
    if (tool !== "powershell") return true;
    return result.source !== "system" && Number(result.version.split(".")[0]) >= 7;
  });
}

export interface ToolInstallPolicy {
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
}

export function deriveInstallPolicy(params: {
  tool: InstallTool;
  channel: InstallChannel;
  name: string;
  results: ToolDetection[];
  hideInstallButton: boolean;
}): ToolInstallPolicy {
  const { tool, channel, name, results, hideInstallButton } = params;
  const powerShell7 = tool === "powershell";
  const supportsMaintenance = tool === "winget";
  const managedInstaller = supportsMaintenance || tool === "chocolatey";
  const showHelpWithoutAction =
    tool === "chocolatey" && results.some(({ status }) => status === "failed");
  const available = isToolAvailableForInstall(tool, results);
  const canInstall =
    !hideInstallButton &&
    !available &&
    !showHelpWithoutAction &&
    results.some(
      ({ status }) =>
        status === "not_found" || status === "failed" || (powerShell7 && status === "available"),
    );
  const canUpdate = supportsMaintenance && available;
  const canStart = canInstall || canUpdate;
  const bundle = tool === "node" || (tool === "npm" && channel !== "apt");
  const target = powerShell7 ? "PowerShell 7" : bundle ? "Node.js 和 npm" : name;
  const repair =
    supportsMaintenance && (available || results.some(({ status }) => status === "failed"));
  const installLabel = repair
    ? `修复 ${name}`
    : powerShell7 || bundle
      ? `${installLabels[channel]} ${target}`
      : installLabels[channel];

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
    showHelpOnFailure: managedInstaller,
    explicitAriaLabel: powerShell7 || bundle || managedInstaller,
    help: installHelpLinks[channel],
  };
}
