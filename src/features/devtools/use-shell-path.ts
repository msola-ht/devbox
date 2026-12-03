import { useCallback, useEffect, useRef, useState } from "react";

import { toast } from "@/components/ui/toast";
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

export function useShellPath(executablePath: string) {
  const dir = extractOptInPathDir(executablePath);
  const [status, setStatus] = useState<PathStatus | null>(null);
  const [saving, setSaving] = useState(false);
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

  const toggleProfilePath = useCallback(async () => {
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
  }, [dir, request, saving, status]);

  const visible = Boolean(
    dir && status && status.supported && (!status.inProcessPath && !status.inProfile || status.managed),
  );

  return { status: visible ? status : null, saving, toggleProfilePath };
}
