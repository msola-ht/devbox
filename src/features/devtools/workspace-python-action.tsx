import { AlertCircleIcon, InfoIcon, Settings2Icon } from "lucide-react";
import { useEffect, useId, useState } from "react";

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
import { DevToolsService, type ToolDetection } from "@/mygo";

import { ToolInstallOutput } from "./tool-install-output";
import { useToolInstall } from "./use-tool-install";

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
  const revision = result?.projectRevision ?? 0;
  const options = result?.workspacePython;
  const managed = result?.status === "available" || result?.status === "execution_blocked";
  const canCreate = result?.status === "not_found";
  const { task, active, rechecking, operation, readFailed, reread, runSubmission, cancel } =
    useToolInstall("python", "工作区 Python", reload, project);
  const [open, setOpen] = useState(false);
  const [confirmedRevision, setConfirmedRevision] = useState(0);
  const [choice, setChoice] = useState<string | null>(null);
  const [removing, setRemoving] = useState(false);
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
  const showRemoving = removing && managed && !stale && !busy;
  const showOptions =
    !busy && !showRemoving && (canCreate || managed) && Boolean(options?.candidates.length);
  const actionLabel = managed ? "切换版本" : "创建环境";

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

  const dialogDescription = showRemoving
    ? "移除后会保留旧目录。请先关闭正在使用这个环境的终端任务和 IDE 进程。"
    : result?.status === "available"
      ? `当前目录已安装 Python ${result.version}，仅管理工作区根目录的 .venv。`
      : result?.status === "execution_blocked"
        ? `当前目录的 Python ${result.version} 受管但运行受限，仅管理工作区根目录的 .venv。`
        : "仅管理当前工作区根目录的 .venv。";

  function confirmCurrent() {
    setConfirmedRevision(!busy && current ? revision : 0);
    setRemoving(false);
    setChoice(null);
  }

  function changeOpen(next: boolean) {
    if (next) confirmCurrent();
    else setRemoving(false);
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
    const action =
      showRemoving && managed
        ? "uninstall"
        : candidate && managed
          ? "update"
          : candidate && canCreate
            ? "install"
            : null;
    if (!action) return;
    const target = action === "uninstall" ? "" : (candidate?.id ?? "");
    const submittedRevision = confirmedRevision;
    setRemoving(false);
    setChoice(null);
    setConfirmedRevision(0);
    void runSubmission(
      action,
      () => DevToolsService.startWorkspacePythonAction(project, action, target, submittedRevision),
      action === "uninstall" ? "无法移除 .venv" : "无法启动 Python 环境操作",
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
          <DialogTitle>{showRemoving ? "移除工作区 .venv" : "工作区 Python"}</DialogTitle>
          <DialogDescription className="wrap-anywhere">{dialogDescription}</DialogDescription>
        </DialogHeader>

        <div
          tabIndex={0}
          className="flex min-h-0 min-w-0 flex-col gap-3 overflow-y-auto rounded-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
        >
          <div className="flex min-w-0 items-center gap-2 text-xs text-muted-foreground">
            <span className="shrink-0">目标目录</span>
            <TruncatedPath path={project} copyable />
          </div>

          {!busy && !showRemoving && result?.status === "execution_blocked" && result.message && (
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

          {!busy && !showRemoving && candidate && (
            <p className="text-sm text-muted-foreground wrap-anywhere">
              {managed
                ? `Python ${result.version} → ${candidate.version}。新环境不继承第三方包；切换前先关闭正在使用旧环境的终端任务和 IDE 进程。`
                : `将创建 Python ${candidate.version} 环境，不会自动安装项目依赖。`}
            </p>
          )}

          {!busy && !showRemoving && !showOptions && !canRetryDetection && (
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

          {showRemoving && (
            <Alert variant="destructive">
              <AlertCircleIcon aria-hidden />
              <AlertDescription className="wrap-anywhere">
                将移除当前工作区根目录的 .venv，旧目录会保留在{" "}
                <code className="rounded bg-muted px-1 py-0.5 text-foreground">
                  .devbox-venv-*/old
                </code>
                ，不影响本机全局 Python。
              </AlertDescription>
            </Alert>
          )}

          {stale && !busy && (
            <Alert variant="destructive">
              <AlertCircleIcon aria-hidden />
              <AlertDescription className="wrap-anywhere">
                工作区检测状态已更新，请核对当前信息并重新确认后再继续操作。
              </AlertDescription>
            </Alert>
          )}

          {canRetryDetection && !busy && (
            <Alert variant="destructive" className="has-data-[slot=alert-action]:pr-28">
              <AlertCircleIcon aria-hidden />
              <AlertDescription className="flex min-w-0 flex-col gap-1 wrap-anywhere">
                <div>
                  {requestFailed || !detectionIssue
                    ? "无法读取当前工作区检测结果。"
                    : detectionIssue.message}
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
          ) : taskFailed && !showRemoving ? (
            <Alert variant="destructive">
              <AlertCircleIcon aria-hidden />
              <AlertDescription className="select-text wrap-anywhere">
                上次操作结果：{task.message}
              </AlertDescription>
            </Alert>
          ) : (
            task &&
            !showRemoving && (
              <p
                className="select-text wrap-anywhere text-xs text-muted-foreground"
                role="status"
              >
                上次操作结果：{task.message}
              </p>
            )
          )}

          {!showRemoving && (busy || task?.output) && (
            <ToolInstallOutput
              active={busy}
              output={submitting ? "" : (task?.output ?? "")}
              taskId={submitting ? undefined : task?.id}
            />
          )}

          {!busy && !showRemoving && (
            <p className="text-xs leading-relaxed text-muted-foreground">
              如需找回旧环境，请在工作区显示隐藏文件并查看{" "}
              <code className="rounded bg-muted px-1 py-0.5 text-foreground">
                .devbox-venv-*/old
              </code>
              。
            </p>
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
          ) : showRemoving ? (
            <>
              <Button
                type="button"
                size="sm"
                autoFocus
                variant="outline"
                onClick={() => setRemoving(false)}
              >
                返回
              </Button>
              <Button
                type="button"
                size="sm"
                variant="destructive"
                disabled={!current}
                focusableWhenDisabled
                onClick={submit}
              >
                确认移除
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
                  onClick={() => setRemoving(true)}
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
