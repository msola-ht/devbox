import type { ReactNode } from "react";

import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuItem,
  SidebarRail,
  SidebarSeparator,
} from "@/components/ui/sidebar";
import { NavMain } from "@/features/navigation/nav-main";

import { navigationData } from "./data";

interface AppSidebarProps {
  header?: ReactNode;
  footer?: ReactNode;
}

export function AppSidebar({ header, footer }: AppSidebarProps) {
  return (
    <Sidebar collapsible="icon">
      {header && (
        <SidebarHeader>
          <SidebarMenu>
            <SidebarMenuItem>{header}</SidebarMenuItem>
          </SidebarMenu>
        </SidebarHeader>
      )}
      <SidebarContent>
        <NavMain items={navigationData} />
      </SidebarContent>
      {footer && (
        <>
          <SidebarSeparator />
          <SidebarFooter>
            <SidebarMenu>
              <SidebarMenuItem>{footer}</SidebarMenuItem>
            </SidebarMenu>
          </SidebarFooter>
        </>
      )}
      <SidebarRail />
    </Sidebar>
  );
}
