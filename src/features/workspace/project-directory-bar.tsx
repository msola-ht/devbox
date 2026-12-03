import { CheckIcon, CopyIcon, FolderOpenIcon, RotateCcwIcon } from "lucide-react";
import { useId } from "react";

import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Field, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Spinner } from "@/components/ui/spinner";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import { useCopyText } from "@/hooks/use-copy-text";

import { useProjectDirectory } from "./use-project-directory";

export function ProjectDirectoryBar() {
  const id = useId();
  const state = useProjectDirectory();
  const { copied, copy } = useCopyText("复制工作目录路径失败");
  const {
    directory,
    defaultPath,
    initializing,
    initialError,
    defaultPathError,
    operation,
    error,
    busy,
  } = state;
  const openLabel = directory ? "在文件管理器中打开当前目录" : "打开默认目录";

  return (
    <div className="min-w-0">
      <Field>
        <FieldLabel htmlFor={id}>项目工作目录</FieldLabel>
        <div className="flex flex-wrap items-center gap-2">
          <Input
            id={id}
            name="projectDirectory"
            value={directory}
            title={directory || undefined}
            placeholder={initializing ? "正在准备默认工作目录…" : "尚未选择"}
            readOnly
            className="min-w-40 flex-1"
          />
          <div className="flex shrink-0 items-center gap-2">
            <Button
              type="button"
              variant="outline"
              disabled={busy}
              focusableWhenDisabled
              onClick={() => void state.selectDirectory({ activateProject: true })}
            >
              {operation === "selecting"
                ? "选择中…"
                : operation === "applying"
                  ? "切换中…"
                  : "选择目录"}
            </Button>
            {directory && (
              <Tooltip>
                <TooltipTrigger
                  render={
                    <Button
                      type="button"
                      variant="outline"
                      size="icon"
                      aria-label={copied ? "已复制工作目录路径" : "复制工作目录路径"}
                      onClick={() => void copy(directory)}
                    >
                      {copied ? <CheckIcon aria-hidden /> : <CopyIcon aria-hidden />}
                    </Button>
                  }
                />
                <TooltipContent>{copied ? "已复制路径" : "复制路径"}</TooltipContent>
              </Tooltip>
            )}
            <Tooltip>
              <TooltipTrigger
                render={
                  <Button
                    type="button"
                    variant="outline"
                    size="icon"
                    disabled={busy}
                    focusableWhenDisabled
                    aria-label={openLabel}
                    onClick={() => void state.openDirectory()}
                  >
                    {operation === "opening" ? <Spinner aria-hidden /> : <FolderOpenIcon aria-hidden />}
                  </Button>
                }
              />
              <TooltipContent>{openLabel}</TooltipContent>
            </Tooltip>
            {defaultPath && directory !== defaultPath && (
              <Tooltip>
                <TooltipTrigger
                  render={
                    <Button
                      type="button"
                      variant="ghost"
                      size="icon"
                      disabled={busy}
                      focusableWhenDisabled
                      aria-label="恢复默认目录"
                      onClick={() => void state.restoreDefault()}
                    >
                      <RotateCcwIcon aria-hidden />
                    </Button>
                  }
                />
                <TooltipContent>恢复默认目录</TooltipContent>
              </Tooltip>
            )}
          </div>
        </div>
        {error && (
          <Alert variant="destructive">
            <AlertDescription>{error}</AlertDescription>
          </Alert>
        )}
        {!error && initialError && (
          <Alert variant="destructive">
            <AlertDescription className="flex flex-wrap items-center gap-2">
              {initialError}
              <Button
                type="button"
                size="sm"
                variant="outline"
                disabled={busy}
                onClick={() => void state.retryInit()}
              >
                重试
              </Button>
            </AlertDescription>
          </Alert>
        )}
        {!error && !initialError && defaultPathError && (
          <Alert variant="destructive">
            <AlertDescription className="flex flex-wrap items-center gap-2">
              {defaultPathError}
              <Button
                type="button"
                size="sm"
                variant="outline"
                disabled={busy}
                onClick={() => void state.retryDefaultPath()}
              >
                重试
              </Button>
            </AlertDescription>
          </Alert>
        )}
      </Field>
    </div>
  );
}
