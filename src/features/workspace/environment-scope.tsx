import { isMyGo } from "mygo-runtime";
import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from "react";

import { toast } from "@/components/ui/toast";
import { useLatestRequest } from "@/hooks/use-latest-request";
import { getStoredValue, setStoredValue } from "@/lib/storage";
import { getErrorMessage } from "@/lib/utils";
import { ProjectDialog } from "@/mygo";

const directoryStorageKey = "devbox:tool-project";
const modeStorageKey = "devbox:env-scope-mode";
const recentStorageKey = "devbox:recent-projects";
const maxRecentDirectories = 5;

export type ScopeMode = "global" | "project";
export type DirectoryOperation = "selecting" | "applying" | "opening";

export interface SelectDirectoryOptions {
  activateProject?: boolean;
  notifyOnError?: boolean;
}

export interface SwitchToProjectOptions {
  notifyOnError?: boolean;
}

export interface EnvironmentScopeValue {
  mode: ScopeMode;
  /** 已保存的工作目录路径（不论当前是否处于 project 模式） */
  directory: string;
  /** 当前生效的项目目录：global 模式为空字符串，project 模式为 directory */
  activeProject: string;
  /** 最近确认过的项目目录列表（最多 5 条） */
  recentDirectories: readonly string[];
  defaultPath: string;
  initializing: boolean;
  initialError: string;
  defaultPathError: string;
  operation: DirectoryOperation | null;
  error: string;
  busy: boolean;
  switchToGlobal: () => void;
  switchToProject: (path?: string, options?: SwitchToProjectOptions) => Promise<boolean>;
  selectDirectory: (options?: SelectDirectoryOptions) => Promise<boolean>;
  restoreDefault: () => Promise<boolean>;
  openDirectory: (options?: { notifyOnError?: boolean }) => Promise<boolean>;
  retryInit: () => Promise<void>;
  retryDefaultPath: () => Promise<void>;
}

const EnvironmentScopeContext = createContext<EnvironmentScopeValue | null>(null);

function readStoredMode(hasDirectory: boolean): ScopeMode {
  if (!hasDirectory) return "global";
  return getStoredValue(modeStorageKey) === "project" ? "project" : "global";
}

function readStoredRecents(currentDirectory: string): string[] {
  const raw = getStoredValue(recentStorageKey);
  const parsed: string[] = [];
  if (raw) {
    try {
      const list: unknown = JSON.parse(raw);
      if (Array.isArray(list)) {
        for (const item of list) {
          if (typeof item === "string" && item.trim() && !parsed.includes(item)) {
            parsed.push(item);
          }
        }
      }
    } catch {
      // Ignore malformed stored history.
    }
  }
  if (currentDirectory && !parsed.includes(currentDirectory)) {
    parsed.unshift(currentDirectory);
  }
  return parsed.slice(0, maxRecentDirectories);
}

function mergeRecentDirectories(current: readonly string[], nextPath: string): string[] {
  const trimmed = nextPath.trim();
  if (!trimmed) return [...current];
  const merged = [trimmed, ...current.filter((item) => item !== trimmed)].slice(
    0,
    maxRecentDirectories,
  );
  setStoredValue(recentStorageKey, JSON.stringify(merged));
  return merged;
}

export function getDirectoryDisplayName(path: string): string {
  const normalized = path.replace(/[\\/]+$/, "");
  if (!normalized) return path;
  const parts = normalized.split(/[\\/]/);
  return parts[parts.length - 1] || normalized;
}

export function EnvironmentScopeProvider({ children }: { children: ReactNode }) {
  const initialDirectory = getStoredValue(directoryStorageKey) ?? "";
  const [directory, setDirectory] = useState(initialDirectory);
  const [mode, setMode] = useState<ScopeMode>(() => readStoredMode(Boolean(initialDirectory)));
  const [recentDirectories, setRecentDirectories] = useState<string[]>(() =>
    readStoredRecents(initialDirectory),
  );
  const [initializing, setInitializing] = useState(() => isMyGo() && !initialDirectory);
  const [initialError, setInitialError] = useState("");
  const [defaultPath, setDefaultPath] = useState("");
  const [defaultPathError, setDefaultPathError] = useState("");
  const [operation, setOperation] = useState<DirectoryOperation | null>(null);
  const [error, setError] = useState("");

  const directoryRequest = useLatestRequest();
  const defaultPathRequest = useLatestRequest();
  const mounted = useRef(true);
  const busy = initializing || operation !== null;

  useEffect(() => {
    mounted.current = true;
    return () => {
      mounted.current = false;
    };
  }, []);

  const persistDirectory = useCallback((path: string) => {
    setStoredValue(directoryStorageKey, path);
    setDirectory(path);
    setRecentDirectories((current) => mergeRecentDirectories(current, path));
  }, []);

  const persistMode = useCallback((nextMode: ScopeMode) => {
    setStoredValue(modeStorageKey, nextMode);
    setMode(nextMode);
  }, []);

  const runInitDefaultDirectory = useCallback(async () => {
    if (!isMyGo()) return;
    const signal = directoryRequest.start();
    setInitializing(true);
    setInitialError("");
    try {
      const path = await ProjectDialog.createDefaultDirectory.with({ signal })();
      if (signal.aborted) return;
      persistDirectory(path);
      setDefaultPath(path);
      setDefaultPathError("");
    } catch (err) {
      if (!signal.aborted) {
        setInitialError(getErrorMessage(err, "无法准备默认工作目录。"));
      }
    } finally {
      if (!signal.aborted) setInitializing(false);
    }
  }, [directoryRequest.start, persistDirectory]);

  const retryInit = useCallback(async () => {
    if (busy) return;
    await runInitDefaultDirectory();
  }, [busy, runInitDefaultDirectory]);

  const readDefaultPath = useCallback(async () => {
    if (!isMyGo()) return;
    const signal = defaultPathRequest.start();
    setDefaultPathError("");
    try {
      const path = await ProjectDialog.defaultDirectory.with({ signal })();
      if (!signal.aborted) setDefaultPath(path);
    } catch {
      if (!signal.aborted) setDefaultPathError("无法读取默认目录位置。");
    }
  }, [defaultPathRequest.start]);

  useEffect(() => {
    if (!isMyGo()) return;
    const stored = getStoredValue(directoryStorageKey);
    if (!stored) {
      void runInitDefaultDirectory();
      return;
    }

    void readDefaultPath();

    // Verify restored project directory on startup so deleted folders fall back cleanly.
    if (readStoredMode(true) === "project") {
      const signal = directoryRequest.start();
      void ProjectDialog.validateDirectory
        .with({ signal })(stored)
        .catch(() => {
          if (signal.aborted) return;
          persistMode("global");
          toast.add({
            title: "已切回全局环境",
            description: "上次使用的指定目录已不可用。",
            type: "warning",
          });
        });
    }
  }, [directoryRequest.start, persistMode, readDefaultPath, runInitDefaultDirectory]);

  const switchToGlobal = useCallback(() => {
    directoryRequest.abort();
    setInitializing(false);
    setOperation(null);
    setError("");
    persistMode("global");
  }, [directoryRequest.abort, persistMode]);

  const selectDirectory = useCallback(
    async (options?: SelectDirectoryOptions): Promise<boolean> => {
      if (busy || !isMyGo()) return false;
      setOperation("selecting");
      if (!options?.notifyOnError) setError("");
      let signal: AbortSignal | null = null;
      try {
        const path = await ProjectDialog.selectDirectory();
        if (!mounted.current || !path) return false;
        signal = directoryRequest.start();
        setOperation("applying");
        await ProjectDialog.validateDirectory.with({ signal })(path);
        if (signal.aborted) return false;
        persistDirectory(path);
        if (options?.activateProject) persistMode("project");
        setError("");
        setInitialError("");
        return true;
      } catch (err) {
        if (mounted.current && !signal?.aborted) {
          const message = getErrorMessage(err, "无法选择或验证工作目录。");
          if (options?.notifyOnError) {
            toast.add({ title: "切换项目目录失败", description: message, type: "error" });
          } else {
            setError(message);
          }
        }
        return false;
      } finally {
        if (mounted.current && !signal?.aborted) setOperation(null);
      }
    },
    [busy, directoryRequest.start, persistDirectory, persistMode],
  );

  const switchToProject = useCallback(
    async (path?: string, options?: SwitchToProjectOptions): Promise<boolean> => {
      if (busy) return false;
      const target = path?.trim() || directory;
      if (!target) {
        return selectDirectory({
          activateProject: true,
          notifyOnError: options?.notifyOnError,
        });
      }

      if (!isMyGo()) {
        persistDirectory(target);
        persistMode("project");
        return true;
      }

      const signal = directoryRequest.start();
      setOperation("applying");
      if (!options?.notifyOnError) setError("");
      try {
        await ProjectDialog.validateDirectory.with({ signal })(target);
        if (signal.aborted) return false;
        persistDirectory(target);
        persistMode("project");
        setError("");
        setInitialError("");
        return true;
      } catch (err) {
        if (!signal.aborted) {
          const message = getErrorMessage(err, "所选目录不可用，请重新选择。");
          if (options?.notifyOnError) {
            toast.add({ title: "切换项目目录失败", description: message, type: "error" });
          } else {
            setError(message);
          }
        }
        return false;
      } finally {
        if (!signal.aborted) setOperation(null);
      }
    },
    [busy, directory, directoryRequest.start, persistDirectory, persistMode, selectDirectory],
  );

  const restoreDefault = useCallback(async (): Promise<boolean> => {
    if (busy || !isMyGo()) return false;
    const signal = directoryRequest.start();
    setOperation("applying");
    setError("");
    try {
      const path = await ProjectDialog.createDefaultDirectory.with({ signal })();
      if (signal.aborted) return false;
      persistDirectory(path);
      setDefaultPath(path);
      setInitialError("");
      setDefaultPathError("");
      return true;
    } catch (err) {
      if (!signal.aborted) {
        setError(getErrorMessage(err, "无法恢复默认工作目录。"));
      }
      return false;
    } finally {
      if (!signal.aborted) setOperation(null);
    }
  }, [busy, directoryRequest.start, persistDirectory]);

  const openDirectory = useCallback(
    async (options?: { notifyOnError?: boolean }): Promise<boolean> => {
      if (busy || !isMyGo()) return false;
      const signal = directoryRequest.start();
      setOperation("opening");
      if (!options?.notifyOnError) setError("");
      try {
        if (directory) {
          await ProjectDialog.openDirectory.with({ signal })(directory);
        } else {
          const path = await ProjectDialog.openDefaultDirectory.with({ signal })();
          if (signal.aborted) return false;
          persistDirectory(path);
          setDefaultPath(path);
          setInitialError("");
          setDefaultPathError("");
        }
        setError("");
        return true;
      } catch (err) {
        if (!signal.aborted) {
          const message = getErrorMessage(err, "无法打开工作目录。");
          if (options?.notifyOnError) {
            toast.add({ title: "打开目录失败", description: message, type: "error" });
          } else {
            setError(message);
          }
        }
        return false;
      } finally {
        if (!signal.aborted) setOperation(null);
      }
    },
    [busy, directory, directoryRequest.start, persistDirectory],
  );

  const activeProject = mode === "project" ? directory : "";

  const value = useMemo<EnvironmentScopeValue>(
    () => ({
      mode,
      directory,
      activeProject,
      recentDirectories,
      defaultPath,
      initializing,
      initialError,
      defaultPathError,
      operation,
      error,
      busy,
      switchToGlobal,
      switchToProject,
      selectDirectory,
      restoreDefault,
      openDirectory,
      retryInit,
      retryDefaultPath: readDefaultPath,
    }),
    [
      mode,
      directory,
      activeProject,
      recentDirectories,
      defaultPath,
      initializing,
      initialError,
      defaultPathError,
      operation,
      error,
      busy,
      switchToGlobal,
      switchToProject,
      selectDirectory,
      restoreDefault,
      openDirectory,
      retryInit,
      readDefaultPath,
    ],
  );

  return (
    <EnvironmentScopeContext.Provider value={value}>
      {children}
    </EnvironmentScopeContext.Provider>
  );
}

export function useEnvironmentScope(): EnvironmentScopeValue {
  const value = useContext(EnvironmentScopeContext);
  if (!value) {
    throw new Error("useEnvironmentScope must be used within EnvironmentScopeProvider");
  }
  return value;
}
