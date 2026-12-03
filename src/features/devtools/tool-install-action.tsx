import {
  AlertCircleIcon,
  ChevronDownIcon,
  DownloadIcon,
  ExternalLinkIcon,
  Settings2Icon,
} from "lucide-react";
import { useState } from "react";

import { TruncatedPath } from "@/components/truncated-path";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Progress, ProgressLabel, ProgressValue } from "@/components/ui/progress";
import { Spinner } from "@/components/ui/spinner";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import type { InstallChannel, InstallTool, ToolDetection } from "@/mygo";

import {
  deriveInstallPolicy,
  getChannelDescriptor,
  getChannelInstallLabel,
} from "./install-policy";
import { ToolInstallOutput } from "./tool-install-output";
import { toolInstallActionLabels, useToolInstall } from "./use-tool-install";

interface ToolInstallActionProps {
  tool: InstallTool;
  project?: string;
  channels: readonly InstallChannel[];
  name: string;
  results: ToolDetection[];
  ready: boolean;
  requestFailed: boolean;
  reload: () => Promise<void>;
  refresh: () => Promise<boolean>;
  prerequisiteMissing: boolean;
}

export function ToolInstallAction(props: ToolInstallActionProps) {
  const managedChannels = props.channels.filter(
    (channel) => getChannelDescriptor(channel).kind === "managed",
  );
  const guideChannels = props.channels.filter(
    (channel) => getChannelDescriptor(channel).kind === "guide",
  );

  if (managedChannels.length === 0) {
    const guideChannel = guideChannels[0];
    if (!guideChannel) return null;
    const summary =
      props.results.find(({ status }) => status === "available") ?? props.results[0];
    const descriptor = getChannelDescriptor(guideChannel);
    if (
      descriptor.kind !== "guide" ||
      !props.ready ||
      props.requestFailed ||
      (summary?.status !== "not_found" && summary?.status !== "failed")
    ) {
      return null;
    }
    return (
      <Tooltip>
        <TooltipTrigger
          render={
            <Button
              size="icon-sm"
              variant="outline"
              nativeButton={false}
              aria-label={descriptor.help.label}
              render={<a href={descriptor.help.href} target="_blank" rel="noreferrer" />}
            />
          }
        >
          <ExternalLinkIcon aria-hidden />
        </TooltipTrigger>
        <TooltipContent>{descriptor.help.label}</TooltipContent>
      </Tooltip>
    );
  }

  return (
    <ManagedToolInstallDialog
      {...props}
      managedChannels={managedChannels}
      guideChannels={guideChannels}
    />
  );
}

function ManagedToolInstallDialog({
  tool,
  project = "",
  managedChannels,
  guideChannels,
  name,
  results,
  ready,
  requestFailed,
  reload,
  refresh,
  prerequisiteMissing,
}: ToolInstallActionProps & {
  managedChannels: readonly InstallChannel[];
  guideChannels: readonly InstallChannel[];
}) {
  const {
    task,
    active,
    rechecking,
    operation,
    readFailed,
    reread,
    startInstall,
    startUpdate,
    startUninstall,
    cancel,
  } = useToolInstall(tool, name, reload, project, results[0]?.projectRevision ?? 0);
  const [open, setOpen] = useState(false);
  const [selectedChannel, setSelectedChannel] = useState<InstallChannel | null>(null);
  const [confirmingUninstall, setConfirmingUninstall] = useState(false);

  function handleOpenChange(nextOpen: boolean) {
    setOpen(nextOpen);
    if (!nextOpen) setConfirmingUninstall(false);
  }

  const taskChannel =
    task?.channel && managedChannels.includes(task.channel) ? task.channel : undefined;
  const userChannel =
    selectedChannel && managedChannels.includes(selectedChannel) ? selectedChannel : undefined;
  const channel =
    (active ? taskChannel : undefined) ?? userChannel ?? taskChannel ?? managedChannels[0]!;
  const extraChannels = [
    ...managedChannels.filter((item) => item !== channel),
    ...guideChannels,
  ];
  const busy = active || operation !== null;

  const policy = deriveInstallPolicy({
    tool,
    channel,
    name,
    results,
    prerequisiteMissing,
    scoped: Boolean(project),
  });
  const missingInstaller =
    task?.status === "missing_homebrew" || task?.status === "missing_installer";
  const failed =
    !busy &&
    (task?.status === "failed" || task?.status === "not_detected" || missingInstaller);

  const availableSummary = results.find(({ status }) => status === "available");
  const scopedDetectionIssue = project
    ? results.find(({ status }) => status === "failed" || status === "project_unavailable")
    : undefined;
  const canRetryDetection = Boolean(project && (requestFailed || scopedDetectionIssue));
  const replacesExisting = Boolean(project) && results.some(({ status }) => status === "unverified");
  const isNewInstall = policy.canInstall && !replacesExisting;
  const showInstallTrigger = isNewInstall && !policy.canUpdate && !policy.canUninstall;

  // Keep the trigger visible while the dialog is open or whenever an action/status exists.
  const hasTrigger =
    open ||
    policy.canStart ||
    busy ||
    failed ||
    readFailed ||
    Boolean(project && task) ||
    policy.showHelpWithoutAction ||
    Boolean(policy.prerequisiteHint);

  if (!hasTrigger) return null;

  const taskMessage =
    task && (active ? task.message : `${policy.resultPrefix}：${task.message}`);
  const message =
    operation === "canceling"
      ? "正在请求取消…"
      : operation === "uninstall"
        ? policy.startingUninstallMessage
        : operation === "update"
          ? policy.startingUpdateMessage
          : operation === "install"
            ? policy.startingInstallMessage
            : failed
              ? undefined
              : taskMessage;
  const downloadPercent =
    active && task?.status === "running" ? task.downloadPercent : null;
  const canCancel = active && task?.cancelable && operation === null;
  const canTriggerPrimary = project ? policy.canInstall : policy.canStart;
  const actionLabel =
    operation === "canceling" || task?.status === "canceling"
      ? "正在取消"
      : canCancel
        ? `取消${toolInstallActionLabels[task.action]}`
        : busy
          ? policy.busyLabel
          : canTriggerPrimary
            ? policy.installLabel
            : "操作已结束";
  const startDisabled =
    busy || !ready || rechecking || task === undefined || readFailed ||
    Boolean(project && (requestFailed || !results[0]?.projectRevision));
  const actionDisabled = !canCancel && (!canTriggerPrimary || startDisabled);

  const showUpdateButton =
    Boolean(policy.updateLabel) &&
    (policy.canUpdate || operation === "update" || (active && task?.action === "update"));
  const showUninstallButton =
    Boolean(policy.uninstallLabel) &&
    (policy.canUninstall ||
      operation === "uninstall" ||
      (active && task?.action === "uninstall"));
  const showInstallOrCancelButton = busy || canTriggerPrimary;
  const showChannelPicker = !busy && isNewInstall && extraChannels.length > 0;
  const channelPickerLabel = `选择 ${name} 其他安装渠道`;

  const triggerTooltip = busy
    ? `查看 ${name} 操作进度`
    : failed || readFailed
      ? `查看 ${name} 失败详情`
      : showInstallTrigger
        ? `安装 ${name}`
        : `管理 ${name}`;

  const dialogTitle =
    isNewInstall && !availableSummary ? `安装 ${name}` : `管理 ${name}`;

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <Tooltip>
        <DialogTrigger
          render={
            <TooltipTrigger
              render={
                <Button
                  type="button"
                  size="icon-sm"
                  variant="outline"
                  aria-label={triggerTooltip}
                />
              }
            />
          }
        >
          {busy ? (
            <Spinner aria-hidden />
          ) : failed || readFailed ? (
            <AlertCircleIcon className="text-destructive" aria-hidden />
          ) : showInstallTrigger ? (
            <DownloadIcon aria-hidden />
          ) : (
            <Settings2Icon aria-hidden />
          )}
        </DialogTrigger>
        <TooltipContent>{triggerTooltip}</TooltipContent>
      </Tooltip>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader className="pr-8">
          <DialogTitle>{dialogTitle}</DialogTitle>
          <DialogDescription>
            {project
              ? replacesExisting
                ? "已有入口的来源待确认。继续会用核验后的官方版本替换目标目录中已有的 uv 和 uvx。"
                : availableSummary
                  ? `当前目录已安装 ${availableSummary.version}`
                  : "在当前指定目录中安装与管理"
              : availableSummary
                ? `本机当前版本：${availableSummary.version}`
                : "本机全局环境"}
          </DialogDescription>
        </DialogHeader>

        <div className="flex min-w-0 flex-col gap-3">
          {project && (
            <div className="flex min-w-0 items-center gap-2 text-xs text-muted-foreground">
              <span className="shrink-0">目标目录</span>
              <TruncatedPath path={project} copyable />
            </div>
          )}
          {downloadPercent != null && (
            <Progress value={downloadPercent}>
              <ProgressLabel>
                {downloadPercent < 100
                  ? `正在下载 ${policy.target}`
                  : `正在校验与安装 ${policy.target}`}
              </ProgressLabel>
              <ProgressValue />
            </Progress>
          )}
          {message && (
            <div
              role="status"
              className="flex items-center gap-2 text-xs text-muted-foreground wrap-anywhere"
            >
              {busy && <Spinner className="shrink-0 motion-reduce:animate-none" aria-hidden />}
              <span>{message}</span>
            </div>
          )}
          {policy.prerequisiteHint && !busy && !task && !readFailed && (
            <p className="text-xs text-muted-foreground">{policy.prerequisiteHint}</p>
          )}
          {failed && (
            <Alert variant="destructive">
              <AlertDescription className="select-text wrap-anywhere">{taskMessage}</AlertDescription>
            </Alert>
          )}
          {canRetryDetection && !busy && (
            <Alert variant="destructive">
              <AlertDescription className="flex flex-wrap items-center gap-2 wrap-anywhere">
                {requestFailed ? "无法读取当前检测结果。" : scopedDetectionIssue?.message}
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  disabled={!ready || rechecking}
                  onClick={() => void refresh()}
                >
                  重新检测
                </Button>
              </AlertDescription>
            </Alert>
          )}
          {readFailed && (
            <Alert variant="destructive">
              <AlertDescription className="flex flex-wrap items-center gap-2 wrap-anywhere">
                {active
                  ? "无法读取安装任务状态，正在重试。"
                  : "无法读取安装任务状态，请重试。"}
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  disabled={operation !== null}
                  onClick={reread}
                >
                  立即重试
                </Button>
              </AlertDescription>
            </Alert>
          )}
          {task?.output && (
            <ToolInstallOutput
              output={task.output}
              active={active}
              autoExpandOnFailure={failed}
              taskId={task.id}
            />
          )}
          {policy.help &&
            (missingInstaller ||
              (failed && policy.showHelpOnFailure) ||
              (!policy.canStart && policy.showHelpWithoutAction)) && (
              <div>
                <Button
                  size="sm"
                  variant="link"
                  className="h-auto p-0"
                  nativeButton={false}
                  render={<a href={policy.help.href} target="_blank" rel="noreferrer" />}
                >
                  {policy.help.label}
                </Button>
              </div>
            )}
        </div>

        {(showUninstallButton || showUpdateButton || showInstallOrCancelButton) && (
          <DialogFooter>
            {showUninstallButton && (
              <Button
                type="button"
                size="sm"
                variant="destructive"
                disabled={startDisabled || !policy.canUninstall}
                focusableWhenDisabled
                onClick={() => {
                  if (!confirmingUninstall) {
                    setConfirmingUninstall(true);
                    return;
                  }
                  setConfirmingUninstall(false);
                  void startUninstall(channel);
                }}
              >
                {confirmingUninstall ? "确认卸载" : policy.uninstallLabel}
              </Button>
            )}
            {showUpdateButton && (
              <Button
                type="button"
                size="sm"
                variant="default"
                disabled={startDisabled || !policy.canUpdate}
                focusableWhenDisabled
                onClick={() => {
                  setConfirmingUninstall(false);
                  void startUpdate(channel);
                }}
              >
                {policy.updateLabel}
              </Button>
            )}
            {showInstallOrCancelButton && (
              <div className="flex items-center gap-1">
                <Button
                  type="button"
                  size="sm"
                  variant={busy || policy.canUpdate ? "outline" : "default"}
                  className="flex-1 sm:flex-initial"
                  aria-label={
                    actionLabel === policy.installLabel && policy.explicitAriaLabel
                      ? policy.installLabel
                      : `${actionLabel} ${policy.target}`
                  }
                  disabled={actionDisabled}
                  focusableWhenDisabled
                  onClick={() =>
                    void (canCancel && task ? cancel(task.id) : startInstall(channel, replacesExisting))
                  }
                >
                  {actionLabel}
                </Button>
                {showChannelPicker && (
                  <DropdownMenu>
                    <Tooltip>
                      <DropdownMenuTrigger
                        render={
                          <TooltipTrigger
                            render={
                              <Button
                                type="button"
                                size="icon-sm"
                                variant="outline"
                                disabled={startDisabled}
                                focusableWhenDisabled
                                aria-label={channelPickerLabel}
                              />
                            }
                          />
                        }
                      >
                        <ChevronDownIcon aria-hidden />
                      </DropdownMenuTrigger>
                      <TooltipContent>{channelPickerLabel}</TooltipContent>
                    </Tooltip>
                    <DropdownMenuContent align="end" className="w-auto min-w-44">
                      {extraChannels.map((item) => {
                        const info = getChannelDescriptor(item);
                        if (info.kind === "guide") {
                          return (
                            <DropdownMenuItem
                              key={item}
                              render={
                                <a href={info.help.href} target="_blank" rel="noreferrer" />
                              }
                            >
                              <ExternalLinkIcon aria-hidden />
                              {info.help.label}
                            </DropdownMenuItem>
                          );
                        }
                        return (
                          <DropdownMenuItem
                            key={item}
                            onClick={() => {
                              setSelectedChannel(item);
                              void startInstall(item);
                            }}
                          >
                            {getChannelInstallLabel(tool, item, name)}
                          </DropdownMenuItem>
                        );
                      })}
                    </DropdownMenuContent>
                  </DropdownMenu>
                )}
              </div>
            )}
          </DialogFooter>
        )}
      </DialogContent>
    </Dialog>
  );
}
