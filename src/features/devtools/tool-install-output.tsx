import { CheckIcon, ChevronDownIcon, CopyIcon } from "lucide-react";
import { useEffect, useRef, useState } from "react";

import { Button } from "@/components/ui/button";
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from "@/components/ui/collapsible";
import { useCopyText } from "@/hooks/use-copy-text";
import { cn } from "@/lib/utils";

interface ToolInstallOutputProps {
  output: string;
  active: boolean;
  autoExpandOnFailure?: boolean;
  taskId?: number;
}

export function ToolInstallOutput({
  output,
  active,
  autoExpandOnFailure = false,
  taskId,
}: ToolInstallOutputProps) {
  const [open, setOpen] = useState(autoExpandOnFailure);
  const { copied, copy } = useCopyText("复制任务输出失败");
  const outputRef = useRef<HTMLPreElement>(null);
  const stickToBottomRef = useRef(true);
  const autoExpandedTaskRef = useRef<number | undefined>(undefined);

  useEffect(() => {
    if (autoExpandOnFailure && taskId !== undefined && autoExpandedTaskRef.current !== taskId) {
      autoExpandedTaskRef.current = taskId;
      stickToBottomRef.current = true;
      setOpen(true);
    }
  }, [autoExpandOnFailure, taskId]);

  useEffect(() => {
    if (open && active && stickToBottomRef.current && outputRef.current) {
      outputRef.current.scrollTop = outputRef.current.scrollHeight;
    }
  }, [open, active, output]);

  function handleOpenChange(nextOpen: boolean) {
    if (nextOpen) stickToBottomRef.current = true;
    setOpen(nextOpen);
  }

  function handleScroll() {
    const el = outputRef.current;
    if (!el) return;
    stickToBottomRef.current = el.scrollHeight - el.scrollTop - el.clientHeight <= 16;
  }

  return (
    <Collapsible open={open} onOpenChange={handleOpenChange}>
      <div className="flex items-center justify-between gap-2">
        <CollapsibleTrigger render={<Button type="button" variant="ghost" size="sm" />}>
          <ChevronDownIcon
            className={cn("transition-transform", open && "rotate-180")}
            data-icon="inline-start"
            aria-hidden
          />
          任务输出
        </CollapsibleTrigger>
        {open && (
          <Button
            type="button"
            variant="ghost"
            size="sm"
            aria-label="复制任务输出"
            onClick={() => void copy(output)}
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
          onScroll={handleScroll}
          className="mt-1 max-h-36 overflow-auto rounded-md bg-muted/50 p-2 text-xs whitespace-pre-wrap wrap-anywhere"
        >
          {output}
        </pre>
      </CollapsibleContent>
    </Collapsible>
  );
}
