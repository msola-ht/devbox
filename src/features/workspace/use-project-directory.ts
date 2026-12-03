import { useCallback, useEffect, useRef, useState } from "react";

import { useLatestRequest } from "@/hooks/use-latest-request";
import { getStoredValue, setStoredValue } from "@/lib/storage";
import { getErrorMessage } from "@/lib/utils";
import { ProjectDialog } from "@/mygo";

const storageKey = "devbox:tool-project";

type Operation = "selecting" | "applying" | "opening";

export function useProjectDirectory() {
  const [directory, setDirectory] = useState(() => getStoredValue(storageKey) ?? "");
  const [initializing, setInitializing] = useState(() => !getStoredValue(storageKey));
  const [initialError, setInitialError] = useState("");
  const [defaultPath, setDefaultPath] = useState("");
  const [defaultPathError, setDefaultPathError] = useState("");
  const [operation, setOperation] = useState<Operation | null>(null);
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

  const initDefaultDirectory = useCallback(async () => {
    const signal = directoryRequest.start();
    setInitializing(true);
    setInitialError("");
    try {
      const path = await ProjectDialog.createDefaultDirectory.with({ signal })();
      if (signal.aborted) return;
      setStoredValue(storageKey, path);
      setDirectory(path);
      setDefaultPath(path);
      setDefaultPathError("");
    } catch (err) {
      if (!signal.aborted) {
        setInitialError(getErrorMessage(err, "无法准备默认工作目录。"));
      }
    } finally {
      if (!signal.aborted) setInitializing(false);
    }
  }, [directoryRequest.start]);

  const readDefaultPath = useCallback(async () => {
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
    if (getStoredValue(storageKey)) {
      void readDefaultPath();
    } else {
      void initDefaultDirectory();
    }
  }, [initDefaultDirectory, readDefaultPath]);

  async function selectDirectory() {
    if (busy) return;
    setOperation("selecting");
    setError("");
    let signal: AbortSignal | null = null;
    try {
      const path = await ProjectDialog.selectDirectory();
      if (!mounted.current || !path || path === directory) return;
      signal = directoryRequest.start();
      setOperation("applying");
      await ProjectDialog.validateDirectory.with({ signal })(path);
      if (signal.aborted) return;
      setStoredValue(storageKey, path);
      setDirectory(path);
      setInitialError("");
    } catch (err) {
      if (mounted.current && !signal?.aborted) {
        setError(getErrorMessage(err, "无法选择或验证工作目录。"));
      }
    } finally {
      if (mounted.current && !signal?.aborted) setOperation(null);
    }
  }

  async function restoreDefault() {
    if (busy) return;
    const signal = directoryRequest.start();
    setOperation("applying");
    setError("");
    try {
      const path = await ProjectDialog.createDefaultDirectory.with({ signal })();
      if (signal.aborted) return;
      setStoredValue(storageKey, path);
      setDirectory(path);
      setDefaultPath(path);
      setInitialError("");
      setDefaultPathError("");
    } catch (err) {
      if (!signal.aborted) {
        setError(getErrorMessage(err, "无法恢复默认工作目录。"));
      }
    } finally {
      if (!signal.aborted) setOperation(null);
    }
  }

  async function openDirectory() {
    if (busy) return;
    const signal = directoryRequest.start();
    setOperation("opening");
    setError("");
    try {
      if (directory) {
        await ProjectDialog.openDirectory.with({ signal })(directory);
      } else {
        const path = await ProjectDialog.openDefaultDirectory.with({ signal })();
        if (signal.aborted) return;
        setStoredValue(storageKey, path);
        setDirectory(path);
        setDefaultPath(path);
        setInitialError("");
        setDefaultPathError("");
      }
    } catch (err) {
      if (!signal.aborted) {
        setError(getErrorMessage(err, "无法打开工作目录。"));
      }
    } finally {
      if (!signal.aborted) setOperation(null);
    }
  }

  return {
    directory,
    defaultPath,
    initializing,
    initialError,
    defaultPathError,
    operation,
    error,
    busy,
    selectDirectory,
    restoreDefault,
    openDirectory,
    retryInit: initDefaultDirectory,
    retryDefaultPath: readDefaultPath,
  };
}
