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
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Spinner } from "@/components/ui/spinner";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import type { InstallChannel, InstallTool, ToolDetection } from "@/mygo";

import {
  actionUsesDownloadProgress,
  deriveInstallPolicy,
  getChannelDescriptor,
  getChannelInstallLabel,
} from "./install-policy";
import { DetectionRetryAlert, ToolActionDialog, ToolTaskFeedback } from "./tool-action-dialog";
import {
  buildToolScopeKey,
  getPrimaryToolResult,
  type ToolDefinition,
} from "./tool-catalog";
import { toolInstallActionLabels, useToolInstall } from "./use-tool-install";
import { useWorkspaceNode, WorkspaceNodeSection } from "./workspace-node-section";
import { WorkspacePythonAction } from "./workspace-python-action";

interface ToolInstallActionProps {
  tool: InstallTool;
  project?: string;
  inProjectScope?: boolean;
  scopedPanel?: ToolDefinition["scopedPanel"];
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
  if (props.project && props.scopedPanel === "python") {
    return (
      <WorkspacePythonAction
        project={props.project}
        result={getPrimaryToolResult(props.results)}
        ready={props.ready}
        requestFailed={props.requestFailed}
        reload={props.reload}
        refresh={props.refresh}
      />
    );
  }

  const managedChannels = props.channels.filter(
    (channel) => getChannelDescriptor(channel).kind === "managed",
  );
  const guideChannels = props.channels.filter(
    (channel) => getChannelDescriptor(channel).kind === "guide",
  );

  if (managedChannels.length === 0) {
    const guideChannel = guideChannels[0];
    if (!guideChannel) return null;
    const summary = getPrimaryToolResult(props.results);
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

function WorkspacePathHint({
  executablePath,
  workspaceCommands,
  showNodeGlobalHint,
}: {
  executablePath: string | undefined;
  workspaceCommands: string | undefined;
  showNodeGlobalHint: boolean;
}) {
  if (!executablePath || !workspaceCommands) return null;
  const separatorIndex = Math.max(
    executablePath.lastIndexOf("/"),
    executablePath.lastIndexOf("\\"),
  );
  if (separatorIndex <= 0) return null;
  const terminalPath = executablePath.slice(0, separatorIndex);

  return (
    <div className="flex min-w-0 flex-col gap-1 text-xs text-muted-foreground">
      <p className="leading-relaxed">
        将此目录放到当前终端 PATH 的最前面，即可优先使用这里的 {workspaceCommands}。
      </p>
      <TruncatedPath path={terminalPath} copyable copyLabel="复制终端 PATH 目录" />
      {showNodeGlobalHint && (
        <p className="leading-relaxed">
          项目依赖用{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-foreground">npm install</code>
          ，临时命令用{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-foreground">npx</code>。用{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-foreground">npm install -g</code>{" "}
          时，请用{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-foreground">--prefix</code>{" "}
          指定其他目录，以免改动运行时并阻止更新或卸载。
        </p>
      )}
    </div>
  );
}

function InstallChannelMenu({
  tool,
  name,
  disabled,
  extraManagedChannels,
  guideChannels,
  onSelectChannel,
}: {
  tool: InstallTool;
  name: string;
  disabled: boolean;
  extraManagedChannels: readonly InstallChannel[];
  guideChannels: readonly InstallChannel[];
  onSelectChannel: (channel: InstallChannel) => void;
}) {
  const channelPickerLabel = `选择 ${name} 其他安装渠道`;

  return (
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
                  disabled={disabled}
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
              <DropdownMenuItem key={item} onClick={() => onSelectChannel(item)}>
                {getChannelInstallLabel(tool, item, name)}
              </DropdownMenuItem>
            ))}
          </DropdownMenuGroup>
        )}
        {extraManagedChannels.length > 0 && guideChannels.length > 0 && <DropdownMenuSeparator />}
        {guideChannels.length > 0 && (
          <DropdownMenuGroup>
            {guideChannels.map((item) => {
              const info = getChannelDescriptor(item);
              if (info.kind !== "guide") return null;
              return (
                <DropdownMenuItem
                  key={item}
                  render={<a href={info.help.href} target="_blank" rel="noreferrer" />}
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
  const scopeKey = buildToolScopeKey(tool, project);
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
    uninstallConfirmRevision !== null && uninstallConfirmRevision === currentProjectRevision;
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
    if (replacesExisting && pinnedReplaceRevision === null && currentProjectRevision > 0) {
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
    !busy && (task?.status === "failed" || task?.status === "not_detected" || missingInstaller);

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
  const message =
    (operation ? startingMessages[operation] : undefined) ?? (failed ? undefined : taskMessage);
  const downloadPercent = active && task?.status === "running" ? task.downloadPercent : null;
  const activeAction = operation && operation !== "canceling" ? operation : task?.action;
  const channelDescriptor = getChannelDescriptor(channel);
  const workspaceCommands =
    project && channelDescriptor.kind === "managed" ? channelDescriptor.workspaceCommands : undefined;
  const showsDownloadProgress =
    channelDescriptor.kind === "managed" && channelDescriptor.downloadProgress;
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
    busy ||
    !ready ||
    rechecking ||
    task === undefined ||
    readFailed ||
    Boolean(project && (requestFailed || !currentProjectRevision));
  const actionDisabled =
    !canCancel && (!canTriggerPrimary || startDisabled || replaceConfirmationPending);

  const showUpdateButton =
    Boolean(updateButtonLabel) &&
    (workspaceNode.canUpdateCurrent ||
      operation === "update" ||
      (active && task?.action === "update"));
  const showUninstallButton =
    Boolean(policy.uninstallLabel) &&
    (policy.canUninstall ||
      operation === "uninstall" ||
      (active && task?.action === "uninstall"));
  const showInstallOrCancelButton = busy || canTriggerPrimary;
  const showFooter =
    showUninstallButton || showUpdateButton || showInstallOrCancelButton || replaceRevisionChanged;
  const showChannelPicker = !busy && isNewInstall && extraChannelsCount > 0;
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
  const uninstallBusy = operation === "uninstall" || (active && task?.action === "uninstall");
  const updateBusy = operation === "update" || (active && task?.action === "update");
  const primaryBusy =
    operation === "canceling" || task?.status === "canceling" || (busy && !canCancel);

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

  const triggerIcon = busy ? (
    <Spinner aria-hidden />
  ) : failed || readFailed ? (
    <AlertCircleIcon className="text-destructive" aria-hidden />
  ) : prerequisiteOnly ? (
    <InfoIcon className="text-muted-foreground" aria-hidden />
  ) : showInstallTrigger ? (
    <DownloadIcon aria-hidden />
  ) : (
    <Settings2Icon aria-hidden />
  );

  const dialogDescription = project
    ? replacesExisting
      ? policy.replaceDescription
      : availableSummary
        ? `当前目录已安装 ${availableSummary.version}`
        : "在当前工作区中安装与管理"
    : availableSummary
      ? `本机当前版本：${availableSummary.version}`
      : "本机全局环境";

  const footer = showFooter ? (
    replaceRevisionChanged && !busy ? (
      <>
        <Button type="button" size="sm" variant="outline" onClick={() => handleOpenChange(false)}>
          关闭
        </Button>
        <Button
          type="button"
          size="sm"
          disabled={!ready || rechecking || requestFailed}
          focusableWhenDisabled
          onClick={() => {
            setPinnedReplace({ scopeKey, revision: currentProjectRevision });
            bodyRef.current?.focus();
          }}
        >
          重新确认
        </Button>
      </>
    ) : showConfirmUninstallAlert ? (
      <>
        <Button
          type="button"
          size="sm"
          key="back-from-uninstall"
          autoFocus
          variant="outline"
          onClick={() => {
            setUninstallConfirmRevision(null);
            bodyRef.current?.focus();
          }}
        >
          返回
        </Button>
        <Button
          type="button"
          size="sm"
          variant="destructive"
          disabled={startDisabled || !policy.canUninstall}
          focusableWhenDisabled
          onClick={() => {
            const pinnedRevision = uninstallConfirmRevision;
            setUninstallConfirmRevision(null);
            void startUninstall(channel, pinnedRevision ?? currentProjectRevision);
          }}
        >
          确认卸载
        </Button>
      </>
    ) : busy ? (
      <>
        <Button type="button" size="sm" variant="outline" onClick={() => handleOpenChange(false)}>
          后台继续
        </Button>
        <Button
          type="button"
          size="sm"
          variant="outline"
          aria-label={`${actionLabel} ${policy.target}`}
          disabled={actionDisabled}
          focusableWhenDisabled
          onClick={() => {
            if (canCancel && task) {
              void cancel(task.id);
            }
          }}
        >
          {primaryBusy && <Spinner data-icon="inline-start" aria-hidden />}
          {actionLabel}
        </Button>
      </>
    ) : (
      <>
        {showUninstallButton && (
          <Button
            type="button"
            size="sm"
            variant="destructive"
            disabled={startDisabled || !policy.canUninstall}
            focusableWhenDisabled
            onClick={() => setUninstallConfirmRevision(currentProjectRevision)}
          >
            {uninstallBusy && <Spinner data-icon="inline-start" aria-hidden />}
            {policy.uninstallLabel}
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
              <InstallChannelMenu
                tool={tool}
                name={name}
                disabled={startDisabled}
                extraManagedChannels={extraManagedChannels}
                guideChannels={guideChannels}
                onSelectChannel={(item) => {
                  setUninstallConfirmRevision(null);
                  setSelectedChannel(item);
                  void startInstall(item);
                }}
              />
            )}
          </div>
        )}
      </>
    )
  ) : undefined;

  return (
    <ToolActionDialog
      open={open}
      onOpenChange={handleOpenChange}
      triggerIcon={triggerIcon}
      triggerTooltip={triggerTooltip}
      title={dialogTitle}
      description={dialogDescription}
      project={project || undefined}
      hasBody={hasBodyContent}
      bodyRef={bodyRef}
      initialFocus={
        !busy && workspaceNode.showPicker && !startDisabled
          ? () => workspaceNode.focusRef.current ?? true
          : undefined
      }
      footer={footer}
    >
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
      {!busy && (
        <WorkspacePathHint
          executablePath={availableSummary?.path}
          workspaceCommands={workspaceCommands}
          showNodeGlobalHint={tool === "node"}
        />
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
      {showPrerequisiteAlert && (
        <Alert>
          <InfoIcon aria-hidden />
          <AlertDescription>{policy.prerequisiteHint}</AlertDescription>
        </Alert>
      )}
      {replaceRevisionChanged && !busy && (
        <Alert variant="destructive">
          <AlertCircleIcon aria-hidden />
          <AlertDescription className="wrap-anywhere">
            目标目录的检测快照已更新，请核对当前入口并在下方点击「重新确认」后再继续替换。
          </AlertDescription>
        </Alert>
      )}
      {canRetryDetection && !busy && (
        <DetectionRetryAlert
          message={
            requestFailed
              ? "无法读取当前检测结果。"
              : scopedDetectionIssue?.message || "当前检测失败。"
          }
          path={ready && !requestFailed ? scopedDetectionIssue?.path || undefined : undefined}
          retrying={!ready || rechecking}
          onRetry={() => void refresh()}
        />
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
      <ToolTaskFeedback
        busy={busy}
        active={active}
        submitting={submitting}
        showProgress={showProgress}
        progressValue={progressValue}
        progressLabel={progressLabel}
        statusMessage={message ?? undefined}
        taskFailed={failed}
        failedMessage={taskMessage ?? undefined}
        readFailed={readFailed}
        rereadDisabled={operation !== null}
        onReread={reread}
        showOutput={showOutput}
        task={task}
      />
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
    </ToolActionDialog>
  );
}
