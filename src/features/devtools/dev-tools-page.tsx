import { isMyGo, runtime } from "mygo-runtime";
import { useCallback, useEffect, useState } from "react";

import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { useLatestRequest } from "@/hooks/use-latest-request";
import { DevToolsService, type InstallChannel, type InstallTool } from "@/mygo";

import { companionTools, requiredToolForInstall } from "./install-policy";
import { ToolCard } from "./tool-card";
import { getDevelopmentToolGroups, type ToolGroupDefinition } from "./tool-catalog";

// Reserve three 1rem gaps when sizing four cards across a row.
const toolRow =
  "flex flex-wrap gap-4 *:flex-1 *:min-w-[min(100%,max(14rem,calc((100%_-_3rem)/4)))]";

const emptyChannels: readonly InstallChannel[] = [];

interface ToolGroupProps extends ToolGroupDefinition {
  channels: ReadonlyMap<InstallTool, readonly InstallChannel[]>;
  recheckRevisions: ReadonlyMap<InstallTool, number>;
  availableTools: ReadonlySet<InstallTool>;
  onInstallSettled: (tool: InstallTool) => void;
  onAvailabilityChange: (tool: InstallTool, available: boolean) => void;
}

function ToolGroup({
  id,
  title,
  tools,
  channels,
  recheckRevisions,
  availableTools,
  onInstallSettled,
  onAvailabilityChange,
}: ToolGroupProps) {
  return (
    <section aria-labelledby={id} className="flex min-w-0 flex-col gap-3">
      <h2 id={id} className="text-sm font-medium">
        {title}
      </h2>
      <div className={toolRow}>
        {tools.map((tool) => {
          const prerequisite = requiredToolForInstall[tool.id];
          return (
            <ToolCard
              key={tool.id}
              {...tool}
              channels={channels.get(tool.id) ?? emptyChannels}
              onInstallSettled={onInstallSettled}
              hideInstallButton={prerequisite !== undefined && !availableTools.has(prerequisite)}
              onAvailabilityChange={onAvailabilityChange}
              recheckRevision={recheckRevisions.get(tool.id) ?? 0}
            />
          );
        })}
      </div>
    </section>
  );
}

export function DevToolsPage() {
  const platform = isMyGo() ? runtime().platform : undefined;
  const groups = getDevelopmentToolGroups(platform);
  const [channels, setChannels] = useState<ReadonlyMap<InstallTool, readonly InstallChannel[]>>(
    () => new Map(),
  );
  const [installOptionsFailed, setInstallOptionsFailed] = useState(false);
  const [loadingInstallOptions, setLoadingInstallOptions] = useState(false);
  const [recheckRevisions, setRecheckRevisions] = useState<ReadonlyMap<InstallTool, number>>(
    () => new Map(),
  );
  const [availableTools, setAvailableTools] = useState<ReadonlySet<InstallTool>>(() => new Set());
  const optionsRequest = useLatestRequest();

  const loadInstallOptions = useCallback(() => {
    if (!platform) return;
    const signal = optionsRequest.start();
    setLoadingInstallOptions(true);
    void DevToolsService.getToolInstallOptions
      .with({ signal })()
      .then((options) => {
        if (signal.aborted) return;
        const grouped = new Map<InstallTool, InstallChannel[]>();
        for (const { tool, channel } of options) {
          const list = grouped.get(tool) ?? [];
          list.push(channel);
          grouped.set(tool, list);
        }
        setChannels(grouped);
        setInstallOptionsFailed(false);
      })
      .catch(() => {
        if (!signal.aborted) setInstallOptionsFailed(true);
      })
      .finally(() => {
        if (!signal.aborted) setLoadingInstallOptions(false);
      });
  }, [optionsRequest, platform]);

  useEffect(() => {
    loadInstallOptions();
  }, [loadInstallOptions]);

  const onInstallSettled = useCallback((tool: InstallTool) => {
    const companion = companionTools[tool];
    if (!companion) return;
    setRecheckRevisions((current) => {
      const next = new Map(current);
      next.set(companion, (next.get(companion) ?? 0) + 1);
      return next;
    });
  }, []);

  const onAvailabilityChange = useCallback((tool: InstallTool, available: boolean) => {
    setAvailableTools((current) => {
      if (current.has(tool) === available) return current;
      const next = new Set(current);
      if (available) next.add(tool);
      else next.delete(tool);
      return next;
    });
  }, []);

  const platformGroups = groups.filter(
    ({ id }) => id === "tools-system-packages" || id === "tools-shells",
  );
  const showTogether = platformGroups.length === 2;
  const otherGroups = showTogether
    ? groups.filter((group) => !platformGroups.includes(group))
    : groups;

  const groupProps = {
    channels,
    recheckRevisions,
    availableTools,
    onInstallSettled,
    onAvailabilityChange,
  };

  return (
    <div className="@container flex flex-col gap-6">
      {installOptionsFailed && (
        <Alert variant="destructive">
          <AlertDescription className="flex flex-wrap items-center gap-2">
            无法读取安装选项。
            <Button
              type="button"
              size="sm"
              variant="outline"
              disabled={loadingInstallOptions}
              focusableWhenDisabled
              onClick={loadInstallOptions}
            >
              {loadingInstallOptions ? "重试中…" : "重试"}
            </Button>
          </AlertDescription>
        </Alert>
      )}
      {showTogether && (
        <div className="grid items-start gap-6 @min-[30rem]:grid-cols-2">
          {platformGroups.map((group) => (
            <ToolGroup key={group.id} {...group} {...groupProps} />
          ))}
        </div>
      )}
      {otherGroups.map((group) => (
        <ToolGroup key={group.id} {...group} {...groupProps} />
      ))}
    </div>
  );
}
