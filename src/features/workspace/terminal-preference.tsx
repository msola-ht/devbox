import { createContext, useCallback, useContext, useMemo, useRef, useState, type ReactNode } from "react";

import { toast } from "@/components/ui/toast";
import { getErrorMessage } from "@/lib/utils";
import { WorkspaceTerminalService, type TerminalOption } from "@/mygo";

const TerminalPreferenceContext = createContext<{
  saving: boolean;
  getPendingSave: () => Promise<boolean> | null;
  saveTerminal: (option: TerminalOption) => Promise<boolean>;
} | null>(null);

export function TerminalPreferenceProvider({ children }: { children: ReactNode }) {
  const [saving, setSaving] = useState(false);
  const pendingSave = useRef<Promise<boolean> | null>(null);
  const getPendingSave = useCallback(() => pendingSave.current, []);

  const saveTerminal = useCallback(async ({ id, label }: TerminalOption) => {
    if (pendingSave.current) return false;
    const request = WorkspaceTerminalService.saveTerminal(id).then(
      () => {
        toast.add({ title: "工作区终端已保存", description: `下次打开时使用 ${label}。`, type: "success" });
        return true;
      },
      (err: unknown) => {
        toast.add({
          title: "保存工作区终端失败",
          description: getErrorMessage(err, "请重试。"),
          type: "error",
        });
        return false;
      },
    );
    pendingSave.current = request;
    setSaving(true);
    try {
      return await request;
    } finally {
      pendingSave.current = null;
      setSaving(false);
    }
  }, []);

  const value = useMemo(() => ({ saving, getPendingSave, saveTerminal }), [saving, getPendingSave, saveTerminal]);

  return <TerminalPreferenceContext.Provider value={value}>{children}</TerminalPreferenceContext.Provider>;
}

export function useTerminalPreference() {
  const context = useContext(TerminalPreferenceContext);
  if (!context) throw new Error("useTerminalPreference requires TerminalPreferenceProvider");
  return context;
}
