import { useCallback, useEffect, useRef, useState } from "react";

import { toast } from "@/components/ui/toast";
import { getErrorMessage } from "@/lib/utils";

export function useCopyText(errorTitle = "复制失败") {
  const [copied, setCopied] = useState(false);
  const timerRef = useRef<number | undefined>(undefined);

  useEffect(() => {
    return () => {
      window.clearTimeout(timerRef.current);
    };
  }, []);

  const reset = useCallback(() => {
    window.clearTimeout(timerRef.current);
    timerRef.current = undefined;
    setCopied(false);
  }, []);

  const copy = useCallback(
    async (text: string) => {
      if (!text) return false;
      try {
        await navigator.clipboard.writeText(text);
        setCopied(true);
        window.clearTimeout(timerRef.current);
        timerRef.current = window.setTimeout(() => setCopied(false), 1500);
        return true;
      } catch (err) {
        toast.add({
          title: errorTitle,
          description: getErrorMessage(err, "当前环境无法访问剪贴板。"),
          type: "error",
        });
        return false;
      }
    },
    [errorTitle],
  );

  return { copied, copy, reset };
}
