import { useCallback, useEffect, useRef, useState } from "react";

import { toast } from "@/components/ui/toast";
import { useLatestRequest } from "@/hooks/use-latest-request";
import { getErrorMessage } from "@/lib/utils";
import { EnvironmentService, ShellEnvService, type PathStatus } from "@/mygo";

type PathWriteAction = "add" | "remove";

interface DirSyncEvent {
  status: PathStatus;
  backupPath?: string | null;
  lastAction?: PathWriteAction | null;
}

// Share updated PATH statuses across cards that point to the same directory (e.g. node and npm).
const dirListeners = new Map<string, Set<(event: DirSyncEvent) => void>>();

function subscribeDir(dir: string, listener: (event: DirSyncEvent) => void) {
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

function broadcastDirEvent(
  dir: string,
  event: DirSyncEvent,
  exclude?: (event: DirSyncEvent) => void,
) {
  dirListeners.get(dir)?.forEach((listener) => {
    if (listener !== exclude) listener(event);
  });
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

function buildFallbackExportCommand(dir: string): string | null {
  const trimmed = dir.trim();
  if (!trimmed.startsWith("/") || /[\r\n\0:]/.test(trimmed)) return null;
  if (!/["`$\\']/.test(trimmed)) {
    return `export PATH="${trimmed}:$PATH"`;
  }
  const escaped = trimmed.replace(/'/g, "'\\''");
  return `export PATH='${escaped}':"$PATH"`;
}

async function copyBackupPath(path: string) {
  try {
    await navigator.clipboard.writeText(path);
    toast.add({
      title: "已复制副本路径",
      description: path,
      type: "success",
    });
  } catch (err) {
    toast.add({
      title: "复制副本路径失败",
      description: getErrorMessage(err, "当前环境无法访问剪贴板。"),
      type: "error",
    });
  }
}

export function useShellPath(executablePath: string) {
  const dir = extractOptInPathDir(executablePath);
  const [status, setStatus] = useState<PathStatus | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [saveError, setSaveError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const [saving, setSaving] = useState(false);
  const [backupPath, setBackupPath] = useState<string | null>(null);
  const [lastAction, setLastAction] = useState<PathWriteAction | null>(null);
  const request = useLatestRequest();
  const mountedRef = useRef(true);
  const currentDirRef = useRef(dir);
  const saveTokenRef = useRef(0);
  const selfListenerRef = useRef<((event: DirSyncEvent) => void) | undefined>(undefined);
  currentDirRef.current = dir;

  useEffect(() => {
    mountedRef.current = true;
    return () => {
      mountedRef.current = false;
    };
  }, []);

  const loadStatus = useCallback(
    async (targetDir: string, refreshEnvironment: boolean) => {
      const signal = request.start();
      setLoading(true);
      try {
        if (refreshEnvironment) {
          await EnvironmentService.get.with({ signal })(true).catch(() => undefined);
          if (signal.aborted) return;
        }
        const next = await ShellEnvService.getPathStatus.with({ signal })(targetDir);
        if (signal.aborted) return;
        setStatus(next);
        setError(null);
        setSaveError(null);
        broadcastDirEvent(targetDir, { status: next }, selfListenerRef.current);
      } catch (err) {
        if (signal.aborted) return;
        setError(getErrorMessage(err, "无法读取 Shell PATH 配置状态。"));
      } finally {
        if (!signal.aborted && mountedRef.current) {
          setLoading(false);
        }
      }
    },
    [request],
  );

  useEffect(() => {
    saveTokenRef.current += 1;
    setStatus(null);
    setError(null);
    setSaveError(null);
    setBackupPath(null);
    setLastAction(null);
    setLoading(false);
    setSaving(false);

    if (!dir) {
      request.abort();
      return;
    }

    const listener = (event: DirSyncEvent) => {
      request.abort();
      setStatus(event.status);
      setError(null);
      setSaveError(null);
      setLoading(false);
      if (event.backupPath !== undefined) {
        setBackupPath(event.backupPath);
      }
      if (event.lastAction !== undefined) {
        setLastAction(event.lastAction);
      }
    };
    selfListenerRef.current = listener;
    const unsubscribe = subscribeDir(dir, listener);

    void loadStatus(dir, false);

    return () => {
      selfListenerRef.current = undefined;
      unsubscribe();
      request.abort();
    };
  }, [dir, loadStatus, request]);

  const retry = useCallback(() => {
    if (!dir || loading || saving) return;
    void loadStatus(dir, true);
  }, [dir, loadStatus, loading, saving]);

  const toggleProfilePath = useCallback(async () => {
    if (!dir || !status || saving) return;
    const targetDir = dir;
    const adding = !status.managed;
    const action: PathWriteAction = adding ? "add" : "remove";
    const token = ++saveTokenRef.current;
    request.abort();
    setLoading(false);
    setSaveError(null);
    setSaving(true);
    try {
      const next = adding
        ? await ShellEnvService.addPath(targetDir)
        : await ShellEnvService.removePath(targetDir);
      const nextBackupPath = next.backupPath || null;
      broadcastDirEvent(
        targetDir,
        { status: next, backupPath: nextBackupPath, lastAction: action },
        selfListenerRef.current,
      );
      if (mountedRef.current && currentDirRef.current === targetDir) {
        setStatus(next);
        setError(null);
        setSaveError(null);
        setBackupPath(nextBackupPath);
        setLastAction(action);
      }
      const baseDescription = adding
        ? "重新打开终端后生效。"
        : "Devbox 管理的 PATH 条目已移除。";
      toast.add({
        title: adding ? `已写入 ${next.profilePath}` : `已从 ${next.profilePath} 移除`,
        description: nextBackupPath
          ? `${baseDescription}原配置已备份至 ${nextBackupPath}`
          : baseDescription,
        type: "success",
        ...(nextBackupPath
          ? {
              actionProps: {
                children: "复制副本路径",
                onClick: () => {
                  void copyBackupPath(nextBackupPath);
                },
              },
            }
          : {}),
      });
    } catch (err) {
      const title = adding ? `写入 ${status.profilePath} 失败` : `从 ${status.profilePath} 移除失败`;
      const description = getErrorMessage(err, title);
      if (mountedRef.current && currentDirRef.current === targetDir) {
        setSaveError(description);
      }
      toast.add({ title, description, type: "error" });
    } finally {
      if (mountedRef.current && saveTokenRef.current === token) {
        setSaving(false);
      }
    }
  }, [dir, request, saving, status]);

  const needsAction = Boolean(
    status && status.supported && ((!status.inProcessPath && !status.inProfile) || status.managed),
  );
  const exportCommand = status?.exportCommand || (dir ? buildFallbackExportCommand(dir) : null);
  const visible = Boolean(dir && (error || saveError || needsAction || backupPath));

  return {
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
  };
}
