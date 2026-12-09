import { AlertCircleIcon } from "lucide-react";
import { useCallback, useEffect, useId, useState } from "react";

import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card";
import { Field, FieldGroup } from "@/components/ui/field";
import { Skeleton } from "@/components/ui/skeleton";
import { Spinner } from "@/components/ui/spinner";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import { useTerminalPreference } from "@/features/workspace/terminal-preference";
import { useLatestRequest } from "@/hooks/use-latest-request";
import { getErrorMessage } from "@/lib/utils";
import { WorkspaceTerminalService, type TerminalOption, type TerminalSettings } from "@/mygo";

export function TerminalSettingsCard() {
  const titleId = useId();
  const descriptionId = useId();
  const [settings, setSettings] = useState<TerminalSettings | null>(null);
  const [loadError, setLoadError] = useState("");
  const { saving, getPendingSave, saveTerminal } = useTerminalPreference();
  const { start, abort } = useLatestRequest();

  const load = useCallback(async () => {
    const signal = start();
    try {
      await getPendingSave();
      if (signal.aborted) return;
      const settings = await WorkspaceTerminalService.getSettings.with({ signal })();
      if (!signal.aborted) {
        setSettings(settings);
        setLoadError("");
      }
    } catch (err) {
      if (!signal.aborted) {
        setLoadError(getErrorMessage(err, "无法读取终端设置。"));
      }
    }
  }, [getPendingSave, start]);

  useEffect(() => {
    const refresh = () => void load();
    refresh();
    window.addEventListener("focus", refresh);
    return () => window.removeEventListener("focus", refresh);
  }, [load]);

  const selected = settings?.options.find(({ id }) => id === settings.selected);

  async function save(option: TerminalOption) {
    if (getPendingSave() || !settings || !option.available || option.id === settings.selected) return;
    abort();
    if (await saveTerminal(option)) {
      setSettings((current) => current && { ...current, selected: option.id });
    }
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle id={titleId}>工作区终端</CardTitle>
        <CardDescription id={descriptionId}>选择后自动保存，下次点击右上角的「终端」时生效。</CardDescription>
      </CardHeader>
      <CardContent className="flex flex-col gap-3">
        {!settings && !loadError && (
          <Skeleton className="h-9 w-56 max-w-full" role="status" aria-label="正在读取终端设置" />
        )}
        {loadError && (
          <Alert variant="destructive" role="alert">
            <AlertCircleIcon aria-hidden />
            <AlertDescription className="wrap-anywhere">
              {settings && "无法刷新终端选项，当前显示上次读取的结果。"}
              {loadError}
            </AlertDescription>
          </Alert>
        )}
        {settings && (
          <FieldGroup>
            <Field data-disabled={saving || undefined}>
              <ToggleGroup
                variant="outline"
                className="flex-wrap"
                aria-labelledby={titleId}
                aria-describedby={descriptionId}
                aria-busy={saving}
                disabled={saving}
                value={settings.selected ? [settings.selected] : []}
                onValueChange={([value]) => {
                  const option = settings.options.find(({ id }) => id === value);
                  if (option) void save(option);
                }}
              >
                {settings.options.map((option) => (
                  <ToggleGroupItem key={option.id} value={option.id} disabled={!option.available}>
                    {option.label}{!option.available && "（不可用）"}
                  </ToggleGroupItem>
                ))}
              </ToggleGroup>
              {saving && (
                <p className="flex items-center gap-2 text-sm text-muted-foreground" role="status">
                  <Spinner aria-hidden />
                  正在保存…
                </p>
              )}
            </Field>
          </FieldGroup>
        )}
        {settings && (!selected || !selected.available) && (
          <Alert role="status">
            <AlertCircleIcon aria-hidden />
            <AlertDescription>
              {selected ? `已选的 ${selected.label} 当前不可用。` : "已保存的终端设置无效。"}
              {settings.options.some(({ available }) => available)
                ? "请选择一个可用的终端。"
                : "请检查终端是否已安装。"}
            </AlertDescription>
          </Alert>
        )}
      </CardContent>
      {loadError && (
        <CardFooter>
          <Button
            type="button"
            variant="outline"
            disabled={saving}
            onClick={() => {
              setLoadError("");
              void load();
            }}
          >
            重试
          </Button>
        </CardFooter>
      )}
    </Card>
  );
}
