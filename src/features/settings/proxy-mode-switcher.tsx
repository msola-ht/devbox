import { useState } from "react";
import { AlertCircleIcon, ChevronsUpDownIcon, NetworkIcon, RefreshCwIcon, Settings2Icon, UnplugIcon } from "lucide-react";
import { Link, useLocation } from "react-router";

import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { SidebarMenuButton, useSidebar } from "@/components/ui/sidebar";
import { Spinner } from "@/components/ui/spinner";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import { cn } from "@/lib/utils";

import { proxyModes, useProxyConfig } from "./proxy-config";
import { useSystemProxy } from "./system-proxy";

function SystemProxyAddress() {
  const { info, error } = useSystemProxy();
  const configured = (["https", "http", "socks"] as const)
    .map((kind) => info?.settings.find((entry) => entry.kind === kind && entry.address))
    .find((entry) => entry);
  const hasAutoConfig = info?.settings.some(
    ({ kind }) => kind === "auto_config" || kind === "auto_discovery",
  );
  const hasRouteError = info?.https.status === "error" || info?.http.status === "error";

  let label: string;
  if (info?.https.status === "proxy") {
    label = `HTTPS：${info.https.address}`;
  } else if (info?.http.status === "proxy") {
    label = `HTTP：${info.http.address}`;
  } else if (configured) {
    const route = hasRouteError ? "无法判断路由" : "当前直连";
    label = `${route} · 系统已配置：${configured.address}`;
  } else if (hasRouteError) {
    label = "无法判断当前连接方式";
  } else if (info) {
    label = hasAutoConfig
      ? "已开启自动配置，当前直连"
      : info.settingsAvailable && info.settings.length === 0
        ? "未启用系统代理，当前直连"
        : "当前直连";
  } else {
    label = error ? "地址不可用" : "读取中…";
  }

  return (
    <span className="wrap-anywhere text-xs text-muted-foreground">
      {info && error ? `上次：${label}` : label}
    </span>
  );
}

export function ProxyModeSwitcher() {
  const { pathname } = useLocation();
  const { config, writeAction, load, write } = useProxyConfig();
  const { isMobile, setOpenMobile, state } = useSidebar();
  const [menuOpen, setMenuOpen] = useState(false);
  const collapsed = state === "collapsed" && !isMobile;
  const inSettings = pathname === "/settings";
  const saved = config.status === "ready" ? config.saved : null;
  const currentMode = proxyModes.find(({ value }) => value === saved?.mode);
  const busy = config.status === "loading" || writeAction !== null;
  const label = currentMode?.label
    ?? (config.status === "loading"
      ? "正在读取代理模式…"
      : config.status === "invalid"
        ? "代理设置无效"
        : "代理模式不可用");
  const tooltip = currentMode
    ? saved?.mode === "manual"
      ? `代理模式：${currentMode.label}（${saved.manual.address}）`
      : `代理模式：${currentMode.label}`
    : label;
  const isError = config.status === "failed" || config.status === "invalid";
  const subtitle = saved
    ? saved.mode === "manual"
      ? saved.manual.address
      : saved.mode === "system"
        ? "跟随系统设置"
        : "不使用代理"
    : config.status === "loading"
      ? "请稍候"
      : config.status === "invalid"
        ? "需恢复默认设置"
        : "点击重试或前往设置";
  const groupLabel = writeAction === "saving"
    ? "代理模式 · 保存中…"
    : writeAction === "resetting"
      ? "代理模式 · 恢复中…"
      : "代理模式";

  function changeMode(value: string) {
    const option = proxyModes.find((item) => item.value === value);
    if (saved && !writeAction && option && option.value !== saved.mode) {
      if (isMobile) setOpenMobile(false);
      void write(
        { ...saved, mode: option.value },
        {
          title: `已切换为${option.label}`,
          description: option.value === "manual" ? saved.manual.address : undefined,
        },
      );
    }
  }

  const hideTooltip = menuOpen || isMobile || (!collapsed && saved?.mode !== "manual");

  return (
    <DropdownMenu open={menuOpen} onOpenChange={setMenuOpen}>
      <Tooltip>
        <DropdownMenuTrigger
          aria-busy={busy}
          aria-label={currentMode ? `切换代理模式，当前为${label}` : label}
          render={<TooltipTrigger render={<SidebarMenuButton size="lg" />} />}
        >
          <span
            className={cn(
              "flex size-8 shrink-0 items-center justify-center rounded-lg border border-sidebar-border",
              isError
                ? "bg-destructive/10 text-destructive"
                : "bg-sidebar text-sidebar-foreground",
            )}
          >
            {busy ? (
              <Spinner aria-hidden />
            ) : isError ? (
              <AlertCircleIcon aria-hidden />
            ) : saved?.mode === "direct" ? (
              <UnplugIcon aria-hidden />
            ) : (
              <NetworkIcon aria-hidden />
            )}
          </span>
          <div className="grid min-w-0 flex-1 text-left text-sm leading-tight group-data-[collapsible=icon]:hidden">
            <span className="truncate font-medium">{label}</span>
            <span className="truncate text-xs text-muted-foreground">{subtitle}</span>
          </div>
          <ChevronsUpDownIcon
            className="ml-auto text-muted-foreground group-data-[collapsible=icon]:hidden"
            aria-hidden
          />
        </DropdownMenuTrigger>
        <TooltipContent side="right" hidden={hideTooltip} className="wrap-anywhere">
          {tooltip}
        </TooltipContent>
      </Tooltip>
      <DropdownMenuContent
        side={collapsed ? "right" : "top"}
        align={collapsed ? "end" : "start"}
        className="w-64 max-w-(--available-width)"
      >
        {config.status === "ready" ? (
          <DropdownMenuRadioGroup value={config.saved.mode} onValueChange={changeMode} disabled={writeAction !== null}>
            <DropdownMenuGroup>
              <DropdownMenuLabel>{groupLabel}</DropdownMenuLabel>
              {proxyModes.map(({ value, label: optionLabel }) => (
                <DropdownMenuRadioItem key={value} value={value} label={optionLabel} className="py-1.5">
                  <span className="flex min-w-0 flex-1 flex-col">
                    <span>{optionLabel}</span>
                    {value === "system" && menuOpen && <SystemProxyAddress />}
                    {value === "manual" && (
                      <span className="wrap-anywhere text-xs text-muted-foreground">{config.saved.manual.address}</span>
                    )}
                  </span>
                </DropdownMenuRadioItem>
              ))}
            </DropdownMenuGroup>
          </DropdownMenuRadioGroup>
        ) : (
          <DropdownMenuGroup>
            <DropdownMenuLabel>代理模式</DropdownMenuLabel>
            <p className="wrap-anywhere px-1.5 py-1.5 text-xs text-muted-foreground">
              {config.status === "loading"
                ? "正在读取代理设置…"
                : config.status === "invalid"
                  ? inSettings
                    ? "代理设置文件无效，请在当前页恢复默认设置。"
                    : "代理设置文件无效，请前往设置页恢复默认设置。"
                  : config.error}
            </p>
            {(config.status === "failed" || (config.status === "invalid" && inSettings)) && (
              <DropdownMenuItem onClick={() => void load()}>
                <RefreshCwIcon aria-hidden />
                重试读取
              </DropdownMenuItem>
            )}
          </DropdownMenuGroup>
        )}
        {!inSettings && (
          <>
            <DropdownMenuSeparator />
            <DropdownMenuGroup>
              <DropdownMenuItem render={<Link to="/settings" onClick={() => setOpenMobile(false)} />}>
                <Settings2Icon aria-hidden />
                代理设置
              </DropdownMenuItem>
            </DropdownMenuGroup>
          </>
        )}
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
