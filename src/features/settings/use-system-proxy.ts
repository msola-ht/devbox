import { useCallback, useEffect, useRef, useState } from "react";

import { useLatestRequest } from "@/hooks/use-latest-request";
import { getErrorMessage } from "@/lib/utils";
import { ProxyService, type SystemProxyInfo } from "@/mygo";

export function useSystemProxy() {
  const [info, setInfo] = useState<SystemProxyInfo | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);
  const inFlight = useRef(false);
  const request = useLatestRequest();

  const read = useCallback(async (force = false) => {
    if (inFlight.current && !force) return;
    const signal = request.start();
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
  }, [request.start]);

  useEffect(() => {
    void read();
    const handleFocus = () => void read();
    window.addEventListener("focus", handleFocus);
    return () => {
      window.removeEventListener("focus", handleFocus);
      inFlight.current = false;
      request.abort();
    };
  }, [read, request.abort]);

  return { info, error, loading, reload: () => void read(true) };
}
