import { CheckIcon, CopyIcon } from "lucide-react";

import { Button } from "@/components/ui/button";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import { useCopyText } from "@/hooks/use-copy-text";
import { cn, formatPathForDisplay } from "@/lib/utils";

interface TruncatedPathProps {
  path: string;
  className?: string;
  copyable?: boolean;
}

export function TruncatedPath({ path, className, copyable = false }: TruncatedPathProps) {
  const { copied, copy } = useCopyText("复制路径失败");
  const displayPath = formatPathForDisplay(path);

  const code = (
    <Tooltip>
      <TooltipTrigger
        render={
          <code
            className={cn(
              "block min-w-0 truncate whitespace-pre rounded-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring",
              className,
            )}
            tabIndex={0}
          />
        }
      >
        {displayPath}
      </TooltipTrigger>
      <TooltipContent>
        <code className="min-w-0 whitespace-break-spaces wrap-anywhere" aria-hidden="true">
          {displayPath}
        </code>
      </TooltipContent>
    </Tooltip>
  );

  if (!copyable) return code;

  return (
    <div className="flex min-w-0 items-center gap-1">
      {code}
      <Tooltip>
        <TooltipTrigger
          render={
            <Button
              type="button"
              variant="ghost"
              size="icon-xs"
              className="shrink-0"
              aria-label={copied ? "已复制路径" : "复制路径"}
              onClick={() => void copy(path)}
            />
          }
        >
          {copied ? <CheckIcon aria-hidden /> : <CopyIcon aria-hidden />}
        </TooltipTrigger>
        <TooltipContent>{copied ? "已复制" : "复制路径"}</TooltipContent>
      </Tooltip>
    </div>
  );
}
