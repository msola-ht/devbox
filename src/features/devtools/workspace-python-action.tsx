import { AlertCircleIcon, InfoIcon, Settings2Icon } from "lucide-react";
import { useEffect, useId, useRef, useState } from "react";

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
import { Field, FieldTitle } from "@/components/ui/field";
import { Progress, ProgressLabel, ProgressValue } from "@/components/ui/progress";
import { Spinner } from "@/components/ui/spinner";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import { DevToolsService, type ToolDetection, type WorkspacePythonBackup } from "@/mygo";

import { ToolInstallOutput } from "./tool-install-output";
import { useToolInstall } from "./use-tool-install";
import {
  WorkspacePythonBackups,
  pythonBackupSavedAt,
  type PythonBackupAction,
} from "./workspace-python-backups";

type Confirmation = { action: "uninstall" } | { action: PythonBackupAction; backup: WorkspacePythonBackup };

const confirmationLabels = {
  uninstall: { title: "移除当前环境", submit: "确认移除" },
  restore_venv: { title: "恢复已保留的环境", submit: "确认恢复" },
  delete_venv_backup: { title: "永久删除环境备份", submit: "永久删除" },
} as const;

interface WorkspacePythonActionProps {
  project: string;
  result: ToolDetection | undefined;
  ready: boolean;
  requestFailed: boolean;
  reload: () => Promise<void>;
  refresh: () => Promise<boolean>;
}

export function WorkspacePythonAction({
  project,
  result,
  ready,
  requestFailed,
  reload,
  refresh,
}: WorkspacePythonActionProps) {
  const versionFieldId = useId();
  const bodyRef = useRef<HTMLDivElement>(null);
  const revision = result?.projectRevision ?? 0;
  const options = result?.workspacePython;
  const backups = options?.backups ?? [];
  const managed = result?.status === "available" || result?.status === "execution_blocked";
  const canCreate = result?.status === "not_found";
  const { task, active, rechecking, operation, readFailed, reread, runSubmission, cancel } =
    useToolInstall("python", "工作区 Python", reload, project);
  const [open, setOpen] = useState(false);
  const [confirmedRevision, setConfirmedRevision] = useState(0);
  const [choice, setChoice] = useState<string | null>(null);
  const [confirmation, setConfirmation] = useState<Confirmation | null>(null);
  const [retryingDetection, setRetryingDetection] = useState(false);

  const busy = active || operation !== null;
  const submitting = operation !== null && operation !== "canceling";
  const detectionIssue =
    result?.status === "failed" || result?.status === "project_unavailable" ? result : undefined;
  const canRetryDetection = requestFailed || Boolean(detectionIssue) || retryingDetection;
  const selectedID = choice ?? (canCreate ? options?.candidates[0]?.id : undefined);
  const candidate = options?.candidates.find(({ id }) => id === selectedID);
  const current =
    ready && !canRetryDetection && revision > 0 && !rechecking && !readFailed && task !== undefined;

  useEffect(() => {
    if (busy) {
      setConfirmedRevision(0);
    } else if (open && current && confirmedRevision === 0) {
      setConfirmedRevision(revision);
    }
  }, [busy, confirmedRevision, current, open, revision]);

  const stale = current && confirmedRevision > 0 && confirmedRevision !== revision;
  const showConfirmation = !stale && !busy ? confirmation : null;
  const backup = showConfirmation && "backup" in showConfirmation ? showConfirmation.backup : null;
  const latestBackup = backup && backups.find(({ id }) => id === backup.id);
  const canConfirm = current && confirmedRevision > 0 && (
    showConfirmation?.action === "uninstall" ? managed :
    showConfirmation?.action === "restore_venv" ? Boolean(latestBackup?.available && (managed || canCreate)) :
    Boolean(latestBackup)
  );
  const showOptions =
    !busy && !showConfirmation && (canCreate || managed) && Boolean(options?.candidates.length);
  const actionLabel = managed ? "新建版本并切换" : "创建环境";

  const taskFailed =
    !busy && (task?.status === "failed" || task?.status === "not_detected");

  const canceling = operation === "canceling" || task?.status === "canceling";
  const canCancel = task?.status === "running" && task.cancelable && operation === null;
  const downloadPercent =
    active && task?.status === "running" && !canceling ? task.downloadPercent : null;
  const progressValue =
    downloadPercent != null && downloadPercent < 100 ? downloadPercent : null;
  const progressLabel =
    operation === "canceling"
      ? "正在请求取消…"
      : operation === "uninstall"
        ? "正在移除工作区 .venv…"
        : operation === "update"
          ? "正在准备切换 Python 版本…"
          : operation === "install"
            ? "正在准备创建 Python 环境…"
            : operation === "restore_venv"
              ? "正在准备恢复环境…"
              : operation === "delete_venv_backup"
                ? "正在准备删除环境备份…"
                : task?.message || "正在处理…";

  const triggerDisabled = !result && !task && !busy && !requestFailed && !readFailed;
  const triggerTooltip = busy
    ? "查看工作区 Python 操作进度"
    : taskFailed
      ? "工作区 Python 操作失败，点击查看详情"
      : readFailed
        ? "无法读取工作区 Python 任务状态，点击重试"
        : triggerDisabled
          ? "正在检测工作区 Python"
          : "管理工作区 Python";

  const descriptions = {
    uninstall: "移除后仍可在这里恢复。请先关闭正在使用这个环境的终端任务和 IDE 进程。",
    restore_venv: managed
      ? "原有依赖会随备份恢复；当前环境会保留。请先关闭正在使用当前环境的终端任务和 IDE 进程。"
      : "恢复到当前工作区的 .venv，保留备份中的依赖。",
    delete_venv_backup: backup?.deleting
      ? "继续删除这个备份的剩余文件，不影响当前环境。"
      : "只删除这个备份和其中的依赖，不影响当前环境。删除后无法恢复。",
  };
  const dialogDescription = showConfirmation
    ? descriptions[showConfirmation.action]
    : result?.status === "available"
      ? `当前目录已安装 Python ${result.version}，仅管理工作区根目录的 .venv。`
      : result?.status === "execution_blocked"
        ? `当前目录的 Python ${result.version} 受管但运行受限，仅管理工作区根目录的 .venv。`
        : "仅管理当前工作区根目录的 .venv。";

  function confirmCurrent() {
    setConfirmedRevision(!busy && current ? revision : 0);
    setConfirmation(null);
    setChoice(null);
    bodyRef.current?.focus();
  }

  function leaveConfirmation() {
    setConfirmation(null);
    bodyRef.current?.focus();
  }

  function changeOpen(next: boolean) {
    if (next) confirmCurrent();
    else setConfirmation(null);
    setOpen(next);
  }

  function retryDetection() {
    if (retryingDetection || !ready || rechecking) return;
    setRetryingDetection(true);
    void refresh().finally(() => {
      setRetryingDetection(false);
    });
  }

  function submit() {
    if (!current || stale || busy || confirmedRevision === 0) return;
    if (showConfirmation && !canConfirm) return;
    const action =
      showConfirmation?.action ?? (candidate ? (managed ? "update" : canCreate ? "install" : null) : null);
    if (!action) return;
    const target = backup?.id ?? (action === "uninstall" ? "" : (candidate?.id ?? ""));
    const submittedRevision = confirmedRevision;
    setConfirmation(null);
    setChoice(null);
    setConfirmedRevision(0);
    void runSubmission(
      action,
      () => DevToolsService.startWorkspacePythonAction(project, action, target, submittedRevision),
      "无法启动工作区 Python 操作",
    );
  }

  return (
    <Dialog open={open} onOpenChange={changeOpen}>
      <Tooltip>
        <DialogTrigger
          render={
            <TooltipTrigger
              render={
                <Button
                  type="button"
                  variant="outline"
                  size="icon-sm"
                  disabled={triggerDisabled}
                  focusableWhenDisabled
                  aria-label={triggerTooltip}
                />
              }
            />
          }
        >
          {busy ? (
            <Spinner aria-hidden />
          ) : taskFailed || readFailed ? (
            <AlertCircleIcon className="text-destructive" aria-hidden />
          ) : (
            <Settings2Icon aria-hidden />
          )}
        </DialogTrigger>
        <TooltipContent>{triggerTooltip}</TooltipContent>
      </Tooltip>
      <DialogContent className="max-h-[calc(100dvh-2rem)] grid-cols-1 grid-rows-[auto_minmax(0,1fr)_auto] sm:max-w-lg">
        <DialogHeader className="min-w-0 pr-8">
          <DialogTitle>
            {showConfirmation ? confirmationLabels[showConfirmation.action].title : "工作区 Python"}
          </DialogTitle>
          <DialogDescription className="wrap-anywhere">{dialogDescription}</DialogDescription>
        </DialogHeader>

        <div
          ref={bodyRef}
          tabIndex={0}
          className="flex min-h-0 min-w-0 flex-col gap-3 overflow-y-auto rounded-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
        >
          <div className="flex min-w-0 items-center gap-2 text-xs text-muted-foreground">
            <span className="shrink-0">目标目录</span>
            <TruncatedPath path={project} copyable />
          </div>

          {!busy && !showConfirmation && result?.status === "execution_blocked" && result.message && (
            <Alert>
              <InfoIcon aria-hidden />
              <AlertDescription className="wrap-anywhere">{result.message}</AlertDescription>
            </Alert>
          )}

          {showOptions && (
            <Field data-disabled={!current || stale || undefined}>
              <FieldTitle id={versionFieldId}>Python 版本</FieldTitle>
              <ToggleGroup
                aria-labelledby={versionFieldId}
                variant="outline"
                value={candidate ? [candidate.id] : []}
                onValueChange={(next) => setChoice(next[0] ?? "")}
                disabled={!current || stale}
                className="flex-wrap"
              >
                {options?.candidates.map(({ id, series }) => (
                  <ToggleGroupItem key={id} value={id}>
                    {series}
                  </ToggleGroupItem>
                ))}
              </ToggleGroup>
            </Field>
          )}

          {!busy && !showConfirmation && candidate && (
            <p className="text-sm text-muted-foreground wrap-anywhere">
              {managed
                ? `Python ${result.version} → ${candidate.version}。新环境不继承第三方包；切换前先关闭正在使用旧环境的终端任务和 IDE 进程。`
                : `将创建 Python ${candidate.version} 环境，不会自动安装项目依赖。`}
            </p>
          )}

          {!busy && !showConfirmation && !showOptions && !canRetryDetection && (
            result?.status === "unverified" && result.message ? (
              <Alert>
                <InfoIcon aria-hidden />
                <AlertDescription className="wrap-anywhere">{result.message}</AlertDescription>
              </Alert>
            ) : (
              <p className="text-sm text-muted-foreground wrap-anywhere">
                {options?.message ||
                  (managed
                    ? "没有可切换的新构建。"
                    : !ready
                      ? "正在读取可用版本…"
                      : result?.message || "暂无可用 Python 版本。")}
              </p>
            )
          )}

          {backup && (
            <p className="text-sm wrap-anywhere">
              Python {backup.version} · {pythonBackupSavedAt(backup)}
            </p>
          )}

          {current && backup && (!latestBackup || (showConfirmation?.action === "restore_venv" && !latestBackup.available)) && (
            <Alert variant="destructive">
              <AlertCircleIcon aria-hidden />
              <AlertDescription className="wrap-anywhere">
                {latestBackup ? "备份的基础解释器已不可用。" : "这个备份已不可用，请返回后重新选择。"}
              </AlertDescription>
            </Alert>
          )}

          {!busy && !showConfirmation && backups.length > 0 && (
            <WorkspacePythonBackups
              backups={backups}
              disabled={!current || stale || confirmedRevision === 0}
              canRestore={managed || canCreate}
              onAction={(action, backup) => setConfirmation({ action, backup })}
            />
          )}

          {stale && !busy && (
            <Alert variant="destructive">
              <AlertCircleIcon aria-hidden />
              <AlertDescription className="wrap-anywhere">
                工作区检测状态已更新，请核对当前信息并重新确认后再继续操作。
              </AlertDescription>
            </Alert>
          )}

          {(canRetryDetection || (!showConfirmation && options?.backupMessage)) && !busy && (
            <Alert variant="destructive" className="has-data-[slot=alert-action]:pr-28">
              <AlertCircleIcon aria-hidden />
              <AlertDescription className="flex min-w-0 flex-col gap-1 wrap-anywhere">
                <div>
                  {requestFailed
                    ? "无法读取当前工作区检测结果。"
                    : detectionIssue?.message || options?.backupMessage || "正在重新检测…"}
                </div>
                {ready && !requestFailed && detectionIssue?.path && (
                  <TruncatedPath path={detectionIssue.path} copyable />
                )}
              </AlertDescription>
              <AlertAction>
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  disabled={retryingDetection || !ready || rechecking}
                  focusableWhenDisabled
                  onClick={retryDetection}
                >
                  {(retryingDetection || !ready || rechecking) && (
                    <Spinner data-icon="inline-start" aria-hidden />
                  )}
                  重新检测
                </Button>
              </AlertAction>
            </Alert>
          )}

          {readFailed && (
            <Alert variant="destructive" className="has-data-[slot=alert-action]:pr-28">
              <AlertCircleIcon aria-hidden />
              <AlertDescription className="wrap-anywhere">
                {active ? "无法读取操作任务状态，正在重试。" : "无法读取上次操作状态，请重试。"}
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

          {busy ? (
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
          ) : taskFailed && !showConfirmation ? (
            <Alert variant="destructive">
              <AlertCircleIcon aria-hidden />
              <AlertDescription className="select-text wrap-anywhere">
                上次操作结果：{task.message}
              </AlertDescription>
            </Alert>
          ) : (
            task &&
            !showConfirmation && (
              <p
                className="select-text wrap-anywhere text-xs text-muted-foreground"
                role="status"
              >
                上次操作结果：{task.message}
              </p>
            )
          )}

          {!showConfirmation && (busy || task?.output) && (
            <ToolInstallOutput
              active={busy}
              output={submitting ? "" : (task?.output ?? "")}
              taskId={submitting ? undefined : task?.id}
            />
          )}
        </div>

        <DialogFooter>
          {busy ? (
            <>
              <Button
                type="button"
                size="sm"
                variant="outline"
                onClick={() => changeOpen(false)}
              >
                后台继续
              </Button>
              {(canCancel || canceling) && (
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  disabled={!canCancel}
                  focusableWhenDisabled
                  onClick={() => task && void cancel(task.id)}
                >
                  {canceling && <Spinner data-icon="inline-start" aria-hidden />}
                  {canceling ? "正在取消" : "取消任务"}
                </Button>
              )}
            </>
          ) : stale ? (
            <>
              <Button
                type="button"
                size="sm"
                variant="outline"
                onClick={() => changeOpen(false)}
              >
                关闭
              </Button>
              <Button type="button" size="sm" onClick={confirmCurrent}>
                重新确认
              </Button>
            </>
          ) : showConfirmation ? (
            <>
              <Button
                type="button"
                size="sm"
                key="back-from-confirmation"
                autoFocus
                variant="outline"
                onClick={leaveConfirmation}
              >
                返回
              </Button>
              <Button
                type="button"
                size="sm"
                variant={showConfirmation.action === "restore_venv" ? "default" : "destructive"}
                disabled={!canConfirm}
                focusableWhenDisabled
                onClick={submit}
              >
                {backup?.deleting ? "继续删除" : confirmationLabels[showConfirmation.action].submit}
              </Button>
            </>
          ) : (
            <>
              {managed && (
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  disabled={!current}
                  focusableWhenDisabled
                  onClick={() => setConfirmation({ action: "uninstall" })}
                >
                  移除…
                </Button>
              )}
              {(canCreate || managed) && showOptions && (
                <Button
                  type="button"
                  size="sm"
                  disabled={!current || !candidate}
                  focusableWhenDisabled
                  onClick={submit}
                >
                  {actionLabel}
                </Button>
              )}
              {!managed && !showOptions && (
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  onClick={() => changeOpen(false)}
                >
                  关闭
                </Button>
              )}
            </>
          )}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
