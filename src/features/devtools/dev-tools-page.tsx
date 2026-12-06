import { AlertCircleIcon, FolderIcon, FolderOpenIcon, RefreshCwIcon } from "lucide-react";
import { isMyGo, runtime } from "mygo-runtime";
import { useCallback, useEffect, useState } from "react";

import { TruncatedPath } from "@/components/truncated-path";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader } from "@/components/ui/card";
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from "@/components/ui/empty";
import { Separator } from "@/components/ui/separator";
import { Skeleton } from "@/components/ui/skeleton";
import { Spinner } from "@/components/ui/spinner";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import { useEnvironmentScope } from "@/features/workspace/environment-scope";
import { useLatestRequest } from "@/hooks/use-latest-request";
import { DevToolsService, type InstallChannel, type InstallTool } from "@/mygo";

import { getCompanionTool, getPrerequisite } from "./install-policy";
import { ToolCard } from "./tool-card";
import {
  buildToolScopeKey,
  getDevelopmentToolGroups,
  type ToolGroupDefinition,
} from "./tool-catalog";

// Reserve three 1rem gaps when sizing four cards across a row.
const toolRow =
  "flex flex-wrap gap-4 *:flex-1 *:min-w-[min(100%,max(14rem,calc((100%_-_3rem)/4)))]";

const emptyChannels: readonly InstallChannel[] = [];

interface ToolGroupProps extends ToolGroupDefinition {
  activeProject: string;
  channels: ReadonlyMap<InstallTool, readonly InstallChannel[]>;
  scopedChannels: ReadonlyMap<InstallTool, readonly InstallChannel[]>;
  recheckRevisions: ReadonlyMap<string, number>;
  refreshAllRevision: number;
  availableTools: ReadonlySet<InstallTool>;
  onCompanionRecheck: (tool: InstallTool, project: string) => void;
  onAvailabilityChange: (tool: InstallTool, available: boolean) => void;
  onDetectingChange: (tool: InstallTool, detecting: boolean) => void;
}

function ToolGroup({
  id,
  title,
  tools,
  activeProject,
  channels,
  scopedChannels,
  recheckRevisions,
  refreshAllRevision,
  availableTools,
  onCompanionRecheck,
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
          const toolScopedChannels = scopedChannels.get(tool.id);
          const useScoped = Boolean(
            activeProject && (tool.scopedDetection === "always" || toolScopedChannels?.length),
          );
          const scopedProject = useScoped ? activeProject : "";
          const key = buildToolScopeKey(tool.id, scopedProject);
          return (
            <ToolCard
              key={key}
              {...tool}
              scopedProject={scopedProject}
              inProjectScope={Boolean(activeProject)}
              channels={(useScoped ? toolScopedChannels : channels.get(tool.id)) ?? emptyChannels}
              onCompanionRecheck={onCompanionRecheck}
              prerequisiteMissing={
                !useScoped && prerequisite !== undefined && !availableTools.has(prerequisite.tool)
              }
              onAvailabilityChange={onAvailabilityChange}
              onDetectingChange={onDetectingChange}
              recheckRevision={recheckRevisions.get(key) ?? 0}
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
  const [scopedChannels, setScopedChannels] = useState<
    ReadonlyMap<InstallTool, readonly InstallChannel[]>
  >(() => new Map());
  const [installOptionsFailed, setInstallOptionsFailed] = useState(false);
  const [loadingInstallOptions, setLoadingInstallOptions] = useState(() => Boolean(platform));
  const [optionsResolved, setOptionsResolved] = useState(() => !platform);
  const [recheckRevisions, setRecheckRevisions] = useState<ReadonlyMap<string, number>>(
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
    void Promise.all([
      DevToolsService.getToolInstallOptions.with({ signal })(),
      DevToolsService.getScopedToolInstallOptions.with({ signal })(),
    ])
      .then(([globalOptions, scopedOptions]) => {
        if (signal.aborted) return;
        const groupOptions = (options: readonly { tool: InstallTool; channel: InstallChannel }[]) => {
          const grouped = new Map<InstallTool, InstallChannel[]>();
          for (const { tool, channel } of options) {
            const list = grouped.get(tool) ?? [];
            list.push(channel);
            grouped.set(tool, list);
          }
          return grouped;
        };
        setChannels(groupOptions(globalOptions));
        setScopedChannels(groupOptions(scopedOptions));
        setOptionsResolved(true);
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

  const onCompanionRecheck = useCallback((tool: InstallTool, project: string) => {
    const companion = getCompanionTool(tool, Boolean(project));
    if (!companion) return;
    const key = buildToolScopeKey(companion, project);
    setRecheckRevisions((current) => {
      const next = new Map(current);
      next.set(key, (next.get(key) ?? 0) + 1);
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

  const pairedGroups = groups.filter(({ paired }) => paired);
  const showTogether = pairedGroups.length === 2;
  const otherGroups = showTogether
    ? groups.filter((group) => !pairedGroups.includes(group))
    : groups;

  const isProjectScope = scope.mode === "project" && Boolean(scope.activeProject);
  const waitingForProjectOptions = isProjectScope && !optionsResolved;

  const alwaysScopedGroups = groups
    .map((group) => ({
      ...group,
      tools: group.tools.filter(({ scopedDetection }) => scopedDetection === "always"),
    }))
    .filter(({ tools }) => tools.length > 0);
  const hasAlwaysScopedTools = alwaysScopedGroups.length > 0;

  const totalTools = groups.reduce((sum, group) => sum + group.tools.length, 0);
  const readyTools = groups.reduce(
    (sum, group) => sum + group.tools.filter((tool) => availableTools.has(tool.id)).length,
    0,
  );
  const detectingAny = detectingTools.size > 0;

  const groupProps = {
    activeProject: scope.activeProject,
    channels,
    scopedChannels,
    recheckRevisions,
    refreshAllRevision,
    availableTools,
    onCompanionRecheck,
    onAvailabilityChange,
    onDetectingChange,
  };

  const summaryStatusText = waitingForProjectOptions
    ? installOptionsFailed && !loadingInstallOptions
      ? hasAlwaysScopedTools
        ? "工作区安装选项读取失败，仅显示支持离线管理的工具"
        : "无法读取工作区工具信息"
      : "正在读取工作区工具信息…"
    : detectingAny
      ? readyTools > 0
        ? `正在检测…（已就绪 ${readyTools} / ${totalTools}）`
        : `正在检测 ${totalTools} 项工具…`
      : `已就绪 ${readyTools} / ${totalTools} 项工具`;

  return (
    <div className="@container flex flex-col gap-6">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="flex min-w-0 flex-1 flex-wrap items-center gap-x-2.5 gap-y-1 text-sm text-muted-foreground @sm:flex-nowrap">
          <p className="shrink-0">{summaryStatusText}</p>
          {isProjectScope && (
            <>
              <Separator
                orientation="vertical"
                className="hidden h-3.5 data-[orientation=vertical]:self-center @sm:block"
              />
              <div className="flex min-w-0 items-center gap-1.5">
                <FolderIcon className="size-3.5 shrink-0 text-muted-foreground" aria-hidden />
                <TruncatedPath path={scope.activeProject} copyable />
                {isMyGo() && (
                  <Tooltip>
                    <TooltipTrigger
                      render={
                        <Button
                          type="button"
                          variant="ghost"
                          size="icon-xs"
                          className="shrink-0"
                          disabled={scope.busy}
                          focusableWhenDisabled
                          aria-label="在文件管理器中打开当前目录"
                          onClick={() => void scope.openDirectory()}
                        />
                      }
                    >
                      <FolderOpenIcon aria-hidden />
                    </TooltipTrigger>
                    <TooltipContent>在文件管理器中打开</TooltipContent>
                  </Tooltip>
                )}
              </div>
            </>
          )}
        </div>
        {(!waitingForProjectOptions || hasAlwaysScopedTools) && (
          <Button
            type="button"
            size="sm"
            variant="outline"
            disabled={detectingAny || loadingInstallOptions}
            focusableWhenDisabled
            onClick={refreshAll}
          >
            {detectingAny || loadingInstallOptions ? (
              <Spinner data-icon="inline-start" aria-hidden />
            ) : (
              <RefreshCwIcon data-icon="inline-start" aria-hidden />
            )}
            {detectingAny || loadingInstallOptions ? "检测中…" : "全部刷新"}
          </Button>
        )}
      </div>

      {installOptionsFailed && (!waitingForProjectOptions || hasAlwaysScopedTools) && (
        <Alert variant="destructive">
          <AlertCircleIcon aria-hidden />
          <AlertDescription className="flex min-w-0 flex-wrap items-center justify-between gap-2 wrap-anywhere">
            <span>
              {waitingForProjectOptions
                ? "无法读取工作区工具安装选项，当前仅显示支持离线管理的工具。"
                : "无法读取安装选项。"}
            </span>
            <Button
              type="button"
              size="sm"
              variant="outline"
              disabled={loadingInstallOptions}
              focusableWhenDisabled
              onClick={loadInstallOptions}
            >
              {loadingInstallOptions && <Spinner data-icon="inline-start" aria-hidden />}
              {loadingInstallOptions ? "重试中…" : "重试"}
            </Button>
          </AlertDescription>
        </Alert>
      )}

      {waitingForProjectOptions && loadingInstallOptions && !hasAlwaysScopedTools && (
        <div className={toolRow} role="status" aria-label="正在读取工作区工具信息">
          {Array.from({ length: Math.min(totalTools, 4) }, (_, index) => (
            <Card key={index}>
              <CardHeader>
                <Skeleton className="h-5 w-28" />
              </CardHeader>
              <CardContent>
                <Skeleton className="h-4 w-3/4" />
              </CardContent>
            </Card>
          ))}
        </div>
      )}

      {waitingForProjectOptions &&
        installOptionsFailed &&
        !loadingInstallOptions &&
        !hasAlwaysScopedTools && (
          <Empty className="border">
            <EmptyHeader>
              <EmptyMedia variant="icon">
                <AlertCircleIcon aria-hidden />
              </EmptyMedia>
              <EmptyTitle>无法读取工作区工具安装选项</EmptyTitle>
              <EmptyDescription>
                暂时无法获取当前工作区支持的安装方式，请重试。
              </EmptyDescription>
            </EmptyHeader>
            <EmptyContent>
              <Button
                type="button"
                size="sm"
                variant="outline"
                disabled={loadingInstallOptions}
                focusableWhenDisabled
                onClick={loadInstallOptions}
              >
                {loadingInstallOptions ? (
                  <Spinner data-icon="inline-start" aria-hidden />
                ) : (
                  <RefreshCwIcon data-icon="inline-start" aria-hidden />
                )}
                重试
              </Button>
            </EmptyContent>
          </Empty>
        )}

      {!waitingForProjectOptions && showTogether && (
        <div className="grid items-start gap-6 @min-[30rem]:grid-cols-2">
          {pairedGroups.map((group) => (
            <ToolGroup key={group.id} {...group} {...groupProps} />
          ))}
        </div>
      )}

      {(waitingForProjectOptions ? alwaysScopedGroups : otherGroups).map((group) => (
        <ToolGroup key={group.id} {...group} {...groupProps} />
      ))}
    </div>
  );
}
