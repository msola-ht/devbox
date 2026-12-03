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
  const address = draft.choice === "custom" ? draft.customAddress : draft.choice;
  return { mode: draft.mode, manual: { address } };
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
  const [checking, setChecking] = useState(false);
  const [checked, setChecked] = useState<{ saved: Settings; result: CheckResult } | null>(null);
  const checkingFor = useRef<Settings | null>(null);
  const { start, abort } = useLatestRequest();
  const busyRef = useRef(false);
  const saved = config.status === "ready" ? config.saved : null;
  let draft = saved ? (edit?.draft ?? draftFrom(saved)) : null;

  if (saved && edit && edit.saved !== saved) {
    draft = rebaseDraft(edit.draft, edit.saved, saved);
    setEdit({ saved, draft });
  }

  const dirty = saved && draft ? isDraftDirty(draft, saved) : false;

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
    setEdit({ saved, draft: { ...draft, ...changes } });
  }

  function discard() {
    if (!saved || busyRef.current || writeAction) return;
    setEdit(null);
    setChecked(null);
  }

  async function writeSettings(next: ProxyDraft | null) {
    if (busyRef.current || writeAction) return;
    busyRef.current = true;
    try {
      const result = await write(next ? settingsFrom(next) : null);
      if (result) {
        const keepCustom = next?.mode === "manual" && next.choice === "custom";
        setEdit({ saved: result, draft: draftFrom(result, keepCustom) });
        setChecked(null);
      }
    } finally {
      busyRef.current = false;
    }
  }

  async function check() {
    if (!saved || !draft || busyRef.current || writeAction) return;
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
    checkResult: checked?.saved === saved ? checked.result : null,
    load,
    change,
    discard,
    check,
    cancelCheck,
    save: () => {
      if (draft && dirty) return writeSettings(draft);
    },
    reset: () => writeSettings(null),
  };
}
