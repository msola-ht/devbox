import { useCallback, useEffect, useRef, useState } from "react";
import type { Cancellable } from "mygo-runtime";

import { useLatestRequest } from "./use-latest-request";

interface ReadState<T> {
  data: T | null;
  pending: "loading" | "refreshing" | null;
  failed: boolean;
}

export function useRefreshable<T>(read: Cancellable<[boolean], T>) {
  const [state, setState] = useState<ReadState<T>>({
    data: null,
    pending: "loading",
    failed: false,
  });
  const { start: startRequest } = useLatestRequest();
  const manualRefresh = useRef<{ signal: AbortSignal; done: Promise<boolean> } | null>(null);
  const mountedRef = useRef(true);

  useEffect(() => {
    mountedRef.current = true;
    return () => {
      mountedRef.current = false;
    };
  }, []);

  const load = useCallback((refresh: boolean, reset = false) => {
    const signal = startRequest();
    setState((current) => ({
      data: reset ? null : current.data,
      pending: refresh ? "refreshing" : "loading",
      failed: false,
    }));

    const done = (async () => {
      try {
        const data = await read.with({ signal })(refresh);
        if (signal.aborted) return false;
        setState({ data, pending: null, failed: false });
        return true;
      } catch {
        if (!signal.aborted) {
          setState((current) => ({ ...current, pending: null, failed: true }));
        }
        return false;
      }
    })();
    if (refresh) {
      const request = { signal, done };
      manualRefresh.current = request;
      void done.then(() => {
        if (manualRefresh.current === request) manualRefresh.current = null;
      });
    }
    return done;
  }, [read, startRequest]);

  useEffect(() => {
    void load(false, true);
  }, [load]);

  const reload = useCallback(async (supersedeRefresh = false) => {
    const refresh = manualRefresh.current;
    if (refresh && !supersedeRefresh) {
      await refresh.done;
      if (!mountedRef.current || refresh.signal.aborted) return;
    }
    await load(false);
  }, [load]);

  const refresh = useCallback(() => load(true), [load]);

  return { ...state, reload, refresh };
}
