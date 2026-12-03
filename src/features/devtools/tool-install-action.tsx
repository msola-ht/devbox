import { ChevronDownIcon, ExternalLinkIcon, XIcon } from "lucide-react";
import { useState } from "react";

import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { CardFooter } from "@/components/ui/card";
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
import { useToolInstall } from "./use-tool-install";

interface ToolInstallActionProps {
  tool: InstallTool;
  channels: readonly InstallChannel[];
  name: string;
  results: ToolDetection[];
  ready: boolean;
  requestFailed: boolean;
  reload: () => Promise<void>;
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
      <CardFooter>
        <Button
          size="sm"
          nativeButton={false}
          render={<a href={descriptor.help.href} target="_blank" rel="noreferrer" />}
        >
          {descriptor.help.label}
        </Button>
      </CardFooter>
    );
  }

  return (
    <ManagedToolInstallAction
      {...props}
      managedChannels={managedChannels}
      guideChannels={guideChannels}
    />
  );
}

function ManagedToolInstallAction({
  tool,
  managedChannels,
  guideChannels,
  name,
  results,
  ready,
  reload,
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
    cancel,
  } = useToolInstall(tool, name, reload);
  const [selectedChannel, setSelectedChannel] = useState<InstallChannel | null>(null);
  const [dismissedTaskId, setDismissedTaskId] = useState<number | null>(null);
  const [focusedAction, setFocusedAction] = useState<"install" | "update" | null>(null);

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

  const policy = deriveInstallPolicy({ tool, channel, name, results, prerequisiteMissing });
  const missingInstaller =
    task?.status === "missing_homebrew" || task?.status === "missing_installer";
  const failed =
    !busy &&
    (task?.status === "failed" || task?.status === "not_detected" || missingInstaller);
  const succeeded = !busy && task?.status === "succeeded";
  const hideCompletedHistory =
    succeeded && task !== null && task !== undefined && dismissedTaskId === task.id;
  const visibleTask = hideCompletedHistory ? null : task;

  const taskMessage =
    visibleTask && (active ? visibleTask.message : `${policy.resultPrefix}：${visibleTask.message}`);
  const message =
    operation === "canceling"
      ? "正在请求取消…"
      : operation === "update"
        ? policy.startingUpdateMessage
        : operation === "install"
          ? policy.startingInstallMessage
          : failed
            ? undefined
            : taskMessage;
  const downloadPercent =
    active && visibleTask?.status === "running" ? visibleTask.downloadPercent : null;
  const canCancel = active && visibleTask?.cancelable && operation === null;
  const actionLabel =
    operation === "canceling" || visibleTask?.status === "canceling"
      ? "正在取消"
      : canCancel
        ? visibleTask.action === "update"
          ? "取消更新"
          : "取消安装"
        : busy
          ? policy.busyLabel
          : policy.canStart
            ? policy.installLabel
            : "安装操作已结束";
  const startDisabled = busy || !ready || rechecking || task === undefined || readFailed;
  const actionDisabled = !canCancel && (!policy.canStart || startDisabled);

  if (
    !policy.canStart &&
    !visibleTask &&
    !busy &&
    !readFailed &&
    !policy.showHelpWithoutAction &&
    !policy.prerequisiteHint &&
    !focusedAction
  ) {
    return null;
  }

  const showUpdateButton =
    policy.updateLabel &&
    (policy.canUpdate ||
      focusedAction === "update" ||
      operation === "update" ||
      (active && visibleTask?.action === "update"));
  const showChannelPicker = !busy && policy.canInstall && extraChannels.length > 0;
  const channelPickerLabel = `选择 ${name} 其他安装渠道`;

  return (
    <CardFooter className="min-w-0 flex-col items-stretch gap-2">
      {downloadPercent != null && (
        <Progress value={downloadPercent}>
          <ProgressLabel>
            {downloadPercent < 100 ? `正在下载 ${policy.target}` : `正在校验与安装 ${policy.target}`}
          </ProgressLabel>
          <ProgressValue />
        </Progress>
      )}
      <div
        role="status"
        className={
          message
            ? "flex items-center justify-between gap-2 text-xs text-muted-foreground wrap-anywhere"
            : "sr-only"
        }
      >
        <span className="flex min-w-0 items-center gap-2">
          {message && busy && <Spinner className="shrink-0 motion-reduce:animate-none" aria-hidden />}
          {message}
        </span>
        {succeeded && visibleTask && (
          <Tooltip>
            <TooltipTrigger
              render={
                <Button
                  type="button"
                  variant="ghost"
                  size="icon-xs"
                  className="shrink-0"
                  aria-label={`收起${policy.resultPrefix}`}
                  onClick={() => setDismissedTaskId(visibleTask.id)}
                />
              }
            >
              <XIcon aria-hidden />
            </TooltipTrigger>
            <TooltipContent>收起上次结果</TooltipContent>
          </Tooltip>
        )}
      </div>
      {policy.prerequisiteHint && !busy && !visibleTask && !readFailed && (
        <p className="text-xs text-muted-foreground">{policy.prerequisiteHint}</p>
      )}
      {failed && (
        <Alert variant="destructive">
          <AlertDescription className="wrap-anywhere">{taskMessage}</AlertDescription>
        </Alert>
      )}
      {readFailed && (
        <Alert variant="destructive">
          <AlertDescription className="wrap-anywhere">
            {active ? "无法读取安装任务状态，正在重试。" : "无法读取安装任务状态，请重试。"}
          </AlertDescription>
        </Alert>
      )}
      <div className="flex flex-wrap items-center gap-2 empty:hidden">
        {readFailed && (
          <Button type="button" size="sm" variant="outline" disabled={operation !== null} onClick={reread}>
            立即重试
          </Button>
        )}
        {showUpdateButton && (
          <Button
            type="button"
            size="sm"
            disabled={startDisabled || !policy.canUpdate}
            focusableWhenDisabled
            className="aria-disabled:opacity-50"
            onFocus={() => setFocusedAction("update")}
            onBlur={() => setFocusedAction(null)}
            onClick={() => void startUpdate()}
          >
            {policy.updateLabel}
          </Button>
        )}
        {(busy || policy.canStart || focusedAction === "install") && (
          <div className="flex max-w-full items-center gap-1">
            <Button
              type="button"
              size="sm"
              variant={busy || policy.canUpdate ? "outline" : "default"}
              className="h-auto min-h-7 max-w-full whitespace-normal aria-disabled:opacity-50"
              aria-label={
                actionLabel === policy.installLabel && policy.explicitAriaLabel
                  ? policy.installLabel
                  : `${actionLabel} ${policy.target}`
              }
              disabled={actionDisabled}
              focusableWhenDisabled
              onFocus={() => setFocusedAction("install")}
              onBlur={() => setFocusedAction(null)}
              onClick={() =>
                void (canCancel && visibleTask ? cancel(visibleTask.id) : startInstall(channel))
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
                            className="aria-disabled:opacity-50"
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
                          render={<a href={info.help.href} target="_blank" rel="noreferrer" />}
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
        {!busy &&
          ((policy.canStart && (missingInstaller || (policy.showHelpOnFailure && failed))) ||
            policy.showHelpWithoutAction) &&
          policy.help && (
            <Button
              size="sm"
              variant="outline"
              nativeButton={false}
              render={<a href={policy.help.href} target="_blank" rel="noreferrer" />}
            >
              {policy.help.label}
            </Button>
          )}
      </div>
      {visibleTask?.output && (
        <ToolInstallOutput
          output={visibleTask.output}
          active={active}
          autoExpandOnFailure={failed}
          taskId={visibleTask.id}
        />
      )}
    </CardFooter>
  );
}
