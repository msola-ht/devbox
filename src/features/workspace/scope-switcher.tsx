import {
  ChevronDownIcon,
  CopyIcon,
  FolderIcon,
  FolderOpenIcon,
  FolderPlusIcon,
  GlobeIcon,
} from "lucide-react";
import { isMyGo } from "mygo-runtime";

import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Spinner } from "@/components/ui/spinner";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import { useCopyText } from "@/hooks/use-copy-text";

import { getDirectoryDisplayName, useEnvironmentScope } from "./environment-scope";

const globalRadioValue = "__global__";

export function ScopeSwitcher() {
  const scope = useEnvironmentScope();
  const { copy } = useCopyText("复制项目目录路径失败");
  const isProjectMode = scope.mode === "project" && Boolean(scope.directory);
  const currentDirName = scope.directory ? getDirectoryDisplayName(scope.directory) : "";
  const isDefaultDir = Boolean(scope.defaultPath && scope.directory === scope.defaultPath);
  const otherRecents = scope.recentDirectories.filter((item) => item !== scope.directory);

  const canSelectDirectory = isMyGo();
  const showDirectoryActions = isProjectMode && Boolean(scope.directory);
  const hasFooterActions = canSelectDirectory || showDirectoryActions;

  const triggerText = isProjectMode
    ? isDefaultDir
      ? "默认目录"
      : currentDirName
    : "全局环境";
  const triggerLabel = isProjectMode
    ? `当前作用范围：指定目录 ${scope.directory}`
    : "当前作用范围：全局环境（本机）";

  const radioValue = isProjectMode ? scope.directory : globalRadioValue;

  function handleScopeValueChange(value: string) {
    if (value === globalRadioValue) {
      scope.switchToGlobal();
      return;
    }
    void scope.switchToProject(value, { notifyOnError: true });
  }

  return (
    <DropdownMenu>
      <Tooltip>
        <DropdownMenuTrigger
          render={
            <TooltipTrigger
              render={
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  disabled={scope.busy}
                  focusableWhenDisabled
                  aria-label={triggerLabel}
                  className="min-w-0 shrink max-w-40 aria-disabled:opacity-50 sm:max-w-52"
                />
              }
            />
          }
        >
          {scope.busy ? (
            <Spinner data-icon="inline-start" aria-hidden />
          ) : isProjectMode ? (
            <FolderIcon data-icon="inline-start" aria-hidden />
          ) : (
            <GlobeIcon data-icon="inline-start" aria-hidden />
          )}
          <span className="truncate">{triggerText}</span>
          <ChevronDownIcon data-icon="inline-end" className="text-muted-foreground" aria-hidden />
        </DropdownMenuTrigger>
        <TooltipContent>{triggerLabel}</TooltipContent>
      </Tooltip>
      <DropdownMenuContent align="end" className="w-72">
        <DropdownMenuRadioGroup value={radioValue} onValueChange={handleScopeValueChange}>
          <DropdownMenuGroup>
            <DropdownMenuLabel>作用范围</DropdownMenuLabel>
            <DropdownMenuRadioItem value={globalRadioValue} className="py-1.5">
              <GlobeIcon aria-hidden />
              <div className="flex min-w-0 flex-1 flex-col">
                <span className="truncate">全局环境</span>
                <span className="truncate text-xs text-muted-foreground">
                  使用本机默认安装与检测
                </span>
              </div>
            </DropdownMenuRadioItem>
            {scope.directory && (
              <DropdownMenuRadioItem value={scope.directory} className="py-1.5">
                <FolderIcon aria-hidden />
                <div className="flex min-w-0 flex-1 flex-col">
                  <span className="truncate">
                    {isDefaultDir ? `默认目录（${currentDirName}）` : currentDirName}
                  </span>
                  <span className="truncate text-xs text-muted-foreground">
                    {scope.directory}
                  </span>
                </div>
              </DropdownMenuRadioItem>
            )}
          </DropdownMenuGroup>
          {otherRecents.length > 0 && (
            <>
              <DropdownMenuSeparator />
              <DropdownMenuGroup>
                <DropdownMenuLabel>最近目录</DropdownMenuLabel>
                {otherRecents.map((item) => {
                  const itemName = getDirectoryDisplayName(item);
                  const isItemDefault = Boolean(scope.defaultPath && item === scope.defaultPath);
                  return (
                    <DropdownMenuRadioItem key={item} value={item} className="py-1.5">
                      <FolderIcon aria-hidden />
                      <div className="flex min-w-0 flex-1 flex-col">
                        <span className="truncate">
                          {isItemDefault ? `默认目录（${itemName}）` : itemName}
                        </span>
                        <span className="truncate text-xs text-muted-foreground">{item}</span>
                      </div>
                    </DropdownMenuRadioItem>
                  );
                })}
              </DropdownMenuGroup>
            </>
          )}
        </DropdownMenuRadioGroup>
        {hasFooterActions && (
          <>
            <DropdownMenuSeparator />
            <DropdownMenuGroup>
              {canSelectDirectory && (
                <DropdownMenuItem
                  onClick={() =>
                    void scope.selectDirectory({ activateProject: true, notifyOnError: true })
                  }
                >
                  <FolderPlusIcon aria-hidden />
                  <span>选择指定目录…</span>
                </DropdownMenuItem>
              )}
              {showDirectoryActions && (
                <DropdownMenuItem onClick={() => void copy(scope.directory)}>
                  <CopyIcon aria-hidden />
                  <span>复制当前目录路径</span>
                </DropdownMenuItem>
              )}
              {canSelectDirectory && showDirectoryActions && (
                <DropdownMenuItem
                  onClick={() => void scope.openDirectory({ notifyOnError: true })}
                >
                  <FolderOpenIcon aria-hidden />
                  <span>在文件管理器中打开</span>
                </DropdownMenuItem>
              )}
            </DropdownMenuGroup>
          </>
        )}
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
