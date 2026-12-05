import {
  AlertCircleIcon,
  ChevronDownIcon,
  DownloadIcon,
  ExternalLinkIcon,
  InfoIcon,
  Settings2Icon,
} from "lucide-react";
import { useEffect, useRef, useState } from "react";

import { TruncatedPath } from "@/components/truncated-path";
import { Alert, AlertAction, AlertDescription } from "@/components/ui/alert";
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
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Progress, ProgressLabel, ProgressValue } from "@/components/ui/progress";
import { Spinner } from "@/components/ui/spinner";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import { cn } from "@/lib/utils";
import type { InstallChannel, InstallTool, ToolDetection } from "@/mygo";

import {
  actionUsesDownloadProgress,
  deriveInstallPolicy,
  getChannelDescriptor,
  getChannelInstallLabel,
} from "./install-policy";
import { ToolInstallOutput } from "./tool-install-output";
import { toolInstallActionLabels, useToolInstall } from "./use-tool-install";
import { useWorkspaceNode, WorkspaceNodeSection } from "./workspace-node-section";

interface ToolInstallActionProps {
  tool: InstallTool;
  project?: string;
  inProjectScope?: boolean;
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
    const guideLabel =
      props.inProjectScope && !props.project
        ? `${descriptor.help.label}（本机全局）`
        : descriptor.help.label;
    return (
      <Tooltip>
        <TooltipTrigger
          render={
            <Button
              size="icon-sm"
              variant="outline"
              nativeButton={false}
              aria-label={guideLabel}
              render={<a href={descriptor.help.href} target="_blank" rel="noreferrer" />}
            />
          }
        >
          <ExternalLinkIcon aria-hidden />
        </TooltipTrigger>
        <TooltipContent>{guideLabel}</TooltipContent>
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
  inProjectScope = false,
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
  const scopeKey = `${tool}\0${project}`;
  const unverifiedSummary = project
    ? results.find(({ status }) => status === "unverified")
    : undefined;
  const currentProjectRevision =
    unverifiedSummary?.projectRevision ?? results[0]?.projectRevision ?? 0;
  const replacesExisting = Boolean(unverifiedSummary);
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
    runSubmission,
    cancel,
  } = useToolInstall(tool, name, reload, project, currentProjectRevision);
  const [open, setOpen] = useState(false);
  const [selectedChannel, setSelectedChannel] = useState<InstallChannel | null>(null);
  const [uninstallConfirmRevision, setUninstallConfirmRevision] = useState<number | null>(null);
  const confirmingUninstall =
    uninstallConfirmRevision !== null &&
    uninstallConfirmRevision === currentProjectRevision;
  const bodyRef = useRef<HTMLDivElement>(null);
  const [pinnedReplace, setPinnedReplace] = useState<{
    scopeKey: string;
    revision: number;
  } | null>(null);
  const pinnedReplaceRevision =
    pinnedReplace?.scopeKey === scopeKey ? pinnedReplace.revision : null;

  function handleOpenChange(nextOpen: boolean) {
    setOpen(nextOpen);
    if (!nextOpen) {
      setUninstallConfirmRevision(null);
      setPinnedReplace(null);
      workspaceNode.reset();
    } else if (replacesExisting && currentProjectRevision > 0) {
      setPinnedReplace({ scopeKey, revision: currentProjectRevision });
    }
  }

  useEffect(() => {
    if (!open) {
      setPinnedReplace(null);
      return;
    }
    if (
      replacesExisting &&
      pinnedReplaceRevision === null &&
      currentProjectRevision > 0
    ) {
      setPinnedReplace({ scopeKey, revision: currentProjectRevision });
    }
  }, [open, replacesExisting, pinnedReplaceRevision, currentProjectRevision, scopeKey]);

  const taskChannel =
    task?.channel && managedChannels.includes(task.channel) ? task.channel : undefined;
  const userChannel =
    selectedChannel && managedChannels.includes(selectedChannel) ? selectedChannel : undefined;
  const channel =
    (active ? taskChannel : undefined) ?? userChannel ?? taskChannel ?? managedChannels[0]!;
  const extraManagedChannels = managedChannels.filter((item) => item !== channel);
  const extraChannelsCount = extraManagedChannels.length + guideChannels.length;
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
  const replaceRevisionChanged =
    open &&
    replacesExisting &&
    pinnedReplaceRevision !== null &&
    currentProjectRevision > 0 &&
    currentProjectRevision !== pinnedReplaceRevision;
  const replaceConfirmationPending =
    replacesExisting && (pinnedReplaceRevision === null || replaceRevisionChanged);
  const isNewInstall = policy.canInstall && !replacesExisting;
  const showInstallTrigger = isNewInstall && !policy.canUpdate && !policy.canUninstall;
  const workspaceNode = useWorkspaceNode({
    tool,
    channel,
    project,
    results,
    availableSummary,
    isNewInstall,
    canUpdatePolicy: policy.canUpdate,
    currentProjectRevision,
    runSubmission,
  });
  const resetWorkspaceNode = workspaceNode.reset;

  useEffect(() => {
    setUninstallConfirmRevision(null);
    resetWorkspaceNode();
    setPinnedReplace((current) => (current?.scopeKey === scopeKey ? current : null));
  }, [resetWorkspaceNode, scopeKey]);

  useEffect(() => {
    setUninstallConfirmRevision((pinned) =>
      pinned !== null && pinned === currentProjectRevision ? pinned : null,
    );
  }, [currentProjectRevision]);

  function handleWorkspaceNodeAction(
    action: "install" | "switch_node" | "restore_node",
    major: number,
  ) {
    setUninstallConfirmRevision(null);
    workspaceNode.startAction(action, major);
    if (action !== "install") {
      bodyRef.current?.focus();
    }
  }

  // Keep the trigger visible while the dialog is open or whenever an action/status/log exists.
  const hasTrigger =
    open ||
    policy.canStart ||
    busy ||
    failed ||
    readFailed ||
    Boolean(task?.output) ||
    Boolean(project && task) ||
    policy.showHelpWithoutAction ||
    Boolean(policy.prerequisiteHint);

  if (!hasTrigger) return null;

  const taskMessage =
    task && (active ? task.message : `${policy.resultPrefix}：${task.message}`);
  const startingMessages: Partial<Record<NonNullable<typeof operation>, string>> = {
    canceling: "正在请求取消…",
    uninstall: policy.startingUninstallMessage,
    update: policy.startingUpdateMessage,
    install: policy.startingInstallMessage,
    switch_node: "正在准备切换 Node.js 版本…",
    restore_node: "正在准备切回上一套 Node.js 运行时…",
  };
  const message = (operation ? startingMessages[operation] : undefined) ??
    (failed ? undefined : taskMessage);
  const downloadPercent =
    active && task?.status === "running" ? task.downloadPercent : null;
  const activeAction = operation && operation !== "canceling" ? operation : task?.action;
  const channelDescriptor = getChannelDescriptor(channel);
  const workspaceCommands =
    project && channelDescriptor.kind === "managed" ? channelDescriptor.workspaceCommands : undefined;
  const showsDownloadProgress = channelDescriptor.kind === "managed" && channelDescriptor.downloadProgress;
  const showProgress = Boolean(
    busy && showsDownloadProgress && actionUsesDownloadProgress(activeAction),
  );
  const progressValue =
    operation !== "canceling" && downloadPercent != null && downloadPercent < 100
      ? downloadPercent
      : null;
  const progressLabel =
    progressValue != null
      ? `正在下载 ${policy.target}`
      : message ?? `正在处理 ${policy.target}…`;
  const submitting = operation !== null && operation !== "canceling";
  const showOutput = Boolean(busy || task?.output);
  const canCancel = task?.status === "running" && task.cancelable && operation === null;
  const canTriggerPrimary = project
    ? policy.canInstall && (!workspaceNode.enabled || workspaceNode.selectedMajor !== undefined)
    : policy.canStart;
  const primaryInstallLabel =
    workspaceNode.enabled && workspaceNode.selectedMajor !== undefined
      ? `安装 Node.js ${workspaceNode.selectedMajor} LTS`
      : policy.installLabel;
  const updateButtonLabel =
    workspaceNode.enabled && workspaceNode.installedMajor !== undefined
      ? `更新 Node.js ${workspaceNode.installedMajor} LTS`
      : policy.updateLabel;
  const actionLabel =
    operation === "canceling" || task?.status === "canceling"
      ? "正在取消"
      : canCancel
        ? `取消${toolInstallActionLabels[task.action]}`
        : busy
          ? policy.busyLabel
          : canTriggerPrimary
            ? primaryInstallLabel
            : "操作已结束";
  const startDisabled =
    busy || !ready || rechecking || task === undefined || readFailed ||
    Boolean(project && (requestFailed || !currentProjectRevision));
  const actionDisabled =
    !canCancel && (!canTriggerPrimary || startDisabled || replaceConfirmationPending);

  const showUpdateButton =
    Boolean(updateButtonLabel) &&
    (workspaceNode.canUpdateCurrent || operation === "update" || (active && task?.action === "update"));
  const showUninstallButton =
    Boolean(policy.uninstallLabel) &&
    (policy.canUninstall ||
      operation === "uninstall" ||
      (active && task?.action === "uninstall"));
  const showInstallOrCancelButton = busy || canTriggerPrimary;
  const showFooter = showUninstallButton || showUpdateButton || showInstallOrCancelButton;
  const showChannelPicker = !busy && isNewInstall && extraChannelsCount > 0;
  const channelPickerLabel = `选择 ${name} 其他安装渠道`;
  const prerequisiteOnly =
    Boolean(policy.prerequisiteHint) &&
    !busy &&
    !failed &&
    !readFailed &&
    !showFooter &&
    !task?.output;

  const globalScopeSuffix = !project && inProjectScope ? "（本机全局）" : "";
  const dialogTarget = project ? policy.target : name;
  const triggerTooltip = busy
    ? `查看 ${dialogTarget} 操作进度`
    : failed
      ? `${dialogTarget} 操作失败，点击查看详情`
      : readFailed
        ? `无法读取 ${dialogTarget} 任务状态，点击重试`
        : prerequisiteOnly
          ? `${name}：${policy.prerequisiteHint}`
          : showInstallTrigger
            ? `安装 ${dialogTarget}${globalScopeSuffix}`
            : `管理 ${dialogTarget}${globalScopeSuffix}`;

  const dialogTitle =
    isNewInstall && !availableSummary ? `安装 ${dialogTarget}` : `管理 ${dialogTarget}`;
  const workspaceExecutable = workspaceCommands ? availableSummary?.path : undefined;
  const terminalPathSep = workspaceExecutable
    ? Math.max(workspaceExecutable.lastIndexOf("/"), workspaceExecutable.lastIndexOf("\\"))
    : -1;
  const terminalPath =
    workspaceExecutable && terminalPathSep > 0
      ? workspaceExecutable.slice(0, terminalPathSep)
      : undefined;

  const uninstallBusy =
    operation === "uninstall" || (active && task?.action === "uninstall");
  const updateBusy =
    operation === "update" || (active && task?.action === "update");
  const primaryBusy =
    operation === "canceling" ||
    task?.status === "canceling" ||
    (busy && !canCancel);

  const showGlobalTargetAlert = Boolean(!project && inProjectScope && !prerequisiteOnly);
  const showPrerequisiteAlert = Boolean(policy.prerequisiteHint && !busy && !task && !readFailed);
  const showConfirmUninstallAlert = confirmingUninstall && showUninstallButton && !busy;
  const showHelpLink = Boolean(
    policy.help &&
      (missingInstaller ||
        (failed && policy.showHelpOnFailure) ||
        (!policy.canStart && policy.showHelpWithoutAction)),
  );
  const hasBodyContent = Boolean(
    project ||
      showGlobalTargetAlert ||
      showProgress ||
      message ||
      showPrerequisiteAlert ||
      failed ||
      (replaceRevisionChanged && !busy) ||
      (canRetryDetection && !busy) ||
      readFailed ||
      showConfirmUninstallAlert ||
      showOutput ||
      showHelpLink,
  );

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
          ) : prerequisiteOnly ? (
            <InfoIcon className="text-muted-foreground" aria-hidden />
          ) : showInstallTrigger ? (
            <DownloadIcon aria-hidden />
          ) : (
            <Settings2Icon aria-hidden />
          )}
        </DialogTrigger>
        <TooltipContent>{triggerTooltip}</TooltipContent>
      </Tooltip>
      <DialogContent
        initialFocus={
          !busy && workspaceNode.showPicker && !startDisabled
            ? () => workspaceNode.focusRef.current ?? true
            : undefined
        }
        className={cn(
          "max-h-[calc(100dvh-2rem)] grid-cols-1 sm:max-w-lg",
          hasBodyContent
            ? showFooter
              ? "grid-rows-[auto_minmax(0,1fr)_auto]"
              : "grid-rows-[auto_minmax(0,1fr)]"
            : showFooter
              ? "grid-rows-[auto_auto]"
              : "grid-rows-[auto]",
        )}
      >
        <DialogHeader className="pr-8">
          <DialogTitle>{dialogTitle}</DialogTitle>
          <DialogDescription className="wrap-anywhere">
            {project
              ? replacesExisting
                ? policy.replaceDescription
                : availableSummary
                  ? `当前目录已安装 ${availableSummary.version}`
                  : "在当前工作区中安装与管理"
              : availableSummary
                ? `本机当前版本：${availableSummary.version}`
                : "本机全局环境"}
          </DialogDescription>
        </DialogHeader>

        {hasBodyContent && (
          <div
            ref={bodyRef}
            tabIndex={0}
            className="-mx-1 -my-0.5 flex min-h-0 min-w-0 flex-col gap-3 overflow-y-auto rounded-sm px-1 py-0.5 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
          >
          {project && (
            <div className="flex min-w-0 items-center gap-2 text-xs text-muted-foreground">
              <span className="shrink-0">目标目录</span>
              <TruncatedPath path={project} copyable />
            </div>
          )}
          {!busy && (
            <WorkspaceNodeSection
              node={workspaceNode}
              disabled={startDisabled}
              ready={ready}
              rechecking={rechecking}
              showBackupRetry={!canRetryDetection}
              onSelectMajor={(major) => {
                setUninstallConfirmRevision(null);
                workspaceNode.selectMajor(major);
              }}
              onAction={handleWorkspaceNodeAction}
              onRefresh={() => void refresh()}
            />
          )}
          {showGlobalTargetAlert && (
            <Alert>
              <InfoIcon aria-hidden />
              <AlertDescription>
                该工具暂不支持工作区目录隔离，操作将作用于本机全局环境。
              </AlertDescription>
            </Alert>
          )}
          {!busy && terminalPath && (
            <div className="flex min-w-0 flex-col gap-1 text-xs text-muted-foreground">
              <p className="leading-relaxed">
                将此目录放到当前终端 PATH 的最前面，即可优先使用这里的 {workspaceCommands}。
              </p>
              <TruncatedPath path={terminalPath} copyable copyLabel="复制终端 PATH 目录" />
              {tool === "node" && (
                <p className="leading-relaxed">
                  项目依赖用{" "}
                  <code className="rounded bg-muted px-1 py-0.5 text-foreground">npm install</code>
                  ，临时命令用{" "}
                  <code className="rounded bg-muted px-1 py-0.5 text-foreground">npx</code>。用{" "}
                  <code className="rounded bg-muted px-1 py-0.5 text-foreground">
                    npm install -g
                  </code>{" "}
                  时，请用{" "}
                  <code className="rounded bg-muted px-1 py-0.5 text-foreground">--prefix</code>{" "}
                  指定其他目录，以免改动运行时并阻止更新或卸载。
                </p>
              )}
            </div>
          )}
          {unverifiedSummary && (unverifiedSummary.path || unverifiedSummary.message) && (
            <div className="flex min-w-0 flex-col gap-1 text-xs text-muted-foreground">
              {unverifiedSummary.path && (
                <div className="flex min-w-0 items-center gap-2">
                  <span className="shrink-0">当前入口</span>
                  <TruncatedPath path={unverifiedSummary.path} copyable />
                </div>
              )}
              {unverifiedSummary.message && (
                <p className="wrap-anywhere">{unverifiedSummary.message}</p>
              )}
            </div>
          )}
          {showProgress ? (
            <Progress
              value={progressValue}
              getAriaValueText={(formattedValue, currentValue) =>
                currentValue == null ? progressLabel : formattedValue
              }
              className="gap-2"
            >
              <ProgressLabel className="flex min-w-0 items-center gap-2 text-xs font-normal text-muted-foreground wrap-anywhere">
                <Spinner className="shrink-0 motion-reduce:animate-none" aria-hidden />
                <span>{progressLabel}</span>
              </ProgressLabel>
              {progressValue != null && <ProgressValue className="text-xs" />}
            </Progress>
          ) : (
            message && (
              <div
                role="status"
                className="flex items-center gap-2 text-xs text-muted-foreground wrap-anywhere"
              >
                {busy && <Spinner className="shrink-0 motion-reduce:animate-none" aria-hidden />}
                <span>{message}</span>
              </div>
            )
          )}
          {showPrerequisiteAlert && (
            <Alert>
              <InfoIcon aria-hidden />
              <AlertDescription>{policy.prerequisiteHint}</AlertDescription>
            </Alert>
          )}
          {failed && (
            <Alert variant="destructive">
              <AlertCircleIcon aria-hidden />
              <AlertDescription className="select-text wrap-anywhere">{taskMessage}</AlertDescription>
            </Alert>
          )}
          {replaceRevisionChanged && !busy && (
            <Alert variant="destructive" className="has-data-[slot=alert-action]:pr-28">
              <AlertCircleIcon aria-hidden />
              <AlertDescription className="wrap-anywhere">
                目标目录的检测快照已更新，请核对当前入口并重新确认后再继续替换。
              </AlertDescription>
              <AlertAction>
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  disabled={!ready || rechecking || requestFailed}
                  focusableWhenDisabled
                  onClick={() => {
                    setPinnedReplace({ scopeKey, revision: currentProjectRevision });
                    bodyRef.current?.focus();
                  }}
                >
                  重新确认
                </Button>
              </AlertAction>
            </Alert>
          )}
          {canRetryDetection && !busy && (
            <Alert variant="destructive" className="has-data-[slot=alert-action]:pr-28">
              <AlertCircleIcon aria-hidden />
              <AlertDescription className="flex min-w-0 flex-col gap-1 wrap-anywhere">
                <div>{requestFailed ? "无法读取当前检测结果。" : scopedDetectionIssue?.message}</div>
                {ready && !requestFailed && scopedDetectionIssue?.path && (
                  <TruncatedPath path={scopedDetectionIssue.path} copyable />
                )}
              </AlertDescription>
              <AlertAction>
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  disabled={!ready || rechecking}
                  focusableWhenDisabled
                  onClick={() => void refresh()}
                >
                  {(!ready || rechecking) && <Spinner data-icon="inline-start" aria-hidden />}
                  重新检测
                </Button>
              </AlertAction>
            </Alert>
          )}
          {readFailed && (
            <Alert variant="destructive" className="has-data-[slot=alert-action]:pr-28">
              <AlertCircleIcon aria-hidden />
              <AlertDescription className="wrap-anywhere">
                {active
                  ? "无法读取安装任务状态，正在重试。"
                  : "无法读取安装任务状态，请重试。"}
              </AlertDescription>
              <AlertAction>
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  disabled={operation !== null}
                  focusableWhenDisabled
                  onClick={reread}
                >
                  {operation !== null && <Spinner data-icon="inline-start" aria-hidden />}
                  立即重试
                </Button>
              </AlertAction>
            </Alert>
          )}
          {showConfirmUninstallAlert && (
            <Alert variant="destructive">
              <AlertCircleIcon aria-hidden />
              <AlertDescription>
                {workspaceCommands
                  ? `将卸载工作区 ${policy.target}，旧目录会保留，位置见任务输出。不影响本机全局安装。`
                  : project
                    ? `将从当前工作区目录移除 ${policy.target}，不会影响本机全局安装。`
                    : `确认卸载 ${name} 吗？`}
              </AlertDescription>
            </Alert>
          )}
          {showOutput && (
            <ToolInstallOutput
              output={submitting ? "" : (task?.output ?? "")}
              active={busy}
              taskId={submitting ? undefined : task?.id}
            />
          )}
          {showHelpLink && policy.help && (
            <div>
              <Button
                size="sm"
                variant="link"
                className="h-auto p-0"
                nativeButton={false}
                render={<a href={policy.help.href} target="_blank" rel="noreferrer" />}
              >
                {policy.help.label}
                <ExternalLinkIcon data-icon="inline-end" aria-hidden />
              </Button>
            </div>
          )}
          </div>
        )}

        {showFooter && (
          <DialogFooter>
            {confirmingUninstall && showUninstallButton && !busy && (
              <Button
                type="button"
                size="sm"
                variant="ghost"
                onClick={() => {
                  setUninstallConfirmRevision(null);
                  bodyRef.current?.focus();
                }}
              >
                取消
              </Button>
            )}
            {showUninstallButton && (
              <Button
                type="button"
                size="sm"
                variant="destructive"
                disabled={startDisabled || !policy.canUninstall}
                focusableWhenDisabled
                onClick={() => {
                  if (!confirmingUninstall) {
                    setUninstallConfirmRevision(currentProjectRevision);
                    return;
                  }
                  const pinnedRevision = uninstallConfirmRevision;
                  setUninstallConfirmRevision(null);
                  void startUninstall(channel, pinnedRevision ?? currentProjectRevision);
                }}
              >
                {uninstallBusy && <Spinner data-icon="inline-start" aria-hidden />}
                {confirmingUninstall ? "确认卸载" : policy.uninstallLabel}
              </Button>
            )}
            {showUpdateButton && (
              <Button
                type="button"
                size="sm"
                variant={workspaceNode.canSwitch ? "outline" : "default"}
                disabled={startDisabled || !workspaceNode.canUpdateCurrent}
                focusableWhenDisabled
                onClick={() => {
                  setUninstallConfirmRevision(null);
                  void startUpdate(channel);
                }}
              >
                {updateBusy && <Spinner data-icon="inline-start" aria-hidden />}
                {updateButtonLabel}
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
                    actionLabel === primaryInstallLabel && policy.explicitAriaLabel
                      ? primaryInstallLabel
                      : `${actionLabel} ${policy.target}`
                  }
                  disabled={actionDisabled}
                  focusableWhenDisabled
                  onClick={() => {
                    setUninstallConfirmRevision(null);
                    if (canCancel && task) {
                      void cancel(task.id);
                      return;
                    }
                    if (replacesExisting) {
                      if (pinnedReplaceRevision === null || replaceRevisionChanged) return;
                      void startInstall(channel, true, pinnedReplaceRevision);
                      return;
                    }
                    if (workspaceNode.enabled && workspaceNode.selectedMajor !== undefined) {
                      handleWorkspaceNodeAction("install", workspaceNode.selectedMajor);
                      return;
                    }
                    void startInstall(channel, false);
                  }}
                >
                  {primaryBusy && <Spinner data-icon="inline-start" aria-hidden />}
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
                      {extraManagedChannels.length > 0 && (
                        <DropdownMenuGroup>
                          {extraManagedChannels.map((item) => (
                            <DropdownMenuItem
                              key={item}
                              onClick={() => {
                                setUninstallConfirmRevision(null);
                                setSelectedChannel(item);
                                void startInstall(item);
                              }}
                            >
                              {getChannelInstallLabel(tool, item, name)}
                            </DropdownMenuItem>
                          ))}
                        </DropdownMenuGroup>
                      )}
                      {extraManagedChannels.length > 0 && guideChannels.length > 0 && (
                        <DropdownMenuSeparator />
                      )}
                      {guideChannels.length > 0 && (
                        <DropdownMenuGroup>
                          {guideChannels.map((item) => {
                            const info = getChannelDescriptor(item);
                            if (info.kind !== "guide") return null;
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
                          })}
                        </DropdownMenuGroup>
                      )}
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
