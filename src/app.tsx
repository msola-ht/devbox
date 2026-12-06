import { useEffect, type ComponentType } from "react";
import { Navigate, useLocation } from "react-router";

import { appRoutes, isAppPath, saveLastRoute, type AppPath } from "@/app-routes";
import { DevToolsPage } from "@/features/devtools/dev-tools-page";
import { AppSidebar } from "@/features/navigation/app-sidebar";
import { PageBreadcrumb } from "@/features/navigation/page-breadcrumb";
import { ProxyModeSwitcher } from "@/features/settings/proxy-mode-switcher";
import { SettingsPage } from "@/features/settings/settings-page";
import { AppShell } from "@/features/shell/app-shell";
import { ThemeToggle } from "@/features/theme/theme-toggle";
import { EnvironmentScopeProvider } from "@/features/workspace/environment-scope";
import { MobileScopeSwitcher, ScopeSwitcher } from "@/features/workspace/scope-switcher";
import { WorkspacePage } from "@/features/workspace/workspace-page";
import { WorkspaceTerminalButton } from "@/features/workspace/workspace-terminal-button";

const pageComponents: Record<AppPath, ComponentType> = {
  "/": WorkspacePage,
  "/tools": DevToolsPage,
  "/settings": SettingsPage,
};

export function App() {
  const { pathname } = useLocation();

  useEffect(() => {
    if (isAppPath(pathname)) saveLastRoute(pathname);
  }, [pathname]);

  if (!isAppPath(pathname)) return <Navigate to="/" replace />;

  const route = appRoutes[pathname];
  const Page = pageComponents[pathname];

  return (
    <EnvironmentScopeProvider>
      <AppShell
        sidebar={
          <AppSidebar
            header={<ScopeSwitcher placement="sidebar" />}
            footer={<ProxyModeSwitcher />}
          />
        }
        breadcrumb={<PageBreadcrumb items={[...route.parents, route.title]} />}
        headerAction={
          <>
            <MobileScopeSwitcher />
            <WorkspaceTerminalButton />
            <ThemeToggle />
          </>
        }
      >
        <Page />
      </AppShell>
    </EnvironmentScopeProvider>
  );
}
