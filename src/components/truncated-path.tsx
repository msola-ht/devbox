import { CheckIcon, CopyIcon } from "lucide-react";
import { useLayoutEffect, useRef, useState } from "react";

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
  const singleLinePath = displayPath.replace(/\r?\n/g, " ");
  const codeRef = useRef<HTMLElement | null>(null);
  const [truncated, setTruncated] = useState(false);

  useLayoutEffect(() => {
    const element = codeRef.current;
    if (!element) return;

    const measure = () => {
      setTruncated(element.scrollWidth > element.clientWidth + 1);
    };

    measure();
    if (typeof ResizeObserver === "undefined") return;

    const observer = new ResizeObserver(measure);
    observer.observe(element);
    return () => observer.disconnect();
  }, [singleLinePath]);

  const codeClassName = cn(
    "block min-w-0 truncate whitespace-pre rounded-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring",
    className,
  );

  const code = (
    <Tooltip disabled={!truncated}>
      <TooltipTrigger
        render={
          <code
            ref={codeRef}
            className={codeClassName}
            tabIndex={truncated ? 0 : undefined}
          />
        }
      >
        {singleLinePath}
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
              className="relative shrink-0 after:absolute after:-inset-1.5 after:content-['']"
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
