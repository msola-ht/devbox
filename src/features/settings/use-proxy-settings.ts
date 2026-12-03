import { useCallback, useEffect, useRef, useState } from "react";

import { toast } from "@/components/ui/toast";
import { useLatestRequest } from "@/hooks/use-latest-request";
import { getErrorMessage } from "@/lib/utils";
import { ProxyService, type Settings } from "@/mygo";

export const proxyModes = [
  { value: "system", label: "系统代理" },
  { value: "manual", label: "手动代理" },
  { value: "direct", label: "直连" },
] as const;

export const addressChoices = [
  { value: "127.0.0.1:7890", label: "127.0.0.1:7890" },
  { value: "127.0.0.1:7897", label: "127.0.0.1:7897" },
  { value: "custom", label: "自定义" },
] as const;

interface ProxyDraft {
  mode: (typeof proxyModes)[number]["value"];
  choice: (typeof addressChoices)[number]["value"];
  customAddress: string;
}

type SettingsState =
  | { status: "loading" }
  | { status: "invalid" }
  | { status: "failed"; error: string }
  | { status: "ready"; draft: ProxyDraft; saved: Settings };

type Action = "saving" | "resetting" | "checking";

export type CheckResult =
  | { status: "success" }
  | { status: "error"; message: string };

// Writes belong to the application, so a returning settings page reads after them.
let pendingWrite: Promise<Settings> | null = null;

function draftFrom(settings: Settings, keepCustom = false): ProxyDraft {
  const address = settings.manual.address;
  const preset = addressChoices.find(({ value }) => value === address);
  const choice = keepCustom ? "custom" : preset?.value ?? "custom";
  return {
    mode: settings.mode,
    choice,
    customAddress: choice === "custom" ? address : "",
  };
}

function settingsFrom(draft: ProxyDraft): Settings {
  const address = draft.choice === "custom" ? draft.customAddress : draft.choice;
  return { mode: draft.mode, manual: { address } };
}

function isDraftDirty(draft: ProxyDraft, saved: Settings): boolean {
  if (draft.mode !== saved.mode) return true;
  if (draft.mode !== "manual") return false;
  const address = (draft.choice === "custom" ? draft.customAddress : draft.choice).trim();
  return address !== saved.manual.address;
}

export function useProxySettings() {
  const [settings, setSettings] = useState<SettingsState>({ status: "loading" });
  const [action, setAction] = useState<Action | null>(null);
  const [checkResult, setCheckResult] = useState<CheckResult | null>(null);
  const cancellable = useLatestRequest();
  const mounted = useRef(true);
  const busyRef = useRef(false);
  const draft = settings.status === "ready" ? settings.draft : null;
  const dirty = settings.status === "ready" ? isDraftDirty(settings.draft, settings.saved) : false;

  useEffect(() => {
    mounted.current = true;
    return () => {
      mounted.current = false;
    };
  }, []);

  const load = useCallback(async () => {
    if (busyRef.current) return;
    const signal = cancellable.start();
    busyRef.current = true;
    setCheckResult(null);
    setSettings({ status: "loading" });
    try {
      if (pendingWrite) await pendingWrite.catch(() => undefined);
      if (signal.aborted) return;
      const result = await ProxyService.get.with({ signal })();
      if (!signal.aborted) {
        setSettings(
          result
            ? { status: "ready", draft: draftFrom(result), saved: result }
            : { status: "invalid" },
        );
      }
    } catch (err) {
      if (!signal.aborted) {
        setSettings({ status: "failed", error: getErrorMessage(err, "无法读取代理设置。") });
      }
    } finally {
      if (!signal.aborted) busyRef.current = false;
    }
  }, [cancellable.start]);

  useEffect(() => {
    void load();
    return () => {
      busyRef.current = false;
    };
  }, [load]);

  function change(changes: Partial<ProxyDraft>) {
    setCheckResult(null);
    setSettings((current) =>
      current.status === "ready"
        ? { ...current, draft: { ...current.draft, ...changes } }
        : current,
    );
  }

  async function writeSettings(next: ProxyDraft | null) {
    if (busyRef.current || pendingWrite) return;
    const request = next ? ProxyService.save(settingsFrom(next)) : ProxyService.reset();
    busyRef.current = true;
    pendingWrite = request;
    setAction(next ? "saving" : "resetting");
    try {
      const result = await request;
      if (mounted.current) {
        const keepCustom = next?.mode === "manual" && next.choice === "custom";
        setSettings({ status: "ready", draft: draftFrom(result, keepCustom), saved: result });
        setCheckResult(null);
      }
      toast.add({ title: next ? "设置已保存" : "已恢复默认设置", type: "success" });
    } catch (err) {
      const title = next ? "保存失败" : "恢复失败";
      toast.add({ title, description: getErrorMessage(err, title), type: "error" });
    } finally {
      pendingWrite = null;
      busyRef.current = false;
      if (mounted.current) setAction(null);
    }
  }

  async function check() {
    if (!draft || busyRef.current) return;
    const signal = cancellable.start();
    busyRef.current = true;
    setAction("checking");
    setCheckResult(null);
    try {
      await ProxyService.check.with({ signal })(settingsFrom(draft));
      if (!signal.aborted) {
        setCheckResult({ status: "success" });
        toast.add({ title: "连接成功", type: "success" });
      }
    } catch (err) {
      if (!signal.aborted) {
        const message = getErrorMessage(err, "连接检查失败。");
        setCheckResult({ status: "error", message });
        toast.add({
          title: "连接失败",
          description: message,
          type: "error",
        });
      }
    } finally {
      if (!signal.aborted) {
        busyRef.current = false;
        setAction(null);
      }
    }
  }

  function cancelCheck() {
    if (action !== "checking") return;
    cancellable.abort();
    busyRef.current = false;
    setAction(null);
  }

  return {
    settings,
    action,
    dirty,
    checkResult,
    load,
    change,
    check,
    cancelCheck,
    save: () => {
      if (draft && dirty) return writeSettings(draft);
    },
    reset: () => writeSettings(null),
  };
}
