import { CheckIcon, ChevronDownIcon, CopyIcon } from "lucide-react";
import { useEffect, useRef, useState } from "react";

import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { CardFooter } from "@/components/ui/card";
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from "@/components/ui/collapsible";
import { Progress, ProgressLabel, ProgressValue } from "@/components/ui/progress";
import { Spinner } from "@/components/ui/spinner";
import { cn } from "@/lib/utils";
import type { InstallChannel, InstallTool, ToolDetection } from "@/mygo";

import { deriveInstallPolicy, installHelpLinks, isGuideOnlyChannel } from "./install-policy";
import { useToolInstall } from "./use-tool-install";

interface ToolInstallActionProps {
  tool: InstallTool;
  channels: readonly InstallChannel[];
  name: string;
  results: ToolDetection[];
  ready: boolean;
  requestFailed: boolean;
  reload: () => Promise<void>;
  hideInstallButton: boolean;
}

export function ToolInstallAction(props: ToolInstallActionProps) {
  const primaryChannel = props.channels[0];
  if (!primaryChannel) return null;

  if (isGuideOnlyChannel(primaryChannel)) {
    const summary =
      props.results.find(({ status }) => status === "available") ?? props.results[0];
    const help = installHelpLinks[primaryChannel];
    if (
      !help ||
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
          render={<a href={help.href} target="_blank" rel="noreferrer" />}
        >
          {help.label}
        </Button>
      </CardFooter>
    );
  }

  return <ManagedToolInstallAction {...props} channel={primaryChannel} />;
}

function ManagedToolInstallAction({
  tool,
  channel,
  name,
  results,
  ready,
  reload,
  hideInstallButton,
}: ToolInstallActionProps & { channel: InstallChannel }) {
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
  const busy = active || operation !== null;
  const [focusedAction, setFocusedAction] = useState<"install" | "update" | null>(null);
  const [outputOpen, setOutputOpen] = useState(false);
  const [copied, setCopied] = useState(false);
  const outputRef = useRef<HTMLPreElement>(null);

  const policy = deriveInstallPolicy({ tool, channel, name, results, hideInstallButton });
  const missingInstaller =
    task?.status === "missing_homebrew" || task?.status === "missing_installer";
  const failed =
    !busy &&
    (task?.status === "failed" || task?.status === "not_detected" || missingInstaller);
  const taskMessage =
    task && (active ? task.message : `${policy.resultPrefix}：${task.message}`);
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
  const downloadPercent = active && task?.status === "running" ? task.downloadPercent : null;
  const canCancel = active && task?.cancelable && operation === null;
  const actionLabel =
    operation === "canceling" || task?.status === "canceling"
      ? "正在取消"
      : canCancel
        ? task.action === "update"
          ? "取消更新"
          : "取消安装"
        : busy
          ? policy.busyLabel
          : policy.canStart
            ? policy.installLabel
            : "安装操作已结束";
  const startDisabled = busy || !ready || rechecking || task === undefined || readFailed;
  const actionDisabled = !canCancel && (!policy.canStart || startDisabled);

  useEffect(() => {
    if (outputOpen && active && outputRef.current) {
      outputRef.current.scrollTop = outputRef.current.scrollHeight;
    }
  }, [outputOpen, active, task?.output]);

  useEffect(() => {
    if (!copied) return;
    const timer = window.setTimeout(() => setCopied(false), 1500);
    return () => window.clearTimeout(timer);
  }, [copied]);

  async function copyOutput() {
    if (!task?.output) return;
    try {
      await navigator.clipboard.writeText(task.output);
      setCopied(true);
    } catch {
      // Clipboard may be unavailable in restricted contexts.
    }
  }

  if (
    !policy.canStart &&
    !task &&
    !busy &&
    !readFailed &&
    !policy.showHelpWithoutAction &&
    !focusedAction
  ) {
    return null;
  }

  const showUpdateButton =
    policy.updateLabel &&
    (policy.canUpdate ||
      focusedAction === "update" ||
      operation === "update" ||
      (active && task?.action === "update"));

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
      <div role="status" className={message ? "flex items-center gap-2 wrap-anywhere" : "sr-only"}>
        {message && busy && <Spinner className="shrink-0 motion-reduce:animate-none" aria-hidden />}
        {message}
      </div>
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
      <div className="flex flex-wrap gap-2 empty:hidden">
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
              void (canCancel && task ? cancel(task.id) : startInstall(channel))
            }
          >
            {actionLabel}
          </Button>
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
      {task?.output && (
        <Collapsible open={outputOpen} onOpenChange={setOutputOpen}>
          <div className="flex items-center justify-between gap-2">
            <CollapsibleTrigger render={<Button type="button" variant="ghost" size="sm" />}>
              <ChevronDownIcon
                className={cn("transition-transform", outputOpen && "rotate-180")}
                data-icon="inline-start"
                aria-hidden
              />
              任务输出
            </CollapsibleTrigger>
            {outputOpen && (
              <Button
                type="button"
                variant="ghost"
                size="sm"
                aria-label="复制任务输出"
                onClick={() => void copyOutput()}
              >
                {copied ? (
                  <CheckIcon data-icon="inline-start" aria-hidden />
                ) : (
                  <CopyIcon data-icon="inline-start" aria-hidden />
                )}
                {copied ? "已复制" : "复制"}
              </Button>
            )}
          </div>
          <CollapsibleContent>
            <pre
              ref={outputRef}
              tabIndex={0}
              className="mt-1 max-h-36 overflow-auto rounded-md bg-muted/50 p-2 text-xs whitespace-pre-wrap wrap-anywhere"
            >
              {task.output}
            </pre>
          </CollapsibleContent>
        </Collapsible>
      )}
    </CardFooter>
  );
}
