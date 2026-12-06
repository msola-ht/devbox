import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState, type ReactNode } from "react";

import { useLatestRequest } from "@/hooks/use-latest-request";
import { getErrorMessage } from "@/lib/utils";
import { ProxyService, type SystemProxyInfo } from "@/mygo";

const SystemProxyContext = createContext<{
  info: SystemProxyInfo | null;
  error: string | null;
  loading: boolean;
  reload: () => void;
  observe: () => () => void;
} | null>(null);

export function SystemProxyProvider({ children }: { children: ReactNode }) {
  const [info, setInfo] = useState<SystemProxyInfo | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const inFlight = useRef(false);
  const observers = useRef(0);
  const { start, abort } = useLatestRequest();

  const read = useCallback(async (force = false) => {
    if (inFlight.current && !force) return;
    const signal = start();
    inFlight.current = true;
    setLoading(true);
    setError(null);
    try {
      const result = await ProxyService.getSystemInfo.with({ signal })();
      if (!signal.aborted) setInfo(result);
    } catch (err) {
      if (!signal.aborted) {
        setError(getErrorMessage(err, "无法读取系统代理。"));
      }
    } finally {
      if (!signal.aborted) {
        inFlight.current = false;
        setLoading(false);
      }
    }
  }, [start]);

  const observe = useCallback(() => {
    observers.current += 1;
    void read();
    return () => {
      observers.current -= 1;
      if (observers.current === 0) {
        inFlight.current = false;
        abort();
        setLoading(false);
      }
    };
  }, [abort, read]);

  useEffect(() => {
    const handleFocus = () => {
      if (observers.current > 0) void read();
    };
    window.addEventListener("focus", handleFocus);
    return () => window.removeEventListener("focus", handleFocus);
  }, [read]);

  const reload = useCallback(() => {
    void read(true);
  }, [read]);

  const value = useMemo(
    () => ({ info, error, loading, reload, observe }),
    [info, error, loading, reload, observe],
  );

  return (
    <SystemProxyContext.Provider value={value}>
      {children}
    </SystemProxyContext.Provider>
  );
}

export function useSystemProxy() {
  const context = useContext(SystemProxyContext);
  if (!context) throw new Error("useSystemProxy requires SystemProxyProvider");
  const { observe, info, error, loading, reload } = context;
  useEffect(observe, [observe]);
  return { info, error, loading, reload };
}
