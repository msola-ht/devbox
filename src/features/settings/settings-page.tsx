import { ProxySettingsCard } from "@/features/settings/proxy-settings-card";
import { TerminalSettingsCard } from "@/features/settings/terminal-settings-card";
import { useEnvironmentScope } from "@/features/workspace/environment-scope";

export function SettingsPage() {
  const { supportsWorkspaceTerminal } = useEnvironmentScope();

  return (
    <div className="flex flex-col gap-4">
      <ProxySettingsCard />
      {supportsWorkspaceTerminal && <TerminalSettingsCard />}
    </div>
  );
}
