import { useCallback, useEffect, useRef, useState } from "react";

import { useLatestRequest } from "@/hooks/use-latest-request";
import { getErrorMessage } from "@/lib/utils";
import { ProxyService, type Settings } from "@/mygo";

import { useProxyConfig } from "./proxy-config";

export const addressChoices = [
  { value: "127.0.0.1:7890", label: "127.0.0.1:7890" },
  { value: "127.0.0.1:7897", label: "127.0.0.1:7897" },
  { value: "custom", label: "自定义" },
] as const;

interface ProxyDraft {
  mode: Settings["mode"];
  choice: (typeof addressChoices)[number]["value"];
  customAddress: string;
}

export type CheckResult =
  | { status: "success" }
  | { status: "error"; message: string };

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
  const address = draft.choice === "custom" ? draft.customAddress.trim() : draft.choice;
  return { mode: draft.mode, manual: { address } };
}

export function validateCustomAddress(value: string): string | null {
  const trimmed = value.trim();
  if (!trimmed) return "请输入代理地址。";
  if (trimmed.includes("://")) return "只需填写主机和端口，无需协议前缀（如 127.0.0.1:7890）。";
  if (trimmed.includes("@")) return "暂不支持包含认证信息的代理地址。";
  if (/\s/.test(trimmed)) return "代理地址不能包含空格。";

  let host = "";
  let portText = "";
  if (trimmed.startsWith("[")) {
    const end = trimmed.indexOf("]:");
    if (end <= 1) return "IPv6 地址格式应为 [主机]:端口（如 [::1]:7890）。";
    host = trimmed.slice(1, end);
    portText = trimmed.slice(end + 2);
  } else {
    const colon = trimmed.lastIndexOf(":");
    if (colon <= 0 || trimmed.indexOf(":") !== colon) {
      return "请按 主机:端口 格式填写（如 127.0.0.1:7890）。";
    }
    host = trimmed.slice(0, colon);
    portText = trimmed.slice(colon + 1);
  }

  if (!host || !/^\d+$/.test(portText)) {
    return "请按 主机:端口 格式填写（如 127.0.0.1:7890）。";
  }
  const port = Number(portText);
  if (port < 1 || port > 65535) {
    return "端口范围应为 1–65535。";
  }
  return null;
}

function isDraftDirty(draft: ProxyDraft, saved: Settings): boolean {
  if (draft.mode !== saved.mode) return true;
  if (draft.mode !== "manual") return false;
  return settingsFrom(draft).manual.address.trim() !== saved.manual.address;
}

function rebaseDraft(draft: ProxyDraft, previous: Settings, saved: Settings): ProxyDraft {
  const editedAddress = settingsFrom(draft).manual.address.trim() !== previous.manual.address;
  const editedMode = draft.mode !== previous.mode || (draft.mode === "manual" && editedAddress);
  const addressFields = editedAddress || previous.manual.address === saved.manual.address
    ? draft
    : draftFrom(saved);
  return {
    ...addressFields,
    mode: editedMode ? draft.mode : saved.mode,
  };
}

export function useProxySettings() {
  const { config, writeAction, load, write } = useProxyConfig();
  const [edit, setEdit] = useState<{ saved: Settings; draft: ProxyDraft } | null>(null);
  const [customTouched, setCustomTouched] = useState(false);
  const [checking, setChecking] = useState(false);
  const [checked, setChecked] = useState<{ saved: Settings; result: CheckResult } | null>(null);
  const checkingFor = useRef<Settings | null>(null);
  const [pendingWrite, setPendingWrite] = useState<{
    from: Settings | null;
    keepCustom: boolean;
  } | null>(null);
  const { start, abort } = useLatestRequest();
  const busyRef = useRef(false);
  const saved = config.status === "ready" ? config.saved : null;
  let draft = saved ? (edit?.draft ?? draftFrom(saved)) : null;

  if (!saved) {
    if (edit !== null) setEdit(null);
    if (customTouched) setCustomTouched(false);
  } else if (pendingWrite && saved !== pendingWrite.from) {
    draft = draftFrom(saved, pendingWrite.keepCustom);
    setPendingWrite(null);
    setEdit(pendingWrite.keepCustom ? { saved, draft } : null);
    setChecked(null);
    setCustomTouched(false);
  } else if (edit && edit.saved !== saved) {
    draft = rebaseDraft(edit.draft, edit.saved, saved);
    setEdit({ saved, draft });
  }

  const dirty = saved && draft ? isDraftDirty(draft, saved) : false;
  const isCustomManual = draft !== null && draft.mode === "manual" && draft.choice === "custom";
  const rawCustomAddressError =
    draft && isCustomManual ? validateCustomAddress(draft.customAddress) : null;
  const customAddressError = customTouched ? rawCustomAddressError : null;

  const cancelCheck = useCallback(() => {
    if (!checkingFor.current) return;
    abort();
    checkingFor.current = null;
    busyRef.current = false;
    setChecking(false);
  }, [abort]);

  useEffect(() => {
    if (checkingFor.current !== saved) cancelCheck();
  }, [saved, cancelCheck]);

  function change(changes: Partial<ProxyDraft>) {
    if (!saved || !draft) return;
    setChecked(null);
    if (changes.mode !== undefined || changes.choice !== undefined) {
      setCustomTouched(false);
    }
    setEdit({ saved, draft: { ...draft, ...changes } });
  }

  function touchCustomAddress() {
    if (isCustomManual) setCustomTouched(true);
  }

  function discard() {
    if (!saved || busyRef.current || writeAction) return;
    setEdit(null);
    setChecked(null);
    setCustomTouched(false);
  }

  async function writeSettings(next: ProxyDraft | null) {
    if (busyRef.current || writeAction) return;
    if (next && next.mode === "manual" && next.choice === "custom") {
      if (validateCustomAddress(next.customAddress)) {
        setCustomTouched(true);
        return;
      }
    }
    const keepCustom = Boolean(next?.mode === "manual" && next.choice === "custom");
    setPendingWrite({ from: saved, keepCustom });
    busyRef.current = true;
    try {
      const result = await write(next ? settingsFrom(next) : null);
      if (!result) {
        setPendingWrite(null);
      }
    } finally {
      busyRef.current = false;
    }
  }

  async function check() {
    if (!saved || !draft || busyRef.current || writeAction) return;
    if (isCustomManual && rawCustomAddressError) {
      setCustomTouched(true);
      return;
    }
    const target = settingsFrom(draft);
    const signal = start();
    checkingFor.current = saved;
    busyRef.current = true;
    setChecking(true);
    setChecked(null);
    try {
      await ProxyService.check.with({ signal })(target);
      if (!signal.aborted) {
        setChecked({ saved, result: { status: "success" } });
      }
    } catch (err) {
      if (!signal.aborted) {
        const message = getErrorMessage(err, "连接检查失败。");
        setChecked({ saved, result: { status: "error", message } });
      }
    } finally {
      if (!signal.aborted) {
        checkingFor.current = null;
        busyRef.current = false;
        setChecking(false);
      }
    }
  }

  return {
    settings: config,
    saved,
    draft,
    writeAction,
    checking,
    dirty,
    customAddressError,
    checkResult: checked?.saved === saved ? checked.result : null,
    load,
    change,
    touchCustomAddress,
    discard,
    check,
    cancelCheck,
    save: () => {
      if (draft && dirty) return writeSettings(draft);
    },
    reset: () => writeSettings(null),
  };
}
