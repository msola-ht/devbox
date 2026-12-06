import { AlertCircleIcon, InfoIcon, RefreshCwIcon } from "lucide-react";
import { isMyGo, type CallOptions, type Cancellable } from "mygo-runtime";
import { useCallback, useEffect, useMemo, useRef } from "react";

import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardAction,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { Spinner } from "@/components/ui/spinner";
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip";

import { useRefreshable } from "@/hooks/use-refreshable";
import { cn } from "@/lib/utils";
import { DevToolsService, events, type InstallChannel, type InstallTool, type ToolDetection } from "@/mygo";

import {
  getPrimaryToolResult,
  type BundledWorkspaceConfig,
  type ToolDefinition,
} from "./tool-catalog";
import { ToolInstallAction } from "./tool-install-action";
import { ToolPathAction } from "./tool-path-action";
import { statusLabels, ToolResult, ToolResultsDialog } from "./tool-results";

interface ToolCardProps {
  id: InstallTool;
  name: string;
  description: string;
  scopedProject?: string;
  inProjectScope?: boolean;
  scopedPanel?: ToolDefinition["scopedPanel"];
  showExecutionBlockedVersion?: boolean;
  copyableAvailablePath?: boolean;
  bundledInWorkspace?: BundledWorkspaceConfig;
  sharedRuntimeLabel?: string;
  watchScopedToolEvents?: readonly InstallTool[];
  detect: Cancellable<[boolean], ToolDetection[]>;
  channels: readonly InstallChannel[];
  recheckRevision: number;
  refreshAllRevision: number;
  onCompanionRecheck: (tool: InstallTool, project: string) => void;
  prerequisiteMissing: boolean;
  onAvailabilityChange?: (tool: InstallTool, available: boolean) => void;
  onDetectingChange?: (tool: InstallTool, detecting: boolean) => void;
}

export function ToolCard({
  id,
  name,
  description,
  scopedProject = "",
  inProjectScope = false,
  scopedPanel,
  showExecutionBlockedVersion = false,
  copyableAvailablePath = false,
  bundledInWorkspace,
  sharedRuntimeLabel,
  watchScopedToolEvents,
  detect,
  channels,
  recheckRevision,
  refreshAllRevision,
  onCompanionRecheck,
  prerequisiteMissing,
  onAvailabilityChange,
  onDetectingChange,
}: ToolCardProps) {
  const effectiveDetect = useMemo<Cancellable<[boolean], ToolDetection[]>>(() => {
    if (!scopedProject) return detect;
    const run = (refresh: boolean) => DevToolsService.detectScopedTool(id, scopedProject, refresh);
    run.with = (options: CallOptions) => (refresh: boolean) =>
      DevToolsService.detectScopedTool.with(options)(id, scopedProject, refresh);
    return run;
  }, [detect, id, scopedProject]);

  const { data, pending, failed: requestFailed, refresh, reload } = useRefreshable(effectiveDetect);
  const results = data ?? [];
  const detecting = pending !== null;
  const allFailed =
    results.length > 0 && results.every(({ status }) => status === "failed");
  const action = requestFailed || allFailed ? "重试" : "刷新";
  const refreshLabel = detecting ? `正在检测 ${name}` : `${action} ${name} 检测`;
  const summary = getPrimaryToolResult(results);
  const version =
    summary?.status === "available" ||
    (Boolean(scopedProject) && showExecutionBlockedVersion && summary?.status === "execution_blocked")
      ? summary.version
      : "";
  const shortVersion = version.replace(/\s+\([^()]*\)$/, "");
  const available = summary?.status === "available";
  const bundled = Boolean(scopedProject && bundledInWorkspace);
  const bundledHint = bundled && bundledInWorkspace
    ? summary?.status === "not_found"
      ? bundledInWorkspace.notFoundHint
      : summary?.status === "available" || summary?.status === "execution_blocked"
        ? bundledInWorkspace.managedHint
        : undefined
    : undefined;
  const activeSharedRuntimeLabel = scopedProject
    ? (bundledInWorkspace?.sharedRuntimeLabel ?? sharedRuntimeLabel)
    : undefined;
  const refreshResults = useCallback(async () => {
    const completed = await refresh();
    if (completed && scopedProject) onCompanionRecheck(id, scopedProject);
    return completed;
  }, [id, onCompanionRecheck, refresh, scopedProject]);
  const reloadAfterInstall = useCallback(async () => {
    if (!scopedProject) onCompanionRecheck(id, "");
    await reload(Boolean(scopedProject));
    if (scopedProject) onCompanionRecheck(id, scopedProject);
  }, [id, onCompanionRecheck, reload, scopedProject]);

  const lastRecheckRef = useRef(recheckRevision);
  const lastRefreshAllRef = useRef(refreshAllRevision);

  useEffect(() => {
    if (!isMyGo()) return;
    return events.toolEntriesChanged.on(({ tool, project }) => {
      if (tool === id && project === scopedProject) void reload(true);
      if (
        scopedProject &&
        project === scopedProject &&
        watchScopedToolEvents?.includes(tool)
      ) {
        void reload();
      }
    });
  }, [id, reload, scopedProject, watchScopedToolEvents]);

  useEffect(() => {
    if (recheckRevision !== lastRecheckRef.current) {
      lastRecheckRef.current = recheckRevision;
      void reload();
    }
  }, [recheckRevision, reload]);

  useEffect(() => {
    if (refreshAllRevision !== lastRefreshAllRef.current) {
      lastRefreshAllRef.current = refreshAllRevision;
      // Bundled tools read the refreshed snapshot published by their runtime card.
      if (!bundled) void refreshResults();
    }
  }, [bundled, refreshAllRevision, refreshResults]);

  useEffect(() => {
    onAvailabilityChange?.(id, available);
    return () => {
      onAvailabilityChange?.(id, false);
    };
  }, [id, available, onAvailabilityChange]);

  useEffect(() => {
    onDetectingChange?.(id, detecting);
    return () => {
      onDetectingChange?.(id, false);
    };
  }, [id, detecting, onDetectingChange]);

  const statusIndicator = available
    ? scopedProject
      ? { tone: "bg-status-scoped", label: "工作目录已安装" }
      : { tone: "bg-status-success", label: "本机全局已安装" }
    : requestFailed || allFailed
      ? { tone: "bg-destructive", label: statusLabels.failed }
      : summary?.status === "project_unavailable"
        ? { tone: "bg-destructive", label: statusLabels.project_unavailable }
        : summary?.status === "unverified" || summary?.status === "execution_blocked"
          ? { tone: "bg-status-warning", label: statusLabels[summary.status] }
          : summary?.status === "not_found"
            ? { tone: "bg-muted-foreground/40", label: statusLabels.not_found }
            : null;

  const showInstallAction =
    !bundled && ((Boolean(scopedProject) && Boolean(scopedPanel)) || channels.length > 0);

  return (
    <Card>
      <CardHeader>
        <CardTitle className="flex min-w-0 items-center" aria-live="polite">
          <Tooltip>
            <TooltipTrigger
              render={
                <span
                  className="flex min-w-0 items-center gap-2 rounded-sm focus-visible:outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
                  tabIndex={0}
                />
              }
            >
              {statusIndicator && (
                <span
                  className={cn("size-2 shrink-0 rounded-full", statusIndicator.tone)}
                  aria-hidden
                />
              )}
              <span
                className={cn(
                  "min-w-0 truncate",
                  !available && summary && "text-muted-foreground",
                )}
              >
                {shortVersion ? `${name} ${shortVersion}` : name}
              </span>
              {statusIndicator && <span className="sr-only">，{statusIndicator.label}</span>}
            </TooltipTrigger>
            <TooltipContent className="wrap-anywhere">
              <div className="flex flex-col gap-0.5">
                {statusIndicator && (
                  <span className="font-medium">{statusIndicator.label}</span>
                )}
                <span className={statusIndicator ? "opacity-80" : undefined}>
                  {description}
                </span>
                {version && <span className="opacity-80">{version}</span>}
              </div>
            </TooltipContent>
          </Tooltip>
        </CardTitle>
        {inProjectScope && (
          <CardDescription className="text-xs">
            {scopedProject ? "工作区" : "本机全局"}
          </CardDescription>
        )}
        {summary?.status !== "unsupported" && (
          <CardAction className="flex items-center gap-1">
            {results.length > 1 && (
              <ToolResultsDialog name={name} results={results} />
            )}
            {showInstallAction && (
              <ToolInstallAction
                tool={id}
                project={scopedProject}
                inProjectScope={inProjectScope}
                scopedPanel={scopedPanel}
                channels={channels}
                name={name}
                results={results}
                prerequisiteMissing={prerequisiteMissing}
                ready={!detecting}
                requestFailed={requestFailed}
                reload={reloadAfterInstall}
                refresh={refreshResults}
              />
            )}
            {bundledHint && (
              <Tooltip>
                <TooltipTrigger
                  render={
                    <span
                      tabIndex={0}
                      role="img"
                      aria-label={bundledHint}
                      className="inline-flex size-7 items-center justify-center rounded-md text-muted-foreground focus-visible:outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
                    />
                  }
                >
                  <InfoIcon className="size-4" aria-hidden />
                </TooltipTrigger>
                <TooltipContent>{bundledHint}</TooltipContent>
              </Tooltip>
            )}
            <Tooltip>
              <TooltipTrigger
                render={
                  <Button
                    type="button"
                    variant="outline"
                    size="icon-sm"
                    aria-label={refreshLabel}
                    disabled={detecting}
                    focusableWhenDisabled
                    onClick={() => void refreshResults()}
                  />
                }
              >
                {detecting ? <Spinner aria-hidden /> : <RefreshCwIcon aria-hidden />}
              </TooltipTrigger>
              <TooltipContent>{refreshLabel}</TooltipContent>
            </Tooltip>
          </CardAction>
        )}
      </CardHeader>
      <CardContent className="flex flex-col gap-2" aria-busy={detecting}>
        {requestFailed && (
          <Alert variant="destructive">
            <AlertCircleIcon aria-hidden />
            <AlertDescription className="flex min-w-0 flex-col gap-2 wrap-anywhere">
              <span>
                {activeSharedRuntimeLabel
                  ? summary
                    ? `无法读取${activeSharedRuntimeLabel}的共享检测结果，已有结果仍可查看。`
                    : `暂时无法读取${activeSharedRuntimeLabel}的共享检测结果。`
                  : summary
                    ? "刷新失败，当前显示上次检测结果。"
                    : "暂时无法读取检测结果。"}
              </span>
              <div>
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  disabled={detecting}
                  focusableWhenDisabled
                  onClick={() => void refreshResults()}
                >
                  {detecting && <Spinner data-icon="inline-start" aria-hidden />}
                  重试
                </Button>
              </div>
            </AlertDescription>
          </Alert>
        )}
        {summary && (
          <ToolResult
            result={summary}
            compact
            copyablePath={
              Boolean(scopedProject) &&
              !detecting &&
              !requestFailed &&
              (summary.status === "failed" ||
                (copyableAvailablePath && summary.status === "available"))
            }
          />
        )}
        {detecting && !summary && (
          <div role="status" className="flex items-center">
            <Skeleton className="h-4 w-3/4" />
            <span className="sr-only">正在检测 {name}…</span>
          </div>
        )}
      </CardContent>
      {!scopedProject && available && summary?.path && (
        <ToolPathAction executablePath={summary.path} />
      )}
    </Card>
  );
}
