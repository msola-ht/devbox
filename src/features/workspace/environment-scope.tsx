import { Channel, isMyGo, runtime } from "mygo-runtime";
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
import { formatPathForDisplay, getErrorMessage } from "@/lib/utils";
import { EnvironmentService, ProjectDialog, WorkspaceTerminalService } from "@/mygo";

import { useTerminalPreference } from "./terminal-preference";

const directoryStorageKey = "devbox:tool-project";
const defaultDirectoryStorageKey = "devbox:default-project";
const modeStorageKey = "devbox:env-scope-mode";
const recentStorageKey = "devbox:recent-projects";
const maxRecentDirectories = 5;
const terminalLoadingToastDelayMs = 300;

export type ScopeMode = "global" | "project";
export type DirectoryOperation = "selecting" | "applying" | "opening" | "opening-terminal" | "handing-off-terminal";

export interface EnvironmentScopeValue {
  mode: ScopeMode;
  /** 最近确认过的工作区目录，切回全局后仍保留 */
  directory: string;
  /** 本机已确认过的默认工作区目录 */
  defaultDirectory: string;
  /** 当前生效的工作区目录，全局模式为空字符串 */
  activeProject: string;
  supportsWorkspaceTerminal: boolean;
  /** 最近确认过的工作区目录列表（最多 5 条） */
  recentDirectories: readonly string[];
  operation: DirectoryOperation | null;
  busy: boolean;
  switchToGlobal: () => void;
  switchToProject: (path?: string) => Promise<boolean>;
  selectDefaultDirectory: () => Promise<boolean>;
  selectDirectory: () => Promise<boolean>;
  openDirectory: () => Promise<boolean>;
  openTerminal: () => Promise<boolean>;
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

function isWindowsPlatform(platform?: string): boolean {
  if (platform !== undefined) return platform === "win32";
  if (isMyGo()) return runtime().platform === "win32";
  return typeof navigator !== "undefined" && /win/i.test(navigator.platform);
}

export function getDirectoryDisplayName(path: string, platform?: string): string {
  const win = isWindowsPlatform(platform);
  const normalized = path.replace(win ? /[\\/]+$/ : /\/+$/, "");
  if (!normalized) return path;
  const parts = normalized.split(win ? /[\\/]/ : "/");
  return parts[parts.length - 1] || normalized;
}

export function getDirectoryLabel(
  path: string,
  defaultDirectory = "",
  platform?: string,
): string {
  if (path && defaultDirectory && path === defaultDirectory) {
    return "默认工作区";
  }
  return formatPathForDisplay(getDirectoryDisplayName(path, platform));
}

const defaultWorkspaceDirName = ".heforge-devbox";

function normalizePathForCompare(path: string, win = isWindowsPlatform()): string {
  if (win) return path.replace(/[\\/]+$/, "").replace(/\\/g, "/");
  return path.replace(/\/+$/, "");
}

function isDefaultWorkspaceCandidate(path: string): boolean {
  return getDirectoryDisplayName(path) === defaultWorkspaceDirName;
}

function matchesHomeDefaultDirectory(path: string, homeDir: string): boolean {
  if (!path || !homeDir) return false;
  const win = isWindowsPlatform();
  const normalizedPath = normalizePathForCompare(path, win);
  const expected = `${normalizePathForCompare(homeDir, win)}/${defaultWorkspaceDirName}`;
  if (normalizedPath === expected) return true;
  return win && normalizedPath.toLowerCase() === expected.toLowerCase();
}

export function EnvironmentScopeProvider({ children }: { children: ReactNode }) {
  const [directory, setDirectory] = useState(() => getStoredValue(directoryStorageKey) ?? "");
  const [defaultDirectory, setDefaultDirectory] = useState(
    () => getStoredValue(defaultDirectoryStorageKey) ?? "",
  );
  const [mode, setMode] = useState<ScopeMode>(() => readStoredMode(Boolean(directory)));
  const [recentDirectories, setRecentDirectories] = useState<string[]>(() =>
    readStoredRecents(directory),
  );
  const [operation, setOperation] = useState<DirectoryOperation | null>(null);
  const { getPendingSave } = useTerminalPreference();

  const startupValidationRequest = useLatestRequest();
  const directoryRequest = useLatestRequest();
  const openRequest = useLatestRequest();
  const mounted = useRef(true);
  const generationRef = useRef(0);
  const scopeVersionRef = useRef(0);
  const busyRef = useRef(false);
  const operationRef = useRef<DirectoryOperation | null>(null);
  const modeRef = useRef<ScopeMode>(mode);
  const directoryRef = useRef(directory);
  const recentDirectoriesRef = useRef(recentDirectories);
  const checkedDefaultCandidatesRef = useRef(new Set<string>());
  const busy = operation !== null;
  const activeProject = mode === "project" ? directory : "";
  const supportsWorkspaceTerminal = isMyGo() && ["darwin", "win32"].includes(runtime().platform);

  useEffect(() => {
    mounted.current = true;
    return () => {
      mounted.current = false;
    };
  }, []);

  const updateOperation = useCallback((next: DirectoryOperation | null) => {
    operationRef.current = next;
    busyRef.current = next !== null;
    setOperation(next);
  }, []);

  const invalidateStartupValidation = useCallback(() => {
    scopeVersionRef.current += 1;
    startupValidationRequest.abort();
  }, [startupValidationRequest.abort]);

  const persistDefaultDirectory = useCallback((path: string) => {
    setStoredValue(defaultDirectoryStorageKey, path);
    setDefaultDirectory(path);
  }, []);

  const persistDirectory = useCallback((path: string) => {
    const nextRecents = [
      path,
      ...recentDirectoriesRef.current.filter((item) => item !== path),
    ].slice(0, maxRecentDirectories);
    directoryRef.current = path;
    recentDirectoriesRef.current = nextRecents;
    setStoredValue(directoryStorageKey, path);
    setStoredValue(recentStorageKey, JSON.stringify(nextRecents));
    setDirectory(path);
    setRecentDirectories(nextRecents);
  }, []);

  const persistMode = useCallback((nextMode: ScopeMode) => {
    modeRef.current = nextMode;
    setStoredValue(modeStorageKey, nextMode);
    setMode(nextMode);
  }, []);

  const removeInvalidDirectory = useCallback((invalidPath: string) => {
    const nextRecents = recentDirectoriesRef.current.filter((item) => item !== invalidPath);
    recentDirectoriesRef.current = nextRecents;
    setStoredValue(recentStorageKey, JSON.stringify(nextRecents));
    setRecentDirectories(nextRecents);
    if (directoryRef.current === invalidPath) {
      directoryRef.current = "";
      setStoredValue(directoryStorageKey, "");
      setDirectory("");
    }
  }, []);

  // Identify an already stored default workspace without creating any directory.
  // Note: if HOME itself traverses a symlink, a legacy canonical path may not match
  // EnvironmentService's raw homeDir until the user clicks "使用默认工作区" once.
  useEffect(() => {
    if (!isMyGo() || defaultDirectory) return;
    const candidates = [directory, ...recentDirectories].filter(
      (item): item is string =>
        Boolean(item) &&
        isDefaultWorkspaceCandidate(item) &&
        !checkedDefaultCandidatesRef.current.has(item),
    );
    if (candidates.length === 0) return;

    const controller = new AbortController();
    void EnvironmentService.get
      .with({ signal: controller.signal })(false)
      .then((info) => {
        if (controller.signal.aborted || !info.homeDir) return;
        for (const item of candidates) {
          checkedDefaultCandidatesRef.current.add(item);
        }
        const matched = candidates.find((item) => matchesHomeDefaultDirectory(item, info.homeDir));
        if (!matched) return;
        persistDefaultDirectory(matched);
      })
      .catch(() => {});

    return () => {
      controller.abort();
    };
  }, [defaultDirectory, directory, persistDefaultDirectory, recentDirectories]);

  // Verify restored project directory on startup so deleted folders fall back cleanly.
  useEffect(() => {
    if (!isMyGo()) return;
    const stored = getStoredValue(directoryStorageKey);
    if (!stored || readStoredMode(true) !== "project") return;

    const startupScopeVersion = scopeVersionRef.current;
    const signal = startupValidationRequest.start();
    void ProjectDialog.validateDirectory
      .with({ signal })(stored)
      .catch(() => {
        if (
          !mounted.current ||
          signal.aborted ||
          scopeVersionRef.current !== startupScopeVersion ||
          modeRef.current !== "project" ||
          directoryRef.current !== stored
        ) {
          return;
        }
        if (operationRef.current === "opening" || operationRef.current === "opening-terminal") {
          generationRef.current += 1;
          openRequest.abort();
          updateOperation(null);
        }
        removeInvalidDirectory(stored);
        persistMode("global");
        toast.add({
          title: "已切回全局环境",
          description: "上次使用的工作区目录已不可用，已从最近目录移除。",
          type: "warning",
        });
      });

    return () => {
      startupValidationRequest.abort();
    };
  }, [
    openRequest.abort,
    persistMode,
    removeInvalidDirectory,
    startupValidationRequest.abort,
    startupValidationRequest.start,
    updateOperation,
  ]);

  const switchToGlobal = useCallback(() => {
    invalidateStartupValidation();
    if (operationRef.current !== "handing-off-terminal") {
      generationRef.current += 1;
      directoryRequest.abort();
      openRequest.abort();
      updateOperation(null);
    }
    persistMode("global");
  }, [
    directoryRequest.abort,
    invalidateStartupValidation,
    openRequest.abort,
    persistMode,
    updateOperation,
  ]);

  const selectDefaultDirectory = useCallback(async (): Promise<boolean> => {
    if (busyRef.current || !isMyGo()) return false;
    const gen = ++generationRef.current;
    const signal = directoryRequest.start();
    updateOperation("applying");
    try {
      const path = await ProjectDialog.ensureDefaultDirectory.with({ signal })();
      if (!mounted.current || signal.aborted || gen !== generationRef.current || !path) {
        return false;
      }
      invalidateStartupValidation();
      persistDefaultDirectory(path);
      persistDirectory(path);
      persistMode("project");
      return true;
    } catch (err) {
      if (mounted.current && !signal.aborted && gen === generationRef.current) {
        toast.add({
          title: "切换默认工作区失败",
          description: getErrorMessage(err, "无法创建或使用默认工作区目录。"),
          type: "error",
        });
      }
      return false;
    } finally {
      if (mounted.current && !signal.aborted && gen === generationRef.current) {
        updateOperation(null);
      }
    }
  }, [
    directoryRequest.start,
    invalidateStartupValidation,
    persistDefaultDirectory,
    persistDirectory,
    persistMode,
    updateOperation,
  ]);

  const selectDirectory = useCallback(async (): Promise<boolean> => {
    if (busyRef.current || !isMyGo()) return false;
    const gen = ++generationRef.current;
    updateOperation("selecting");
    let signal: AbortSignal | null = null;
    try {
      const path = await ProjectDialog.selectDirectory();
      if (!mounted.current || gen !== generationRef.current || !path) return false;
      signal = directoryRequest.start();
      updateOperation("applying");
      await ProjectDialog.validateDirectory.with({ signal })(path);
      if (!mounted.current || signal.aborted || gen !== generationRef.current) return false;
      invalidateStartupValidation();
      persistDirectory(path);
      persistMode("project");
      return true;
    } catch (err) {
      if (mounted.current && gen === generationRef.current && !signal?.aborted) {
        toast.add({
          title: "切换工作区失败",
          description: getErrorMessage(err, "无法选择或验证工作区目录。"),
          type: "error",
        });
      }
      return false;
    } finally {
      if (mounted.current && gen === generationRef.current && !signal?.aborted) {
        updateOperation(null);
      }
    }
  }, [
    directoryRequest.start,
    invalidateStartupValidation,
    persistDirectory,
    persistMode,
    updateOperation,
  ]);

  const switchToProject = useCallback(
    async (path?: string): Promise<boolean> => {
      if (busyRef.current) return false;
      const target = path || directory;
      if (!target) {
        return selectDirectory();
      }

      if (!isMyGo()) {
        invalidateStartupValidation();
        persistDirectory(target);
        persistMode("project");
        return true;
      }

      const gen = ++generationRef.current;
      const signal = directoryRequest.start();
      updateOperation("applying");
      try {
        await ProjectDialog.validateDirectory.with({ signal })(target);
        if (!mounted.current || signal.aborted || gen !== generationRef.current) return false;
        invalidateStartupValidation();
        persistDirectory(target);
        persistMode("project");
        return true;
      } catch (err) {
        if (mounted.current && !signal.aborted && gen === generationRef.current) {
          removeInvalidDirectory(target);
          if (mode === "project" && target === directory) {
            invalidateStartupValidation();
            persistMode("global");
          }
          const reason = getErrorMessage(err, "").replace(/[。.]$/, "");
          toast.add({
            title: "切换工作区失败",
            description: reason
              ? `${reason}，已从最近目录移除。`
              : "所选工作区目录不可用，已从最近目录移除。",
            type: "error",
          });
        }
        return false;
      } finally {
        if (mounted.current && !signal.aborted && gen === generationRef.current) {
          updateOperation(null);
        }
      }
    },
    [
      directory,
      directoryRequest.start,
      invalidateStartupValidation,
      mode,
      persistDirectory,
      persistMode,
      removeInvalidDirectory,
      selectDirectory,
      updateOperation,
    ],
  );

  const openLocation = useCallback(
    async (target: "directory" | "terminal"): Promise<boolean> => {
      if (busyRef.current || !isMyGo() || !directory) return false;
      const terminal = target === "terminal";
      if (terminal && (!supportsWorkspaceTerminal || !activeProject || getPendingSave())) return false;
      const gen = ++generationRef.current;
      const signal = openRequest.start();
      updateOperation(terminal ? "opening-terminal" : "opening");
      let pending: string | null = null;
      let pendingTimer: ReturnType<typeof setTimeout> | null = null;
      let handoffHost = "";
      const clearPendingTimer = () => {
        if (pendingTimer === null) return;
        clearTimeout(pendingTimer);
        pendingTimer = null;
      };
      const closePending = () => {
        clearPendingTimer();
        if (pending === null) return;
        const id = pending;
        pending = null;
        toast.close(id);
      };
      const cancelOpening = () => {
        if (handoffHost || gen !== generationRef.current || signal.aborted) return;
        generationRef.current += 1;
        openRequest.abort();
        updateOperation(null);
      };
      if (terminal) {
        pendingTimer = setTimeout(() => {
          pendingTimer = null;
          if (!mounted.current || signal.aborted || gen !== generationRef.current) return;
          pending = toast.add({
            title: handoffHost ? `正在等待 ${handoffHost} 响应…` : "正在准备工作区终端…",
            type: "loading",
            timeout: 0,
            onClose: () => {
              if (pending === null) return;
              pending = null;
              cancelOpening();
            },
            actionProps: handoffHost ? undefined : {
              children: "取消",
              onClick: cancelOpening,
            },
          });
        }, terminalLoadingToastDelayMs);
        signal.addEventListener("abort", closePending, { once: true });
      }
      try {
        if (terminal) {
          const handoff = new Channel<string>((host) => {
            if (signal.aborted || gen !== generationRef.current) return;
            handoffHost = host;
            updateOperation("handing-off-terminal");
            if (pending !== null) {
              toast.update(pending, { title: `正在等待 ${host} 响应…`, actionProps: undefined });
            }
          });
          await WorkspaceTerminalService.open.with({ signal })(activeProject, handoff);
        } else {
          await ProjectDialog.openDirectory.with({ signal })(directory);
        }
        return !signal.aborted;
      } catch (err) {
        closePending();
        if (mounted.current && !signal.aborted && gen === generationRef.current) {
          const title = terminal ? "打开工作区终端失败" : "打开目录失败";
          toast.add({
            title,
            description: getErrorMessage(err, terminal ? "请重试。" : "无法打开工作区目录。"),
            type: "error",
          });
        }
        return false;
      } finally {
        signal.removeEventListener("abort", closePending);
        closePending();
        if (mounted.current && !signal.aborted && gen === generationRef.current) {
          updateOperation(null);
        }
      }
    },
    [activeProject, directory, getPendingSave, openRequest.abort, openRequest.start, supportsWorkspaceTerminal, updateOperation],
  );
  const openDirectory = useCallback(() => openLocation("directory"), [openLocation]);
  const openTerminal = useCallback(() => openLocation("terminal"), [openLocation]);

  const value = useMemo<EnvironmentScopeValue>(
    () => ({
      mode,
      directory,
      defaultDirectory,
      activeProject,
      supportsWorkspaceTerminal,
      recentDirectories,
      operation,
      busy,
      switchToGlobal,
      switchToProject,
      selectDefaultDirectory,
      selectDirectory,
      openDirectory,
      openTerminal,
    }),
    [
      mode,
      directory,
      defaultDirectory,
      activeProject,
      supportsWorkspaceTerminal,
      recentDirectories,
      operation,
      busy,
      switchToGlobal,
      switchToProject,
      selectDefaultDirectory,
      selectDirectory,
      openDirectory,
      openTerminal,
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
