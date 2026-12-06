import { TerminalIcon } from "lucide-react";

import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";

import { getDirectoryLabel, useEnvironmentScope } from "./environment-scope";

export function WorkspaceTerminalButton() {
  const scope = useEnvironmentScope();
  if (!scope.supportsWorkspaceTerminal) return null;

  const openingTerminal = scope.operation === "opening-terminal";
  const workspaceLabel = scope.activeProject
    ? getDirectoryLabel(scope.activeProject, scope.defaultDirectory)
    : "";
  const label = openingTerminal ? "正在打开工作区终端…" : "在终端中打开工作区";
  const hint = !scope.activeProject
    ? "请先选择工作区"
    : openingTerminal
      ? label
      : scope.busy
        ? "正在处理工作区操作"
        : `在终端中打开「${workspaceLabel}」`;

  return (
    <Tooltip>
      <TooltipTrigger
        render={
          <Button
            type="button"
            variant="outline"
            size="sm"
            className="max-sm:size-7 max-sm:px-0 max-sm:has-data-[icon=inline-start]:pl-0"
            aria-label={label}
            aria-busy={openingTerminal}
            disabled={!scope.activeProject || scope.busy}
            focusableWhenDisabled
            onClick={() => void scope.openTerminal()}
          />
        }
      >
        {openingTerminal ? (
          <Spinner data-icon="inline-start" aria-hidden />
        ) : (
          <TerminalIcon data-icon="inline-start" aria-hidden />
        )}
        <span className="hidden sm:inline">终端</span>
      </TooltipTrigger>
      <TooltipContent side="bottom" className="whitespace-break-spaces wrap-anywhere">
        {hint}
      </TooltipContent>
    </Tooltip>
  );
}
