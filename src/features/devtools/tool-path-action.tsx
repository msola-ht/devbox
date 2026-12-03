import { CheckIcon, CopyIcon, TerminalIcon, Trash2Icon } from "lucide-react";

import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import { useCopyText } from "@/hooks/use-copy-text";

import { useShellPath } from "./use-shell-path";

export function ToolPathAction({ executablePath }: { executablePath: string }) {
  const { status, saving, toggleProfilePath } = useShellPath(executablePath);
  const { copied, copy } = useCopyText("复制命令失败");

  if (!status) return null;

  return (
    <div className="flex min-w-0 flex-col gap-2 border-t px-4 pt-3">
      <p className="text-xs text-muted-foreground wrap-anywhere">
        {status.managed
          ? status.inProcessPath
            ? `已由 Devbox 写入 ${status.profilePath}。`
            : `已由 Devbox 写入 ${status.profilePath}，新开终端生效。`
          : `终端可能尚未识别此目录，可写入 ${status.profilePath} 或复制命令。`}
      </p>
      <div className="flex flex-wrap gap-2">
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
              >
                {saving ? (
                  <Spinner data-icon="inline-start" aria-hidden />
                ) : status.managed ? (
                  <Trash2Icon data-icon="inline-start" aria-hidden />
                ) : (
                  <TerminalIcon data-icon="inline-start" aria-hidden />
                )}
                {status.managed ? `从 ${status.profilePath} 移除` : `写入 ${status.profilePath}`}
              </Button>
            }
          />
          <TooltipContent className="max-w-sm wrap-anywhere">
            {status.managed ? (
              <span>移除 Devbox 标记块中的 PATH 条目</span>
            ) : (
              <div className="flex flex-col gap-1">
                <span>将以 Devbox 标记块追加到 {status.profilePath}：</span>
                <code>{status.exportCommand}</code>
              </div>
            )}
          </TooltipContent>
        </Tooltip>
        <Button
          type="button"
          size="sm"
          variant="ghost"
          onClick={() => void copy(status.exportCommand)}
        >
          {copied ? (
            <CheckIcon data-icon="inline-start" aria-hidden />
          ) : (
            <CopyIcon data-icon="inline-start" aria-hidden />
          )}
          {copied ? "已复制" : "复制命令"}
        </Button>
      </div>
    </div>
  );
}
