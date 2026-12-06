import { isMyGo, runtime } from "mygo-runtime";
import { useState, type ReactNode } from "react";

import { Separator } from "@/components/ui/separator";
import {
  SidebarInset,
  SidebarProvider,
  SidebarTrigger,
  useSidebar,
} from "@/components/ui/sidebar";
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from "@/components/ui/tooltip";
import { getStoredValue, setStoredValue } from "@/lib/storage";

const sidebarOpenKey = "devbox:sidebar-open";

function getSidebarShortcutLabel() {
  const isMac = isMyGo()
    ? runtime().platform === "darwin"
    : typeof navigator !== "undefined" && /mac/i.test(navigator.platform);
  return isMac ? "⌘B" : "Ctrl+B";
}

function SidebarToggleButton() {
  const { isMobile, open, openMobile } = useSidebar();
  const isExpanded = isMobile ? openMobile : open;
  const label = isMobile
    ? openMobile
      ? "关闭侧边栏"
      : "打开侧边栏"
    : open
      ? "折叠侧边栏"
      : "展开侧边栏";
  const tooltipLabel = isMobile ? label : `${label} (${getSidebarShortcutLabel()})`;

  return (
    <Tooltip>
      <TooltipTrigger
        render={
          <SidebarTrigger
            className="-ml-1"
            aria-label={label}
            aria-expanded={isExpanded}
          />
        }
      />
      <TooltipContent side="bottom">{tooltipLabel}</TooltipContent>
    </Tooltip>
  );
}

interface AppShellProps {
  sidebar: ReactNode;
  breadcrumb: ReactNode;
  headerAction?: ReactNode;
  children: ReactNode;
}

export function AppShell({ sidebar, breadcrumb, headerAction, children }: AppShellProps) {
  const [sidebarOpen, setSidebarOpen] = useState(
    () => getStoredValue(sidebarOpenKey) !== "false",
  );

  function handleSidebarOpenChange(open: boolean) {
    setSidebarOpen(open);
    setStoredValue(sidebarOpenKey, String(open));
  }

  return (
    <TooltipProvider>
      <SidebarProvider open={sidebarOpen} onOpenChange={handleSidebarOpenChange}>
        {sidebar}
        <SidebarInset>
          <header className="flex h-16 shrink-0 items-center gap-2 border-b transition-[width,height] ease-linear group-has-data-[collapsible=icon]/sidebar-wrapper:h-12">
            <div className="flex w-full items-center gap-2 px-4">
              <SidebarToggleButton />
              <Separator
                orientation="vertical"
                className="mr-2 h-4 data-[orientation=vertical]:self-center"
              />
              {breadcrumb}
              {headerAction && (
                <div className="ml-auto flex min-w-0 items-center gap-2">{headerAction}</div>
              )}
            </div>
          </header>
          <div className="flex min-w-0 flex-1 flex-col p-4">{children}</div>
        </SidebarInset>
      </SidebarProvider>
    </TooltipProvider>
  );
}
