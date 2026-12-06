import { TerminalIcon } from "lucide-react";

import { Button } from "@/components/ui/button";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";

import { useEnvironmentScope } from "./environment-scope";

export function WorkspaceTerminalButton() {
  const scope = useEnvironmentScope();
  if (!scope.supportsWorkspaceTerminal) return null;

  const label = "在终端中打开工作区";
  const hint = !scope.activeProject
    ? "请先选择工作区"
    : scope.busy
      ? "正在处理工作区操作"
      : label;

  return (
    <Tooltip>
      <TooltipTrigger
        render={
          <Button
            type="button"
            variant="outline"
            size="sm"
            aria-label={label}
            disabled={!scope.activeProject || scope.busy}
            focusableWhenDisabled
            onClick={() => void scope.openTerminal()}
          />
        }
      >
        <TerminalIcon aria-hidden />
        <span className="hidden sm:inline">终端</span>
      </TooltipTrigger>
      <TooltipContent side="bottom">{hint}</TooltipContent>
    </Tooltip>
  );
}
