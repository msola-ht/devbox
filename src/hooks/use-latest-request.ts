import { useCallback, useEffect, useMemo, useRef } from "react";

export function useLatestRequest() {
  const activeRequest = useRef<AbortController | null>(null);

  const abort = useCallback(() => {
    activeRequest.current?.abort();
    activeRequest.current = null;
  }, []);

  useEffect(() => abort, [abort]);

  const start = useCallback(() => {
    activeRequest.current?.abort();
    const controller = new AbortController();
    activeRequest.current = controller;
    return controller.signal;
  }, []);

  return useMemo(() => ({ start, abort }), [start, abort]);
}
