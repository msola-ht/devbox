import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState, type ReactNode } from "react";

import { toast } from "@/components/ui/toast";
import { useLatestRequest } from "@/hooks/use-latest-request";
import { getErrorMessage } from "@/lib/utils";
import { ProxyService, type Settings } from "@/mygo";

export const proxyModes = [
  { value: "system", label: "系统代理" },
  { value: "manual", label: "手动代理" },
  { value: "direct", label: "直连" },
] as const;

type ProxyConfig =
  | { status: "loading" }
  | { status: "invalid" }
  | { status: "failed"; error: string }
  | { status: "ready"; saved: Settings };

type WriteAction = "saving" | "resetting";

interface WriteFeedback {
  title: string;
  description?: string;
}

const ProxyConfigContext = createContext<{
  config: ProxyConfig;
  writeAction: WriteAction | null;
  load: () => Promise<void>;
  write: (settings: Settings | null, feedback?: WriteFeedback) => Promise<Settings | undefined>;
} | null>(null);

export function getProxyModeLabel(mode: Settings["mode"]) {
  return proxyModes.find((option) => option.value === mode)?.label ?? mode;
}

export function ProxyConfigProvider({ children }: { children: ReactNode }) {
  const [config, setConfig] = useState<ProxyConfig>({ status: "loading" });
  const [writeAction, setWriteAction] = useState<WriteAction | null>(null);
  const writing = useRef(false);
  const { start, abort } = useLatestRequest();

  const load = useCallback(async () => {
    if (writing.current) return;
    const signal = start();
    setConfig({ status: "loading" });
    try {
      const saved = await ProxyService.get.with({ signal })();
      if (!signal.aborted) {
        setConfig(saved ? { status: "ready", saved } : { status: "invalid" });
      }
    } catch (err) {
      if (!signal.aborted) {
        setConfig({ status: "failed", error: getErrorMessage(err, "无法读取代理设置。") });
      }
    }
  }, [start]);

  useEffect(() => {
    void load();
  }, [load]);

  const write = useCallback(async (settings: Settings | null, feedback?: WriteFeedback) => {
    if (writing.current) return;
    abort();
    writing.current = true;
    setWriteAction(settings ? "saving" : "resetting");
    try {
      const saved = await (settings ? ProxyService.save(settings) : ProxyService.reset());
      setConfig({ status: "ready", saved });
      toast.add({
        title: feedback?.title ?? (settings ? "设置已保存" : "已恢复默认设置"),
        description: feedback?.description,
        type: "success",
      });
      return saved;
    } catch (err) {
      const title = settings ? "保存失败" : "恢复失败";
      toast.add({ title, description: getErrorMessage(err, title), type: "error" });
    } finally {
      writing.current = false;
      setWriteAction(null);
    }
  }, [abort]);

  const value = useMemo(
    () => ({ config, writeAction, load, write }),
    [config, writeAction, load, write],
  );

  return (
    <ProxyConfigContext.Provider value={value}>
      {children}
    </ProxyConfigContext.Provider>
  );
}

export function useProxyConfig() {
  const context = useContext(ProxyConfigContext);
  if (!context) throw new Error("useProxyConfig requires ProxyConfigProvider");
  return context;
}
