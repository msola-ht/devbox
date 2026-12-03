import { CheckCircle2Icon } from "lucide-react";
import { useId } from "react";

import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card";
import {
  Field,
  FieldDescription,
  FieldGroup,
  FieldLabel,
  FieldSet,
  FieldTitle,
} from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Skeleton } from "@/components/ui/skeleton";
import { Spinner } from "@/components/ui/spinner";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import { addressChoices, proxyModes, useProxySettings } from "@/features/settings/use-proxy-settings";

import { SystemProxyStatus } from "./system-proxy-status";

export function ProxySettingsCard() {
  const modeLabelId = useId();
  const addressLabelId = useId();
  const customAddressId = useId();
  const state = useProxySettings();
  const { action, dirty, settings, checkResult } = state;
  const draft = settings.status === "ready" ? settings.draft : null;

  return (
    <form
      onSubmit={(event) => {
        event.preventDefault();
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
              <AlertDescription>{settings.error}</AlertDescription>
            </Alert>
          )}
          {settings.status === "invalid" && (
            <Alert variant="destructive">
              <AlertTitle>代理设置文件无效或版本不兼容</AlertTitle>
              <AlertDescription>恢复默认设置将替换当前代理设置文件。</AlertDescription>
            </Alert>
          )}
          {draft && (
            <FieldSet disabled={action !== null}>
              <FieldGroup>
                <Field>
                  <FieldTitle id={modeLabelId}>代理模式</FieldTitle>
                  <ToggleGroup
                    aria-labelledby={modeLabelId}
                    variant="outline"
                    className="flex-wrap"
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
                {draft.mode === "system" && <SystemProxyStatus />}
                {draft.mode === "manual" && (
                  <>
                    <Field>
                      <FieldTitle id={addressLabelId}>代理地址</FieldTitle>
                      <ToggleGroup
                        aria-labelledby={addressLabelId}
                        variant="outline"
                        className="flex-wrap"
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
                      <Field>
                        <FieldLabel htmlFor={customAddressId}>自定义地址</FieldLabel>
                        <Input
                          id={customAddressId}
                          value={draft.customAddress}
                          placeholder="127.0.0.1:7890"
                          onChange={(event) => state.change({ customAddress: event.target.value })}
                        />
                        <FieldDescription>
                          填写主机和端口（如 127.0.0.1:7890），自动识别 HTTP 与 SOCKS5，暂不支持认证信息。
                        </FieldDescription>
                      </Field>
                    )}
                  </>
                )}
              </FieldGroup>
            </FieldSet>
          )}
        </CardContent>
        {settings.status === "failed" && (
          <CardFooter>
            <Button type="button" variant="outline" onClick={() => void state.load()}>
              重试
            </Button>
          </CardFooter>
        )}
        {settings.status === "invalid" && (
          <CardFooter>
            <Button
              type="button"
              variant="destructive"
              disabled={action === "resetting"}
              aria-busy={action === "resetting"}
              onClick={() => void state.reset()}
            >
              {action === "resetting" && <Spinner data-icon="inline-start" aria-hidden />}
              恢复默认设置
            </Button>
          </CardFooter>
        )}
        {draft && (
          <CardFooter className="flex-col items-stretch gap-3">
            <div className="flex flex-wrap items-center gap-2">
              <Button
                type="submit"
                disabled={action !== null || !dirty}
                aria-busy={action === "saving"}
              >
                {action === "saving" && <Spinner data-icon="inline-start" aria-hidden />}
                {action === "saving" ? "保存中…" : "保存设置"}
              </Button>
              {action === "checking" ? (
                <Button type="button" variant="outline" onClick={state.cancelCheck}>
                  <Spinner data-icon="inline-start" aria-hidden />
                  取消检查
                </Button>
              ) : (
                <Button
                  type="button"
                  variant="outline"
                  disabled={action === "saving"}
                  onClick={() => void state.check()}
                >
                  {dirty ? "测试当前配置" : "检查连接"}
                </Button>
              )}
              {dirty && action === null && (
                <span className="text-xs text-muted-foreground">修改尚未保存</span>
              )}
            </div>
            {checkResult?.status === "success" && (
              <div
                role="status"
                className="flex items-center gap-1.5 text-sm text-muted-foreground"
              >
                <CheckCircle2Icon className="size-4 shrink-0 text-primary" aria-hidden />
                <span>{dirty ? "当前草稿连接测试通过，保存后生效。" : "连接检查通过。"}</span>
              </div>
            )}
            {checkResult?.status === "error" && (
              <Alert variant="destructive">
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
