import { ArrowDownToLineIcon, CheckIcon, CopyIcon } from "lucide-react";
import { useEffect, useRef, useState } from "react";

import { Button } from "@/components/ui/button";
import { useCopyText } from "@/hooks/use-copy-text";

interface ToolInstallOutputProps {
  output: string;
  active: boolean;
  taskId?: number;
}

export function ToolInstallOutput({
  output,
  active,
  taskId,
}: ToolInstallOutputProps) {
  const [atBottom, setAtBottom] = useState(true);
  const { copied, copy } = useCopyText("复制任务输出失败");
  const outputRef = useRef<HTMLPreElement>(null);
  const stickToBottomRef = useRef(true);
  const lastTaskIdRef = useRef<number | undefined>(taskId);

  useEffect(() => {
    if (taskId !== lastTaskIdRef.current) {
      lastTaskIdRef.current = taskId;
      stickToBottomRef.current = true;
      setAtBottom(true);
    }
  }, [taskId]);

  useEffect(() => {
    if (stickToBottomRef.current && outputRef.current) {
      outputRef.current.scrollTop = outputRef.current.scrollHeight;
    }
  }, [active, output, taskId]);

  function handleScroll() {
    const el = outputRef.current;
    if (!el) return;
    const nearBottom = el.scrollHeight - el.scrollTop - el.clientHeight <= 16;
    stickToBottomRef.current = nearBottom;
    setAtBottom(nearBottom);
  }

  function scrollToBottom() {
    const el = outputRef.current;
    if (!el) return;
    stickToBottomRef.current = true;
    setAtBottom(true);
    el.scrollTop = el.scrollHeight;
  }

  const hasOutput = Boolean(output);

  return (
    <div className="flex flex-col gap-1.5">
      <div className="flex items-center justify-between gap-2">
        <span className="text-xs font-medium text-muted-foreground">任务输出</span>
        <div className="flex items-center gap-1">
          {hasOutput && !atBottom && (
            <Button
              type="button"
              variant="ghost"
              size="xs"
              onClick={scrollToBottom}
            >
              <ArrowDownToLineIcon data-icon="inline-start" aria-hidden />
              回到底部
            </Button>
          )}
          <Button
            type="button"
            variant="ghost"
            size="xs"
            disabled={!hasOutput}
            focusableWhenDisabled
            aria-label={copied ? "已复制任务输出" : "复制任务输出"}
            onClick={() => void copy(output)}
          >
            {copied ? (
              <CheckIcon data-icon="inline-start" aria-hidden />
            ) : (
              <CopyIcon data-icon="inline-start" aria-hidden />
            )}
            {copied ? "已复制" : "复制"}
          </Button>
        </div>
      </div>
      <pre
        ref={outputRef}
        tabIndex={0}
        aria-label="任务输出"
        onScroll={handleScroll}
        className="h-48 overflow-auto rounded-lg border bg-muted/50 p-2.5 font-mono text-xs leading-relaxed whitespace-pre-wrap wrap-anywhere focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
      >
        {hasOutput ? (
          output
        ) : (
          <span className="text-muted-foreground">{active ? "等待输出…" : "暂无输出"}</span>
        )}
      </pre>
    </div>
  );
}
