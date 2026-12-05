import { AlertCircleIcon, InfoIcon } from "lucide-react";
import { useCallback, useEffect, useId, useRef, useState } from "react";

import { TruncatedPath } from "@/components/truncated-path";
import { Alert, AlertAction, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Field, FieldDescription, FieldTitle } from "@/components/ui/field";
import { Spinner } from "@/components/ui/spinner";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import {
  DevToolsService,
  type InstallChannel,
  type InstallTool,
  type ToolDetection,
  type ToolInstallAction,
  type ToolInstallTask,
} from "@/mygo";

import { toolInstallActionLabels } from "./use-tool-install";

type WorkspaceNodeAction = "install" | "switch_node" | "restore_node";

type RunSubmission = (
  kind: Exclude<ToolInstallAction, "replace"> | "canceling",
  invoke: () => Promise<ToolInstallTask | null>,
  failureTitle: string,
) => Promise<void>;

interface UseWorkspaceNodeParams {
  tool: InstallTool;
  channel: InstallChannel;
  project: string;
  results: ToolDetection[];
  availableSummary: ToolDetection | undefined;
  isNewInstall: boolean;
  canUpdatePolicy: boolean;
  currentProjectRevision: number;
  runSubmission: RunSubmission;
}

export function useWorkspaceNode({
  tool,
  channel,
  project,
  results,
  availableSummary,
  isNewInstall,
  canUpdatePolicy,
  currentProjectRevision,
  runSubmission,
}: UseWorkspaceNodeParams) {
  const options =
    project && tool === "node" && channel === "node_release"
      ? results[0]?.workspaceNode
      : undefined;
  const majors = options?.majors ?? [];
  const currentVersion = options
    ? availableSummary?.version ?? (isNewInstall ? "" : undefined)
    : undefined;
  const matchedMajor = availableSummary?.version.match(/^v([0-9]+)\./)?.[1];
  const installedMajor = matchedMajor ? Number(matchedMajor) : undefined;
  const canUpdateCurrent =
    canUpdatePolicy && (!options || (installedMajor !== undefined && majors.includes(installedMajor)));

  const [selection, setSelection] = useState<{ currentVersion: string; major: number } | null>(null);
  const focusRef = useRef<HTMLButtonElement>(null);

  const draft = selection?.currentVersion === currentVersion ? selection : null;
  const selectedMajor = draft
    ? majors.includes(draft.major)
      ? draft.major
      : undefined
    : isNewInstall
      ? options?.defaultMajor || undefined
      : installedMajor !== undefined && majors.includes(installedMajor)
        ? installedMajor
        : undefined;

  const showPicker = Boolean(options && (isNewInstall || availableSummary) && majors.length > 0);
  const canSwitch =
    showPicker &&
    Boolean(availableSummary) &&
    selectedMajor !== undefined &&
    selectedMajor !== installedMajor;
  const previousVersion = availableSummary ? options?.previousVersion : undefined;
  const previousIssue = availableSummary ? options?.previousIssue : undefined;

  useEffect(() => {
    if (currentVersion === undefined) return;
    setSelection((current) => (current?.currentVersion === currentVersion ? current : null));
  }, [currentVersion]);

  function selectMajor(major: number) {
    if (currentVersion !== undefined) {
      setSelection({ currentVersion, major });
    }
  }

  const reset = useCallback(() => {
    setSelection(null);
  }, []);

  function startAction(action: WorkspaceNodeAction, major: number) {
    void runSubmission(
      action,
      () =>
        DevToolsService.startWorkspaceNodeAction(
          project,
          action,
          major,
          currentProjectRevision,
        ),
      `无法启动 Node.js ${toolInstallActionLabels[action]}`,
    );
  }

  return {
    enabled: Boolean(options),
    majors,
    installedMajor,
    selectedMajor,
    showPicker,
    canUpdateCurrent,
    canSwitch,
    previousVersion,
    previousIssue,
    showEolEmptyAlert: Boolean(options && (isNewInstall || availableSummary) && majors.length === 0),
    showCurrentEolHint: showPicker && canUpdatePolicy && !canUpdateCurrent,
    focusRef,
    selectMajor,
    reset,
    startAction,
  };
}

interface WorkspaceNodeSectionProps {
  node: ReturnType<typeof useWorkspaceNode>;
  disabled: boolean;
  ready: boolean;
  rechecking: boolean;
  showBackupRetry?: boolean;
  onSelectMajor: (major: number) => void;
  onAction: (action: "switch_node" | "restore_node", major: number) => void;
  onRefresh: () => void;
}

export function WorkspaceNodeSection({
  node,
  disabled,
  ready,
  rechecking,
  showBackupRetry = true,
  onSelectMajor,
  onAction,
  onRefresh,
}: WorkspaceNodeSectionProps) {
  const versionFieldId = useId();
  const eolHintId = useId();

  if (!node.enabled) return null;

  return (
    <>
      {node.showPicker && (
        <Field data-disabled={disabled || undefined}>
          <FieldTitle id={versionFieldId}>Node.js LTS 主版本</FieldTitle>
          <div className="flex flex-wrap items-center gap-2">
            <ToggleGroup
              aria-labelledby={versionFieldId}
              aria-describedby={node.showCurrentEolHint ? eolHintId : undefined}
              variant="outline"
              size="sm"
              className="flex-wrap"
              value={node.selectedMajor === undefined ? [] : [String(node.selectedMajor)]}
              disabled={disabled}
              onValueChange={([value]) => {
                if (value) onSelectMajor(Number(value));
              }}
            >
              {node.majors.map((major, index) => (
                <ToggleGroupItem
                  key={major}
                  value={String(major)}
                  ref={
                    major === node.selectedMajor ||
                    (node.selectedMajor === undefined && index === 0)
                      ? node.focusRef
                      : undefined
                  }
                >
                  {major}
                </ToggleGroupItem>
              ))}
            </ToggleGroup>
            {node.canSwitch && node.selectedMajor !== undefined && (
              <Button
                type="button"
                size="sm"
                disabled={disabled}
                focusableWhenDisabled
                onClick={() => onAction("switch_node", node.selectedMajor!)}
              >
                切换到 {node.selectedMajor} LTS
              </Button>
            )}
          </div>
          {node.showCurrentEolHint && (
            <FieldDescription id={eolHintId} className="text-xs">
              当前版本已结束维护。请选择仍在维护的 LTS 版本。
            </FieldDescription>
          )}
        </Field>
      )}
      {node.showEolEmptyAlert && (
        <Alert>
          <InfoIcon aria-hidden />
          <AlertDescription>当前支持的 Node.js LTS 主版本均已结束维护。</AlertDescription>
        </Alert>
      )}
      {node.previousIssue ? (
        <Alert variant="destructive" className="has-data-[slot=alert-action]:pr-28">
          <AlertCircleIcon aria-hidden />
          <AlertDescription className="flex min-w-0 flex-col gap-1 wrap-anywhere">
            <div>{node.previousIssue.message}</div>
            {node.previousIssue.path && <TruncatedPath path={node.previousIssue.path} copyable />}
          </AlertDescription>
          {showBackupRetry && (
            <AlertAction>
              <Button
                type="button"
                size="sm"
                variant="outline"
                disabled={!ready || rechecking}
                focusableWhenDisabled
                onClick={onRefresh}
              >
                {(!ready || rechecking) && <Spinner data-icon="inline-start" aria-hidden />}
                重新检测
              </Button>
            </AlertAction>
          )}
        </Alert>
      ) : (
        node.previousVersion && (
          <div className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
            <span>上一套运行时 {node.previousVersion}</span>
            <Button
              type="button"
              size="sm"
              variant="outline"
              disabled={disabled}
              focusableWhenDisabled
              aria-label={`离线切回 Node.js ${node.previousVersion}`}
              onClick={() => onAction("restore_node", 0)}
            >
              离线切回
            </Button>
          </div>
        )
      )}
    </>
  );
}
