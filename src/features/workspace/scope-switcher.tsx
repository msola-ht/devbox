import { useEffect, useState } from "react";
import {
  ChevronDownIcon,
  ChevronsUpDownIcon,
  CopyIcon,
  FolderIcon,
  FolderOpenIcon,
  FolderPlusIcon,
  GlobeIcon,
  HomeIcon,
} from "lucide-react";
import { isMyGo } from "mygo-runtime";

import { Button } from "@/components/ui/button";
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
import { useCopyText } from "@/hooks/use-copy-text";
import { useLatestRequest } from "@/hooks/use-latest-request";
import { formatPathForDisplay } from "@/lib/utils";

import { getDirectoryDisplayName, useEnvironmentScope } from "./environment-scope";

const globalRadioValue = "__global__";

export function MobileScopeSwitcher() {
  const { isMobile, openMobile } = useSidebar();
  return isMobile && !openMobile ? <ScopeSwitcher placement="header" /> : null;
}

export function ScopeSwitcher({ placement }: { placement: "header" | "sidebar" }) {
  const scope = useEnvironmentScope();
  const { copy } = useCopyText("复制工作区路径失败");
  const { isMobile, openMobile, setOpenMobile, state } = useSidebar();
  const [menuOpen, setMenuOpen] = useState(false);
  const inSidebar = placement === "sidebar";
  const mobileDrawerOpen = inSidebar && isMobile && openMobile;
  const { start: startDismissal, abort: cancelDismissal } = useLatestRequest();
  useEffect(() => {
    if (!mobileDrawerOpen) cancelDismissal();
  }, [mobileDrawerOpen, cancelDismissal]);
  const collapsed = inSidebar && state === "collapsed" && !isMobile;
  const isProjectMode = scope.mode === "project" && Boolean(scope.directory);
  const isDefaultDirectory = (path: string) =>
    Boolean(path && scope.defaultDirectory && path === scope.defaultDirectory);
  const getScopeDirectoryLabel = (path: string) =>
    isDefaultDirectory(path)
      ? "默认工作区"
      : formatPathForDisplay(getDirectoryDisplayName(path));
  const currentDirName = getScopeDirectoryLabel(scope.directory);
  const otherRecents = scope.recentDirectories.filter((item) => item !== scope.directory);

  const canSelectDirectory = isMyGo();
  const hasDefaultDirectoryInList = Boolean(
    scope.defaultDirectory &&
      (scope.directory === scope.defaultDirectory ||
        scope.recentDirectories.includes(scope.defaultDirectory)),
  );
  const showUseDefaultDirectory = canSelectDirectory && !hasDefaultDirectoryInList;
  const showDirectoryActions = isProjectMode && Boolean(scope.directory);
  const hasFooterActions = canSelectDirectory || showDirectoryActions;

  const triggerText = isProjectMode ? currentDirName : "全局环境";
  const triggerLabel = isProjectMode
    ? `当前作用范围：工作区 ${scope.directory}`
    : "当前作用范围：全局环境（本机系统环境）";
  const tooltip = isProjectMode
    ? `当前作用范围：工作区 ${formatPathForDisplay(scope.directory)}`
    : triggerLabel;
  const hideTooltip = menuOpen || isMobile || (inSidebar && !collapsed && !isProjectMode);
  const ScopeIcon = isProjectMode
    ? isDefaultDirectory(scope.directory)
      ? HomeIcon
      : FolderIcon
    : GlobeIcon;
  const TriggerIcon = scope.busy ? Spinner : ScopeIcon;
  const icon = <TriggerIcon data-icon={inSidebar ? undefined : "inline-start"} aria-hidden />;

  const radioValue = isProjectMode ? scope.directory : globalRadioValue;

  function closeMobileSidebar() {
    setMenuOpen(false);
    setOpenMobile(false);
  }

  async function changeDirectory(action: () => Promise<boolean>) {
    const dismissal = mobileDrawerOpen ? startDismissal() : null;
    if (await action() && dismissal && !dismissal.aborted) closeMobileSidebar();
  }

  function handleScopeValueChange(value: string) {
    if (value === globalRadioValue) {
      scope.switchToGlobal();
      if (mobileDrawerOpen) closeMobileSidebar();
    } else {
      void changeDirectory(() => scope.switchToProject(value));
    }
  }

  return (
    <DropdownMenu open={menuOpen} onOpenChange={setMenuOpen}>
      <Tooltip>
        <DropdownMenuTrigger
          aria-busy={scope.busy}
          aria-label={triggerLabel}
          render={
            <TooltipTrigger
              render={
                inSidebar ? (
                  <SidebarMenuButton size="lg" />
                ) : (
                  <Button
                    variant="outline"
                    size="sm"
                    className="min-w-0 shrink max-w-40 sm:max-w-52"
                  />
                )
              }
            />
          }
        >
          {inSidebar ? (
            <>
              <span className="flex size-8 shrink-0 items-center justify-center rounded-lg bg-sidebar-primary text-sidebar-primary-foreground">
                {icon}
              </span>
              <div className="grid min-w-0 flex-1 text-left text-sm leading-tight group-data-[collapsible=icon]:hidden">
                <span className="truncate font-medium">
                  {isProjectMode ? "工作区" : "全局环境"}
                </span>
                <span className="truncate whitespace-pre text-xs text-muted-foreground">
                  {isProjectMode ? currentDirName : "本机系统环境"}
                </span>
              </div>
              <ChevronsUpDownIcon
                className="ml-auto text-muted-foreground group-data-[collapsible=icon]:hidden"
                aria-hidden
              />
            </>
          ) : (
            <>
              {icon}
              <span className="truncate whitespace-pre">{triggerText}</span>
              <ChevronDownIcon data-icon="inline-end" className="text-muted-foreground" aria-hidden />
            </>
          )}
        </DropdownMenuTrigger>
        <TooltipContent
          side={inSidebar ? "right" : "bottom"}
          hidden={hideTooltip}
          className="whitespace-break-spaces wrap-anywhere"
        >
          {tooltip}
        </TooltipContent>
      </Tooltip>
      <DropdownMenuContent
        side={collapsed ? "right" : "bottom"}
        align={inSidebar ? "start" : "end"}
        className="w-72 max-w-(--available-width)"
      >
        <DropdownMenuRadioGroup value={radioValue} onValueChange={handleScopeValueChange}>
          <DropdownMenuGroup>
            <DropdownMenuLabel>{scope.busy ? "作用范围 · 处理中…" : "作用范围"}</DropdownMenuLabel>
            <DropdownMenuRadioItem value={globalRadioValue} label="全局环境" className="py-1.5">
              <GlobeIcon aria-hidden />
              <div className="flex min-w-0 flex-1 flex-col">
                <span className="truncate">全局环境</span>
                <span className="truncate text-xs text-muted-foreground">本机系统环境</span>
              </div>
            </DropdownMenuRadioItem>
            {scope.directory && (
              <DropdownMenuRadioItem value={scope.directory} label={currentDirName} disabled={scope.busy} className="py-1.5">
                {isDefaultDirectory(scope.directory) ? (
                  <HomeIcon aria-hidden />
                ) : (
                  <FolderIcon aria-hidden />
                )}
                <div className="flex min-w-0 flex-1 flex-col">
                  <span className="truncate whitespace-pre">{currentDirName}</span>
                  <span className="whitespace-break-spaces wrap-anywhere text-xs text-muted-foreground">
                    {formatPathForDisplay(scope.directory)}
                  </span>
                </div>
              </DropdownMenuRadioItem>
            )}
          </DropdownMenuGroup>
          {otherRecents.length > 0 && (
            <>
              <DropdownMenuSeparator />
              <DropdownMenuGroup>
                <DropdownMenuLabel>最近目录</DropdownMenuLabel>
                {otherRecents.map((item) => {
                  const name = getScopeDirectoryLabel(item);
                  return (
                    <DropdownMenuRadioItem key={item} value={item} label={name} disabled={scope.busy} className="py-1.5">
                      {isDefaultDirectory(item) ? (
                        <HomeIcon aria-hidden />
                      ) : (
                        <FolderIcon aria-hidden />
                      )}
                      <div className="flex min-w-0 flex-1 flex-col">
                        <span className="truncate whitespace-pre">{name}</span>
                        <span className="whitespace-break-spaces wrap-anywhere text-xs text-muted-foreground">
                          {formatPathForDisplay(item)}
                        </span>
                      </div>
                    </DropdownMenuRadioItem>
                  );
                })}
              </DropdownMenuGroup>
            </>
          )}
        </DropdownMenuRadioGroup>
        {hasFooterActions && (
          <>
            <DropdownMenuSeparator />
            <DropdownMenuGroup>
              {showUseDefaultDirectory && (
                <DropdownMenuItem
                  disabled={scope.busy}
                  onClick={() => void changeDirectory(scope.selectDefaultDirectory)}
                >
                  <HomeIcon aria-hidden />
                  <span>使用默认工作区</span>
                </DropdownMenuItem>
              )}
              {canSelectDirectory && (
                <DropdownMenuItem
                  disabled={scope.busy}
                  onClick={() => void changeDirectory(scope.selectDirectory)}
                >
                  <FolderPlusIcon aria-hidden />
                  <span>选择工作区目录…</span>
                </DropdownMenuItem>
              )}
              {showDirectoryActions && (
                <DropdownMenuItem onClick={() => void copy(scope.directory)}>
                  <CopyIcon aria-hidden />
                  <span>复制工作区路径</span>
                </DropdownMenuItem>
              )}
              {canSelectDirectory && showDirectoryActions && (
                <DropdownMenuItem disabled={scope.busy} onClick={() => void scope.openDirectory()}>
                  <FolderOpenIcon aria-hidden />
                  <span>在文件管理器中打开</span>
                </DropdownMenuItem>
              )}
            </DropdownMenuGroup>
          </>
        )}
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
