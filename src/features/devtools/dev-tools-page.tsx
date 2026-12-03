import { FolderIcon, RefreshCwIcon } from "lucide-react";
import { isMyGo, runtime } from "mygo-runtime";
import { useCallback, useEffect, useState } from "react";

import { TruncatedPath } from "@/components/truncated-path";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Separator } from "@/components/ui/separator";
import { Spinner } from "@/components/ui/spinner";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import { useEnvironmentScope } from "@/features/workspace/environment-scope";
import { useLatestRequest } from "@/hooks/use-latest-request";
import { DevToolsService, type InstallChannel, type InstallTool } from "@/mygo";

import { getCompanionTool, getPrerequisite } from "./install-policy";
import { ToolCard } from "./tool-card";
import { getDevelopmentToolGroups, type ToolGroupDefinition } from "./tool-catalog";

// Reserve three 1rem gaps when sizing four cards across a row.
const toolRow =
  "flex flex-wrap gap-4 *:flex-1 *:min-w-[min(100%,max(14rem,calc((100%_-_3rem)/4)))]";

const emptyChannels: readonly InstallChannel[] = [];

interface ToolGroupProps extends ToolGroupDefinition {
  activeProject: string;
  channels: ReadonlyMap<InstallTool, readonly InstallChannel[]>;
  recheckRevisions: ReadonlyMap<InstallTool, number>;
  refreshAllRevision: number;
  availableTools: ReadonlySet<InstallTool>;
  onInstallSettled: (tool: InstallTool) => void;
  onAvailabilityChange: (tool: InstallTool, available: boolean) => void;
  onDetectingChange: (tool: InstallTool, detecting: boolean) => void;
}

function ToolGroup({
  id,
  title,
  tools,
  activeProject,
  channels,
  recheckRevisions,
  refreshAllRevision,
  availableTools,
  onInstallSettled,
  onAvailabilityChange,
  onDetectingChange,
}: ToolGroupProps) {
  return (
    <section aria-labelledby={id} className="flex min-w-0 flex-col gap-3">
      <h2 id={id} className="text-sm font-medium">
        {title}
      </h2>
      <div className={toolRow}>
        {tools.map((tool) => {
          const prerequisite = getPrerequisite(tool.id);
          return (
            <ToolCard
              key={tool.id}
              {...tool}
              activeProject={activeProject}
              channels={channels.get(tool.id) ?? emptyChannels}
              onInstallSettled={onInstallSettled}
              prerequisiteMissing={
                prerequisite !== undefined && !availableTools.has(prerequisite.tool)
              }
              onAvailabilityChange={onAvailabilityChange}
              onDetectingChange={onDetectingChange}
              recheckRevision={recheckRevisions.get(tool.id) ?? 0}
              refreshAllRevision={refreshAllRevision}
            />
          );
        })}
      </div>
    </section>
  );
}

export function DevToolsPage() {
  const scope = useEnvironmentScope();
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
  const [refreshAllRevision, setRefreshAllRevision] = useState(0);
  const [availableTools, setAvailableTools] = useState<ReadonlySet<InstallTool>>(() => new Set());
  const [detectingTools, setDetectingTools] = useState<ReadonlySet<InstallTool>>(() => new Set());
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
    const companion = getCompanionTool(tool);
    if (!companion) return;
    setRecheckRevisions((current) => {
      const next = new Map(current);
      next.set(companion, (next.get(companion) ?? 0) + 1);
      return next;
    });
  }, []);

  const refreshAll = useCallback(() => {
    setRefreshAllRevision((value) => value + 1);
    if (installOptionsFailed) loadInstallOptions();
  }, [installOptionsFailed, loadInstallOptions]);

  const onAvailabilityChange = useCallback((tool: InstallTool, available: boolean) => {
    setAvailableTools((current) => {
      if (current.has(tool) === available) return current;
      const next = new Set(current);
      if (available) next.add(tool);
      else next.delete(tool);
      return next;
    });
  }, []);

  const onDetectingChange = useCallback((tool: InstallTool, detecting: boolean) => {
    setDetectingTools((current) => {
      if (current.has(tool) === detecting) return current;
      const next = new Set(current);
      if (detecting) next.add(tool);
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

  const totalTools = groups.reduce((sum, group) => sum + group.tools.length, 0);
  const readyTools = groups.reduce(
    (sum, group) => sum + group.tools.filter((tool) => availableTools.has(tool.id)).length,
    0,
  );
  const detectingAny = detectingTools.size > 0;

  const groupProps = {
    activeProject: scope.activeProject,
    channels,
    recheckRevisions,
    refreshAllRevision,
    availableTools,
    onInstallSettled,
    onAvailabilityChange,
    onDetectingChange,
  };

  return (
    <div className="@container flex flex-col gap-6">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="flex min-w-0 flex-1 flex-wrap items-center gap-x-2.5 gap-y-1 text-sm text-muted-foreground sm:flex-nowrap">
          <p className="shrink-0">
            {detectingAny && readyTools === 0
              ? `正在检测 ${totalTools} 项工具…`
              : `已就绪 ${readyTools} / ${totalTools} 项工具`}
          </p>
          {scope.mode === "project" && scope.activeProject && (
            <>
              <Separator
                orientation="vertical"
                className="hidden h-3.5 data-[orientation=vertical]:self-center sm:block"
              />
              <div className="flex min-w-0 items-center gap-1.5">
                <Tooltip>
                  <TooltipTrigger
                    render={
                      <span
                        className="inline-flex shrink-0 items-center gap-1 text-foreground"
                        tabIndex={0}
                      />
                    }
                  >
                    <FolderIcon className="size-3.5 text-muted-foreground" aria-hidden />
                    <span>指定目录</span>
                  </TooltipTrigger>
                  <TooltipContent>
                    支持隔离的工具将按目录管理（目录安装接入中，当前显示全局检测结果），其余工具沿用全局
                  </TooltipContent>
                </Tooltip>
                <TruncatedPath path={scope.activeProject} copyable />
              </div>
            </>
          )}
        </div>
        <Button
          type="button"
          size="sm"
          variant="outline"
          disabled={detectingAny}
          focusableWhenDisabled
          onClick={refreshAll}
        >
          {detectingAny ? (
            <Spinner data-icon="inline-start" aria-hidden />
          ) : (
            <RefreshCwIcon data-icon="inline-start" aria-hidden />
          )}
          {detectingAny ? "检测中…" : "全部刷新"}
        </Button>
      </div>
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
