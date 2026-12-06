import {
  AlertCircleIcon,
  CheckIcon,
  CopyIcon,
  RefreshCwIcon,
  TerminalIcon,
  Trash2Icon,
} from "lucide-react";

import { TruncatedPath } from "@/components/truncated-path";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { CardFooter } from "@/components/ui/card";
import { Spinner } from "@/components/ui/spinner";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import { useCopyText } from "@/hooks/use-copy-text";

import { useShellPath } from "./use-shell-path";

export function ToolPathAction({ executablePath }: { executablePath: string }) {
  const {
    visible,
    status,
    needsAction,
    error,
    saveError,
    loading,
    saving,
    exportCommand,
    backupPath,
    lastAction,
    retry,
    toggleProfilePath,
  } = useShellPath(executablePath);
  const { copied, copy } = useCopyText("复制命令失败");

  if (!visible) return null;

  const showProfileToggle = Boolean(!error && status && needsAction);
  const showCopyCommand = Boolean(exportCommand && (error || saveError || needsAction));
  const showActions = Boolean(error || showProfileToggle || showCopyCommand);
  const showRemovedNotice = Boolean(
    !error && !needsAction && backupPath && status && lastAction === "remove" && !status.managed,
  );
  const alertMessage = error ?? saveError;

  const actionLabel = saving
    ? status?.managed
      ? "正在移除…"
      : "正在写入…"
    : status?.managed
      ? "移除配置"
      : "写入配置";

  return (
    <CardFooter className="min-w-0 flex-col items-stretch gap-2">
      {alertMessage && (
        <Alert variant="destructive">
          <AlertCircleIcon aria-hidden />
          <AlertDescription className="wrap-anywhere select-text">{alertMessage}</AlertDescription>
        </Alert>
      )}
      {!error && status && needsAction ? (
        <p className="text-xs text-muted-foreground wrap-anywhere">
          {status.managed
            ? status.inProcessPath
              ? `已由 Devbox 写入 ${status.profilePath}。`
              : `已由 Devbox 写入 ${status.profilePath}，新开终端生效。`
            : `终端可能尚未识别此目录，可写入 ${status.profilePath} 或复制命令。`}
        </p>
      ) : showRemovedNotice && status ? (
        <p className="text-xs text-muted-foreground wrap-anywhere">
          已从 {status.profilePath} 移除 Devbox 管理的 PATH 条目。
        </p>
      ) : null}

      {backupPath && (
        <div className="flex min-w-0 items-center gap-1.5 text-xs text-muted-foreground">
          <span className="shrink-0">恢复副本</span>
          <TruncatedPath path={backupPath} copyable />
        </div>
      )}

      {showActions && (
        <div className="flex flex-wrap gap-2">
          {error && (
            <Button
              type="button"
              size="sm"
              variant="outline"
              disabled={loading || saving}
              focusableWhenDisabled
              onClick={retry}
            >
              {loading ? (
                <Spinner data-icon="inline-start" aria-hidden />
              ) : (
                <RefreshCwIcon data-icon="inline-start" aria-hidden />
              )}
              {loading ? "重试中…" : "重试"}
            </Button>
          )}
          {showProfileToggle && status && (
            <Tooltip>
              <TooltipTrigger
                render={
                  <Button
                    type="button"
                    size="sm"
                    variant={status.managed ? "outline" : "secondary"}
                    disabled={saving}
                    focusableWhenDisabled
                    onClick={() => void toggleProfilePath()}
                  />
                }
              >
                {saving ? (
                  <Spinner data-icon="inline-start" aria-hidden />
                ) : status.managed ? (
                  <Trash2Icon data-icon="inline-start" aria-hidden />
                ) : (
                  <TerminalIcon data-icon="inline-start" aria-hidden />
                )}
                {actionLabel}
              </TooltipTrigger>
              <TooltipContent className="max-w-sm wrap-anywhere">
                {status.managed ? (
                  <span>从 {status.profilePath} 移除 Devbox 标记块中的 PATH 条目</span>
                ) : (
                  <div className="flex flex-col gap-1">
                    <span>将以 Devbox 标记块追加到 {status.profilePath}：</span>
                    {exportCommand && <code>{exportCommand}</code>}
                  </div>
                )}
              </TooltipContent>
            </Tooltip>
          )}
          {showCopyCommand && exportCommand && (
            <Tooltip>
              <TooltipTrigger
                render={
                  <Button
                    type="button"
                    size="sm"
                    variant="ghost"
                    onClick={() => void copy(exportCommand)}
                  />
                }
              >
                {copied ? (
                  <CheckIcon data-icon="inline-start" aria-hidden />
                ) : (
                  <CopyIcon data-icon="inline-start" aria-hidden />
                )}
                {copied ? "已复制" : "复制命令"}
              </TooltipTrigger>
              <TooltipContent className="max-w-sm wrap-anywhere">
                <code>{exportCommand}</code>
              </TooltipContent>
            </Tooltip>
          )}
        </div>
      )}
    </CardFooter>
  );
}
