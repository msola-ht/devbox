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

export interface EnvironmentScopeValue {
  mode: ScopeMode;
  /** 最近确认过的指定目录（即使切回全局也会保留，方便一键切回） */
  directory: string;
  /** 当前生效的指定目录：全局模式为空字符串，指定目录模式为 directory */
  activeProject: string;
  /** 最近确认过的指定目录列表（最多 5 条） */
  recentDirectories: readonly string[];
  operation: DirectoryOperation | null;
  busy: boolean;
  switchToGlobal: () => void;
  switchToProject: (path?: string) => Promise<boolean>;
  selectDirectory: () => Promise<boolean>;
  openDirectory: () => Promise<boolean>;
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
  const [operation, setOperation] = useState<DirectoryOperation | null>(null);

  const directoryRequest = useLatestRequest();
  const mounted = useRef(true);
  const generationRef = useRef(0);
  const busy = operation !== null;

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

  // Verify restored project directory on startup so deleted folders fall back cleanly.
  useEffect(() => {
    if (!isMyGo()) return;
    const stored = getStoredValue(directoryStorageKey);
    if (!stored || readStoredMode(true) !== "project") return;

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
  }, [directoryRequest.start, persistMode]);

  const switchToGlobal = useCallback(() => {
    generationRef.current += 1;
    directoryRequest.abort();
    setOperation(null);
    persistMode("global");
  }, [directoryRequest.abort, persistMode]);

  const selectDirectory = useCallback(async (): Promise<boolean> => {
    if (busy || !isMyGo()) return false;
    const gen = ++generationRef.current;
    setOperation("selecting");
    let signal: AbortSignal | null = null;
    try {
      const path = await ProjectDialog.selectDirectory();
      if (!mounted.current || gen !== generationRef.current || !path) return false;
      signal = directoryRequest.start();
      setOperation("applying");
      await ProjectDialog.validateDirectory.with({ signal })(path);
      if (signal.aborted || gen !== generationRef.current) return false;
      persistDirectory(path);
      persistMode("project");
      return true;
    } catch (err) {
      if (mounted.current && gen === generationRef.current && !signal?.aborted) {
        toast.add({
          title: "切换指定目录失败",
          description: getErrorMessage(err, "无法选择或验证指定目录。"),
          type: "error",
        });
      }
      return false;
    } finally {
      if (mounted.current && gen === generationRef.current && !signal?.aborted) {
        setOperation(null);
      }
    }
  }, [busy, directoryRequest.start, persistDirectory, persistMode]);

  const switchToProject = useCallback(
    async (path?: string): Promise<boolean> => {
      if (busy) return false;
      const target = path?.trim() || directory;
      if (!target) {
        return selectDirectory();
      }

      if (!isMyGo()) {
        persistDirectory(target);
        persistMode("project");
        return true;
      }

      const signal = directoryRequest.start();
      setOperation("applying");
      try {
        await ProjectDialog.validateDirectory.with({ signal })(target);
        if (signal.aborted) return false;
        persistDirectory(target);
        persistMode("project");
        return true;
      } catch (err) {
        if (!signal.aborted) {
          toast.add({
            title: "切换指定目录失败",
            description: getErrorMessage(err, "所选目录不可用，请重新选择。"),
            type: "error",
          });
        }
        return false;
      } finally {
        if (!signal.aborted) setOperation(null);
      }
    },
    [busy, directory, directoryRequest.start, persistDirectory, persistMode, selectDirectory],
  );

  const openDirectory = useCallback(async (): Promise<boolean> => {
    if (busy || !isMyGo() || !directory) return false;
    const signal = directoryRequest.start();
    setOperation("opening");
    try {
      await ProjectDialog.openDirectory.with({ signal })(directory);
      return true;
    } catch (err) {
      if (!signal.aborted) {
        toast.add({
          title: "打开目录失败",
          description: getErrorMessage(err, "无法打开指定目录。"),
          type: "error",
        });
      }
      return false;
    } finally {
      if (!signal.aborted) setOperation(null);
    }
  }, [busy, directory, directoryRequest.start]);

  const activeProject = mode === "project" ? directory : "";

  const value = useMemo<EnvironmentScopeValue>(
    () => ({
      mode,
      directory,
      activeProject,
      recentDirectories,
      operation,
      busy,
      switchToGlobal,
      switchToProject,
      selectDirectory,
      openDirectory,
    }),
    [
      mode,
      directory,
      activeProject,
      recentDirectories,
      operation,
      busy,
      switchToGlobal,
      switchToProject,
      selectDirectory,
      openDirectory,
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
