import { AlertCircleIcon, RefreshCwIcon } from "lucide-react";
import { useId } from "react";

import { Alert, AlertAction, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import {
  Item,
  ItemContent,
  ItemDescription,
  ItemGroup,
  ItemTitle,
} from "@/components/ui/item";
import { Skeleton } from "@/components/ui/skeleton";
import { Spinner } from "@/components/ui/spinner";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import type { SystemProxyInfo, SystemProxyKind, SystemRoute } from "@/mygo";

import { useSystemProxy } from "./system-proxy";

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
  const titleId = useId();
  const { info, error, loading, reload } = useSystemProxy();
  const rows = info ? systemDisplayEntries(info) : [];
  const refreshLabel = loading ? "正在刷新系统代理状态" : "刷新系统代理状态";

  return (
    <div className="@container flex flex-col gap-2">
      <div className="flex items-center justify-between gap-2">
        <span id={titleId} className="text-sm font-medium">当前系统代理</span>
        <Tooltip>
          <TooltipTrigger
            render={
              <Button
                type="button"
                variant="ghost"
                size="icon-sm"
                disabled={loading}
                focusableWhenDisabled
                aria-label={refreshLabel}
                onClick={reload}
              >
                {loading ? <Spinner aria-hidden /> : <RefreshCwIcon aria-hidden />}
              </Button>
            }
          />
          <TooltipContent>{refreshLabel}</TooltipContent>
        </Tooltip>
      </div>
      {error && (
        <Alert variant="destructive">
          <AlertCircleIcon aria-hidden />
          <AlertDescription>
            {info ? `${error} 当前显示上次读取结果。` : error}
          </AlertDescription>
          <AlertAction>
            <Button
              type="button"
              size="sm"
              variant="outline"
              disabled={loading}
              focusableWhenDisabled
              onClick={reload}
            >
              {loading && <Spinner data-icon="inline-start" aria-hidden />}
              重试
            </Button>
          </AlertAction>
        </Alert>
      )}
      {!info && !error ? (
        <div
          className="grid grid-cols-1 gap-3 @sm:grid-cols-2 @lg:grid-cols-3"
          role="status"
          aria-label="正在读取系统代理状态"
        >
          <div className="flex flex-col gap-1.5">
            <Skeleton className="h-4 w-12" />
            <Skeleton className="h-5 w-32" />
          </div>
          <div className="flex flex-col gap-1.5">
            <Skeleton className="h-4 w-12" />
            <Skeleton className="h-5 w-32" />
          </div>
        </div>
      ) : rows.length > 0 ? (
        <ItemGroup
          className="grid grid-cols-1 gap-3 @sm:grid-cols-2 @lg:grid-cols-3"
          aria-labelledby={titleId}
          aria-busy={loading}
        >
          {rows.map(({ name, address }, index) => (
            <Item key={`${name}-${index}`} className="min-w-0 p-0" role="listitem">
              <ItemContent className="min-w-0">
                <ItemDescription>{name}</ItemDescription>
                <ItemTitle className="line-clamp-none">
                  <code className="wrap-anywhere font-normal">{address}</code>
                </ItemTitle>
              </ItemContent>
            </Item>
          ))}
        </ItemGroup>
      ) : info ? (
        <p className="text-sm text-muted-foreground" role="status">
          当前未启用系统代理设置
        </p>
      ) : null}
    </div>
  );
}
