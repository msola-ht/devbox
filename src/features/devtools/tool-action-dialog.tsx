import { AlertCircleIcon } from "lucide-react";
import type { ReactNode, RefObject } from "react";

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
import { Progress, ProgressLabel, ProgressValue } from "@/components/ui/progress";
import { Spinner } from "@/components/ui/spinner";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import { cn } from "@/lib/utils";
import type { ToolInstallTask } from "@/mygo";

import { ToolInstallOutput } from "./tool-install-output";

interface ToolActionDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  triggerIcon: ReactNode;
  triggerTooltip: string;
  triggerDisabled?: boolean;
  title: string;
  description?: ReactNode;
  project?: string;
  hasBody?: boolean;
  bodyRef?: RefObject<HTMLDivElement | null>;
  initialFocus?: React.ComponentProps<typeof DialogContent>["initialFocus"];
  children?: ReactNode;
  footer?: ReactNode;
}

export function ToolActionDialog({
  open,
  onOpenChange,
  triggerIcon,
  triggerTooltip,
  triggerDisabled = false,
  title,
  description,
  project,
  hasBody = true,
  bodyRef,
  initialFocus,
  children,
  footer,
}: ToolActionDialogProps) {
  const showFooter = Boolean(footer);

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <Tooltip>
        <DialogTrigger
          render={
            <TooltipTrigger
              render={
                <Button
                  type="button"
                  size="icon-sm"
                  variant="outline"
                  disabled={triggerDisabled}
                  focusableWhenDisabled
                  aria-label={triggerTooltip}
                />
              }
            />
          }
        >
          {triggerIcon}
        </DialogTrigger>
        <TooltipContent>{triggerTooltip}</TooltipContent>
      </Tooltip>
      <DialogContent
        initialFocus={initialFocus}
        className={cn(
          "max-h-[calc(100dvh-2rem)] grid-cols-1 sm:max-w-lg",
          hasBody
            ? showFooter
              ? "grid-rows-[auto_minmax(0,1fr)_auto]"
              : "grid-rows-[auto_minmax(0,1fr)]"
            : showFooter
              ? "grid-rows-[auto_auto]"
              : "grid-rows-[auto]",
        )}
      >
        <DialogHeader className="min-w-0 pr-8">
          <DialogTitle>{title}</DialogTitle>
          {description && (
            <DialogDescription className="wrap-anywhere">{description}</DialogDescription>
          )}
        </DialogHeader>

        {hasBody && (
          <div
            ref={bodyRef}
            tabIndex={0}
            className="-mx-1 -my-0.5 flex min-h-0 min-w-0 flex-col gap-3 overflow-y-auto rounded-sm px-1 py-0.5 focus-visible:outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
          >
            {project && (
              <div className="flex min-w-0 items-center gap-2 text-xs text-muted-foreground">
                <span className="shrink-0">目标目录</span>
                <TruncatedPath path={project} copyable />
              </div>
            )}
            {children}
          </div>
        )}

        {showFooter && <DialogFooter>{footer}</DialogFooter>}
      </DialogContent>
    </Dialog>
  );
}

interface DetectionRetryAlertProps {
  message: string;
  path?: string;
  showRetry?: boolean;
  retrying: boolean;
  onRetry: () => void;
  retryLabel?: string;
}

export function DetectionRetryAlert({
  message,
  path,
  showRetry = true,
  retrying,
  onRetry,
  retryLabel = "重新检测",
}: DetectionRetryAlertProps) {
  return (
    <Alert variant="destructive">
      <AlertCircleIcon aria-hidden />
      <AlertDescription className="flex min-w-0 flex-col gap-2 wrap-anywhere">
        <div className="flex min-w-0 flex-col gap-1">
          <div>{message}</div>
          {path && <TruncatedPath path={path} copyable />}
        </div>
        {showRetry && (
          <div>
            <Button
              type="button"
              size="sm"
              variant="outline"
              disabled={retrying}
              focusableWhenDisabled
              onClick={onRetry}
            >
              {retrying && <Spinner data-icon="inline-start" aria-hidden />}
              {retryLabel}
            </Button>
          </div>
        )}
      </AlertDescription>
    </Alert>
  );
}

interface ToolTaskFeedbackProps {
  busy: boolean;
  active: boolean;
  submitting: boolean;
  showProgress: boolean;
  progressValue: number | null;
  progressLabel: string;
  statusMessage?: string;
  taskFailed: boolean;
  failedMessage?: string;
  readFailed: boolean;
  readFailedActiveMessage?: string;
  readFailedIdleMessage?: string;
  rereadDisabled: boolean;
  onReread: () => void;
  showOutput: boolean;
  task: ToolInstallTask | null | undefined;
}

export function ToolTaskFeedback({
  busy,
  active,
  submitting,
  showProgress,
  progressValue,
  progressLabel,
  statusMessage,
  taskFailed,
  failedMessage,
  readFailed,
  readFailedActiveMessage = "无法读取安装任务状态，正在重试。",
  readFailedIdleMessage = "无法读取安装任务状态，请重试。",
  rereadDisabled,
  onReread,
  showOutput,
  task,
}: ToolTaskFeedbackProps) {
  return (
    <>
      {readFailed && (
        <DetectionRetryAlert
          message={active ? readFailedActiveMessage : readFailedIdleMessage}
          retrying={rereadDisabled}
          onRetry={onReread}
          retryLabel="立即重试"
        />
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
        statusMessage && (
          <div
            role="status"
            className="flex items-center gap-2 text-xs text-muted-foreground select-text wrap-anywhere"
          >
            {busy && <Spinner className="shrink-0 motion-reduce:animate-none" aria-hidden />}
            <span>{statusMessage}</span>
          </div>
        )
      )}
      {taskFailed && failedMessage && (
        <Alert variant="destructive">
          <AlertCircleIcon aria-hidden />
          <AlertDescription className="select-text wrap-anywhere">{failedMessage}</AlertDescription>
        </Alert>
      )}
      {showOutput && (
        <ToolInstallOutput
          output={submitting ? "" : (task?.output ?? "")}
          active={busy}
          taskId={submitting ? undefined : task?.id}
        />
      )}
    </>
  );
}
