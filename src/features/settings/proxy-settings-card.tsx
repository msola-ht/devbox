import { AlertCircleIcon, CheckCircle2Icon } from "lucide-react";
import { useId, useRef } from "react";

import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card";
import {
  Field,
  FieldDescription,
  FieldError,
  FieldGroup,
  FieldLabel,
  FieldLegend,
  FieldSet,
  FieldTitle,
} from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Skeleton } from "@/components/ui/skeleton";
import { Spinner } from "@/components/ui/spinner";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import { getProxyModeLabel, proxyModes } from "./proxy-config";
import { addressChoices, useProxySettings, validateCustomAddress } from "./use-proxy-settings";

import { SystemProxyStatus } from "./system-proxy-status";

export function ProxySettingsCard() {
  const modeLabelId = useId();
  const addressLabelId = useId();
  const customAddressId = useId();
  const customAddressDescId = useId();
  const customAddressErrorId = useId();
  const customAddressInputRef = useRef<HTMLInputElement>(null);
  const state = useProxySettings();
  const { writeAction, checking, dirty, customAddressError, settings, saved, draft, checkResult } = state;
  const busy = writeAction !== null || checking;
  const savedModeLabel = saved ? getProxyModeLabel(saved.mode) : null;

  return (
    <form
      onSubmit={(event) => {
        event.preventDefault();
        if (
          !busy &&
          dirty &&
          draft?.mode === "manual" &&
          draft.choice === "custom" &&
          validateCustomAddress(draft.customAddress)
        ) {
          state.touchCustomAddress();
          customAddressInputRef.current?.focus();
          return;
        }
        void state.save();
      }}
    >
      <Card>
        <CardHeader>
          <CardTitle>网络代理</CardTitle>
          <CardDescription>
            适用于应用内下载与受管工具安装，不修改系统或包管理器全局配置
          </CardDescription>
        </CardHeader>
        <CardContent>
          {settings.status === "loading" && (
            <div className="flex flex-col gap-3" role="status" aria-label="正在读取代理设置">
              <Skeleton className="h-4 w-20" />
              <Skeleton className="h-9 w-56" />
            </div>
          )}
          {settings.status === "failed" && (
            <Alert variant="destructive">
              <AlertCircleIcon aria-hidden />
              <AlertDescription>{settings.error}</AlertDescription>
            </Alert>
          )}
          {settings.status === "invalid" && (
            <Alert variant="destructive">
              <AlertCircleIcon aria-hidden />
              <AlertTitle>代理设置文件无效或版本不兼容</AlertTitle>
              <AlertDescription>恢复默认设置将替换当前代理设置文件。</AlertDescription>
            </Alert>
          )}
          {draft && (
            <div className="flex flex-col gap-5">
              <FieldSet disabled={busy}>
                <FieldLegend className="sr-only">代理设置</FieldLegend>
                <FieldGroup>
                  <Field data-disabled={busy || undefined}>
                    <FieldTitle id={modeLabelId}>代理模式</FieldTitle>
                    <ToggleGroup
                      aria-labelledby={modeLabelId}
                      variant="outline"
                      className="flex-wrap"
                      disabled={busy}
                      value={[draft.mode]}
                      onValueChange={([value]) => {
                        const mode = proxyModes.find((option) => option.value === value)?.value;
                        if (mode) state.change({ mode });
                      }}
                    >
                      {proxyModes.map(({ value, label }) => (
                        <ToggleGroupItem key={value} value={value}>
                          {label}
                        </ToggleGroupItem>
                      ))}
                    </ToggleGroup>
                  </Field>
                  {draft.mode === "manual" && (
                    <>
                      <Field data-disabled={busy || undefined}>
                        <FieldTitle id={addressLabelId}>代理地址</FieldTitle>
                        <ToggleGroup
                          aria-labelledby={addressLabelId}
                          variant="outline"
                          className="flex-wrap"
                          disabled={busy}
                          value={[draft.choice]}
                          onValueChange={([value]) => {
                            const choice = addressChoices.find((option) => option.value === value)?.value;
                            if (choice) state.change({ choice });
                          }}
                        >
                          {addressChoices.map(({ value, label }) => (
                            <ToggleGroupItem key={value} value={value}>
                              {label}
                            </ToggleGroupItem>
                          ))}
                        </ToggleGroup>
                      </Field>
                      {draft.choice === "custom" && (
                        <Field
                          data-invalid={Boolean(customAddressError) || undefined}
                          data-disabled={busy || undefined}
                        >
                          <FieldLabel htmlFor={customAddressId}>自定义地址</FieldLabel>
                          <Input
                            ref={customAddressInputRef}
                            id={customAddressId}
                            className="font-mono"
                            autoComplete="off"
                            spellCheck={false}
                            value={draft.customAddress}
                            placeholder="127.0.0.1:7890"
                            aria-invalid={Boolean(customAddressError) || undefined}
                            aria-describedby={
                              customAddressError
                                ? `${customAddressDescId} ${customAddressErrorId}`
                                : customAddressDescId
                            }
                            onBlur={state.touchCustomAddress}
                            onChange={(event) => state.change({ customAddress: event.target.value })}
                          />
                          <FieldDescription id={customAddressDescId}>
                            填写主机和端口（如 127.0.0.1:7890），自动识别 HTTP 与 SOCKS5，暂不支持认证信息。
                          </FieldDescription>
                          {customAddressError && (
                            <FieldError id={customAddressErrorId}>{customAddressError}</FieldError>
                          )}
                        </Field>
                      )}
                    </>
                  )}
                </FieldGroup>
              </FieldSet>
              {draft.mode === "system" && <SystemProxyStatus />}
            </div>
          )}
        </CardContent>
        {(settings.status === "failed" || settings.status === "invalid") && (
          <CardFooter className="flex-wrap gap-2">
            <Button type="button" variant="outline" disabled={busy} onClick={() => void state.load()}>
              重试
            </Button>
            {settings.status === "invalid" && (
              <Button
                type="button"
                variant="destructive"
                disabled={busy}
                aria-busy={writeAction === "resetting"}
                onClick={() => void state.reset()}
              >
                {writeAction === "resetting" && <Spinner data-icon="inline-start" aria-hidden />}
                恢复默认设置
              </Button>
            )}
          </CardFooter>
        )}
        {draft && (
          <CardFooter className="flex-col items-stretch gap-3">
            <div className="flex flex-wrap items-center gap-2">
              <Button
                type="submit"
                disabled={busy || !dirty}
                aria-busy={writeAction === "saving"}
              >
                {writeAction === "saving" && <Spinner data-icon="inline-start" aria-hidden />}
                {writeAction === "saving" ? "保存中…" : "保存设置"}
              </Button>
              {checking ? (
                <Button type="button" variant="outline" onClick={state.cancelCheck}>
                  <Spinner data-icon="inline-start" aria-hidden />
                  取消检查
                </Button>
              ) : (
                <Button
                  type="button"
                  variant="outline"
                  disabled={busy}
                  onClick={() => void state.check()}
                >
                  {dirty ? "测试当前配置" : "检查连接"}
                </Button>
              )}
              {dirty && (
                <>
                  <Button
                    type="button"
                    variant="ghost"
                    disabled={busy}
                    onClick={state.discard}
                  >
                    放弃修改
                  </Button>
                  <span className="text-xs text-muted-foreground" aria-live="polite">
                    {saved && draft.mode !== saved.mode && savedModeLabel
                      ? `当前生效：${savedModeLabel}，修改尚未保存`
                      : "修改尚未保存"}
                  </span>
                </>
              )}
            </div>
            {checkResult?.status === "success" && (
              <Alert role="status">
                <CheckCircle2Icon aria-hidden />
                <AlertDescription>
                  {dirty ? "当前草稿连接测试通过，保存后生效。" : "连接检查通过。"}
                </AlertDescription>
              </Alert>
            )}
            {checkResult?.status === "error" && (
              <Alert variant="destructive">
                <AlertCircleIcon aria-hidden />
                <AlertTitle>连接检查失败</AlertTitle>
                <AlertDescription className="wrap-anywhere">{checkResult.message}</AlertDescription>
              </Alert>
            )}
          </CardFooter>
        )}
      </Card>
    </form>
  );
}
