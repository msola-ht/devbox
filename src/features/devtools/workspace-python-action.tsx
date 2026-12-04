import { Settings2Icon } from "lucide-react";
import { useState } from "react";

import { TruncatedPath } from "@/components/truncated-path";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { Field, FieldLabel } from "@/components/ui/field";
import { Progress, ProgressLabel, ProgressValue } from "@/components/ui/progress";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import { DevToolsService, type ToolDetection } from "@/mygo";

import { ToolInstallOutput } from "./tool-install-output";
import { useToolInstall } from "./use-tool-install";

interface WorkspacePythonActionProps {
  project: string;
  result: ToolDetection | undefined;
  ready: boolean;
  reload: () => Promise<void>;
  refresh: () => Promise<boolean>;
}

export function WorkspacePythonAction({ project, result, ready, reload, refresh }: WorkspacePythonActionProps) {
  const revision = result?.projectRevision ?? 0;
  const options = result?.workspacePython;
  const managed = result?.status === "available" || result?.status === "execution_blocked";
  const canCreate = result?.status === "not_found";
  const { task, active, rechecking, operation, readFailed, reread, runSubmission, cancel } =
    useToolInstall("python", "工作区 Python", reload, project);
  const [open, setOpen] = useState(false);
  const [confirmedRevision, setConfirmedRevision] = useState(0);
  const [choice, setChoice] = useState<string | null>(null);
  const [removing, setRemoving] = useState(false);

  const selectedID = choice ?? (canCreate ? options?.candidates[0]?.id : undefined);
  const candidate = options?.candidates.find(({ id }) => id === selectedID);
  const busy = active || Boolean(operation);
  const current = ready && revision > 0 && !rechecking && !readFailed && task !== undefined;
  const stale = current && confirmedRevision !== revision;
  const showOptions = !busy && !removing && Boolean(options?.candidates.length);
  const actionLabel = managed ? "切换版本" : "创建环境";

  function confirmCurrent() {
    setConfirmedRevision(revision);
    setRemoving(false);
    setChoice(null);
  }

  function changeOpen(next: boolean) {
    if (next) confirmCurrent();
    setOpen(next);
  }

  function submit() {
    if (!current || stale || busy) return;
    const action = removing && managed ? "uninstall" : candidate && managed ? "update" :
      candidate && canCreate ? "install" : null;
    if (!action) return;
    const target = action === "uninstall" ? "" : candidate?.id ?? "";
    setRemoving(false);
    void runSubmission(action, () =>
      DevToolsService.startWorkspacePythonAction(project, action, target, confirmedRevision),
    action === "uninstall" ? "无法移除 .venv" : "无法启动 Python 环境操作");
  }

  return (
    <Dialog open={open} onOpenChange={changeOpen}>
      <Tooltip>
        <TooltipTrigger
          render={
            <DialogTrigger
              render={<Button variant="outline" size="icon-sm" aria-label="管理工作区 Python" />}
              disabled={!result && !task && !busy}
            />
          }
        >
          <Settings2Icon aria-hidden />
        </TooltipTrigger>
        <TooltipContent>管理工作区 Python</TooltipContent>
      </Tooltip>
      <DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>{removing ? "移除工作区 .venv" : "工作区 Python"}</DialogTitle>
          <DialogDescription>
            {removing
              ? "移除后会保留旧目录。请先关闭正在使用这个环境的终端任务和 IDE 进程。"
              : "仅管理当前工作区根目录的 .venv。"}
          </DialogDescription>
          <TruncatedPath path={project} />
        </DialogHeader>

        {showOptions && (
          <Field>
            <FieldLabel id="workspace-python-version">Python 版本</FieldLabel>
            <ToggleGroup
              aria-labelledby="workspace-python-version"
              variant="outline"
              value={candidate ? [candidate.id] : []}
              onValueChange={(next) => setChoice(next[0] ?? "")}
              disabled={!current || stale}
              className="flex-wrap"
            >
              {options?.candidates.map(({ id, series }) => (
                <ToggleGroupItem key={id} value={id}>{series}</ToggleGroupItem>
              ))}
            </ToggleGroup>
          </Field>
        )}
        {!busy && !removing && candidate && (
          <p className="text-sm text-muted-foreground">
            {managed
              ? `Python ${result.version} → ${candidate.version}。新环境不继承第三方包；切换前先关闭正在使用旧环境的终端任务和 IDE 进程。`
              : `将创建 Python ${candidate.version} 环境，不会自动安装项目依赖。`}
          </p>
        )}
        {!busy && !removing && !showOptions && (
          <p className="text-sm text-muted-foreground">
            {options?.message || result?.message || (managed
              ? "没有可切换的新构建。"
              : "正在读取可用版本…")}
          </p>
        )}
        {(readFailed || !ready) && !busy && (
          <div className="flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
            <span>{readFailed ? "无法读取上次操作。" : "等待最新检测结果。"}</span>
            <Button variant="outline" size="sm" onClick={() => readFailed ? reread() : void refresh()}>重新读取</Button>
          </div>
        )}
        {busy ? (
          <Progress value={task?.downloadPercent ?? null}>
            <ProgressLabel>{task?.message || "正在提交…"}</ProgressLabel>
            {task?.downloadPercent != null && <ProgressValue />}
          </Progress>
        ) : task && !removing && (
          <p className="wrap-anywhere text-sm" role="status">{task.message}</p>
        )}
        {!removing && (busy || task?.output) && (
          <ToolInstallOutput active={busy} output={task?.output ?? ""} taskId={task?.id} />
        )}
        {!busy && !removing && (
          <p className="text-xs text-muted-foreground">
            如需找回旧环境，请在工作区显示隐藏文件并查看 <code>.devbox-venv-*/old</code>。
          </p>
        )}

        <DialogFooter>
          {busy ? (
            <>
              <Button variant="outline" onClick={() => changeOpen(false)}>后台继续</Button>
              {task?.cancelable && (
                <Button variant="outline" disabled={Boolean(operation)} onClick={() => void cancel(task.id)}>
                  取消任务
                </Button>
              )}
            </>
          ) : stale ? (
            <Button onClick={confirmCurrent}>状态已更新，重新确认</Button>
          ) : removing ? (
            <>
              <Button autoFocus variant="outline" onClick={() => setRemoving(false)}>返回</Button>
              <Button variant="destructive" disabled={!current} onClick={submit}>确认移除</Button>
            </>
          ) : (
            <>
              {managed && <Button variant="outline" disabled={!current} onClick={() => setRemoving(true)}>移除…</Button>}
              {(canCreate || managed) && showOptions && (
                <Button disabled={!current || !candidate} onClick={submit}>{actionLabel}</Button>
              )}
              {!managed && !showOptions && <Button variant="outline" onClick={() => changeOpen(false)}>关闭</Button>}
            </>
          )}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
