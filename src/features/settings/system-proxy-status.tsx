import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Field, FieldDescription, FieldGroup, FieldTitle } from "@/components/ui/field";
import type { SystemProxyInfo, SystemProxyKind, SystemRoute } from "@/mygo";

import { useSystemProxy } from "./use-system-proxy";

const systemProxyNames: Record<SystemProxyKind, string> = {
  http: "HTTP",
  https: "HTTPS",
  socks: "SOCKS",
  auto_config: "自动配置",
  auto_discovery: "自动发现",
};

function isAutomatic(kind: SystemProxyKind) {
  return kind === "auto_config" || kind === "auto_discovery";
}

function routeLabel(route: SystemRoute) {
  switch (route.status) {
    case "direct":
      return "直连";
    case "error":
      return "解析失败";
    case "proxy":
      return `${route.protocol}://${route.address}`;
  }
}

function systemDisplayEntries(info: SystemProxyInfo) {
  const rows = info.settings.map(({ kind, address }) => ({
    name: systemProxyNames[kind],
    address: isAutomatic(kind) ? "已开启" : address || "地址不可用",
  }));
  const showAllRoutes =
    !info.settingsAvailable || info.settings.some(({ kind }) => isAutomatic(kind));
  const socks = info.settings.find(({ kind }) => kind === "socks");

  for (const [kind, route] of [["http", info.http], ["https", info.https]] as const) {
    const configured = info.settings.find((entry) => entry.kind === kind) ?? socks;
    const duplicate = configured
      ? route.status === "proxy" &&
        route.protocol === (configured.kind === "socks" ? "socks5" : "http") &&
        route.address === configured.address
      : route.status === "direct";
    if (showAllRoutes || !duplicate) {
      rows.push({ name: `应用 ${systemProxyNames[kind]}`, address: routeLabel(route) });
    }
  }
  return rows;
}

export function SystemProxyStatus() {
  const { info, error, loading, reload } = useSystemProxy();
  const rows = info ? systemDisplayEntries(info) : [];

  return (
    <div className="@container flex flex-col gap-2">
      {error && (
        <Alert variant="destructive">
          <AlertDescription className="flex flex-wrap items-center gap-2">
            {error}
            <Button type="button" size="sm" variant="outline" disabled={loading} onClick={reload}>
              重试
            </Button>
          </AlertDescription>
        </Alert>
      )}
      {rows.length > 0 ? (
        <FieldGroup
          className="grid grid-cols-1 @sm:grid-cols-2 @lg:grid-cols-3"
          aria-live="polite"
          aria-busy={loading}
        >
          {rows.map(({ name, address }) => (
            <Field key={name} className="min-w-0">
              <FieldTitle>{name}</FieldTitle>
              <FieldDescription className="wrap-anywhere">{address}</FieldDescription>
            </Field>
          ))}
        </FieldGroup>
      ) : (
        !error && (
          <FieldDescription role="status">{info ? "未设置" : "读取中…"}</FieldDescription>
        )
      )}
    </div>
  );
}
