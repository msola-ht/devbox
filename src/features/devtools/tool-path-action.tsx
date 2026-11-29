import { CheckIcon, CopyIcon, TerminalIcon, Trash2Icon } from "lucide-react";
import { useEffect, useRef, useState } from "react";

import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";
import { toast } from "@/components/ui/toast";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import { useLatestRequest } from "@/hooks/use-latest-request";
import { getErrorMessage } from "@/lib/utils";
import { ShellEnvService, type PathStatus } from "@/mygo";

// Share updated PATH statuses across cards that point to the same directory (e.g. node and npm).
const dirListeners = new Map<string, Set<(status: PathStatus) => void>>();

function subscribeDir(dir: string, listener: (status: PathStatus) => void) {
  let set = dirListeners.get(dir);
  if (!set) {
    set = new Set();
    dirListeners.set(dir, set);
  }
  set.add(listener);
  return () => {
    set.delete(listener);
    if (set.size === 0) dirListeners.delete(dir);
  };
}

function broadcastDirStatus(dir: string, status: PathStatus) {
  dirListeners.get(dir)?.forEach((listener) => listener(status));
}

function extractOptInPathDir(executablePath: string): string | null {
  if (!executablePath.startsWith("/")) return null;
  const slash = executablePath.lastIndexOf("/");
  if (slash <= 0) return null;
  const dir = executablePath.slice(0, slash);
  // Only prompt for directories commonly absent from default interactive shells:
  // Homebrew keg-only formulas (*/opt/*/bin) and user-local bin (*/.local/bin).
  if (dir.endsWith("/.local/bin") || /\/opt\/[^/]+\/bin$/.test(dir)) {
    return dir;
  }
  return null;
}

export function ToolPathAction({ executablePath }: { executablePath: string }) {
  const dir = extractOptInPathDir(executablePath);
  const [status, setStatus] = useState<PathStatus | null>(null);
  const [saving, setSaving] = useState(false);
  const [copied, setCopied] = useState(false);
  const request = useLatestRequest();
  const mountedRef = useRef(true);
  const currentDirRef = useRef(dir);
  currentDirRef.current = dir;

  useEffect(() => {
    mountedRef.current = true;
    return () => {
      mountedRef.current = false;
    };
  }, []);

  useEffect(() => {
    if (!dir) {
      request.abort();
      setStatus(null);
      return;
    }
    const unsubscribe = subscribeDir(dir, (next) => {
      request.abort();
      setStatus(next);
    });
    const signal = request.start();
    void ShellEnvService.getPathStatus
      .with({ signal })(dir)
      .then((next) => {
        if (!signal.aborted) setStatus(next);
      })
      .catch(() => {
        if (!signal.aborted) setStatus(null);
      });
    return () => {
      unsubscribe();
      request.abort();
    };
  }, [dir, request]);

  useEffect(() => {
    if (!copied) return;
    const timer = window.setTimeout(() => setCopied(false), 1500);
    return () => window.clearTimeout(timer);
  }, [copied]);

  if (!dir || !status || !status.supported) return null;
  if ((status.inProcessPath || status.inProfile) && !status.managed) return null;

  async function toggleProfilePath() {
    if (!dir || !status || saving) return;
    const targetDir = dir;
    const adding = !status.managed;
    request.abort();
    setSaving(true);
    try {
      const next = adding
        ? await ShellEnvService.addPath(targetDir)
        : await ShellEnvService.removePath(targetDir);
      broadcastDirStatus(targetDir, next);
      if (mountedRef.current && currentDirRef.current === targetDir) {
        setStatus(next);
      }
      toast.add({
        title: adding ? `已写入 ${next.profilePath}` : `已从 ${next.profilePath} 移除`,
        description: adding ? "重新打开终端后生效。" : "Devbox 管理的 PATH 条目已移除。",
        type: "success",
      });
    } catch (err) {
      const title = adding ? `写入 ${status.profilePath} 失败` : `从 ${status.profilePath} 移除失败`;
      toast.add({ title, description: getErrorMessage(err, title), type: "error" });
    } finally {
      if (mountedRef.current) setSaving(false);
    }
  }

  async function copyCommand() {
    if (!status?.exportCommand) return;
    try {
      await navigator.clipboard.writeText(status.exportCommand);
      setCopied(true);
    } catch (err) {
      toast.add({
        title: "复制命令失败",
        description: getErrorMessage(err, "当前环境无法访问剪贴板。"),
        type: "error",
      });
    }
  }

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
          onClick={() => void copyCommand()}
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
