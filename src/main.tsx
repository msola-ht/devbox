import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { HashRouter } from "react-router";

import { Toaster } from "@/components/ui/toast";
import { ProxyConfigProvider } from "@/features/settings/proxy-config";
import { SystemProxyProvider } from "@/features/settings/system-proxy";
import { TerminalPreferenceProvider } from "@/features/workspace/terminal-preference";
import { App } from "./app";
import { restoreLastRoute } from "./app-routes";
import "./style.css";

restoreLastRoute();

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <HashRouter>
      <ProxyConfigProvider>
        <SystemProxyProvider>
          <TerminalPreferenceProvider>
            <App />
          </TerminalPreferenceProvider>
        </SystemProxyProvider>
      </ProxyConfigProvider>
      <Toaster />
    </HashRouter>
  </StrictMode>,
);
