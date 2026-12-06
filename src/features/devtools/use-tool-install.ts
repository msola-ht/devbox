import { useCallback, useEffect, useRef, useState } from "react";

import { toast } from "@/components/ui/toast";
import { getErrorMessage } from "@/lib/utils";
import {
  DevToolsService,
  type InstallChannel,
  type InstallTool,
  type ToolInstallAction,
  type ToolInstallTask,
} from "@/mygo";

import { getScopedActionLabelOverride } from "./install-policy";
import { buildToolScopeKey } from "./tool-catalog";

// Keep a submission visible to the next card if the user navigates away during IPC.
const submissions = new Map<string, Promise<ToolInstallTask | null>>();

function isActive(task: ToolInstallTask | null | undefined) {
  return task?.status === "running" || task?.status === "canceling";
}

type NextReadMode = "immediate" | "delayed" | "skip";
type OperationKind = Exclude<ToolInstallAction, "replace"> | "canceling";

export const toolInstallActionLabels: Record<ToolInstallAction, string> = {
  install: "安装",
  update: "更新",
  uninstall: "卸载",
  replace: "替换",
  switch_node: "切换",
  restore_node: "切回",
  restore_venv: "恢复",
  delete_venv_backup: "删除备份",
};

export function useToolInstall(
  tool: InstallTool,
  name: string,
  reload: () => Promise<void>,
  project = "",
  projectRevision = 0,
) {
  const submissionKey = buildToolScopeKey(tool, project);
  const [task, setTask] = useState<ToolInstallTask | null>();
  const [operation, setOperation] = useState<OperationKind | null>(null);
  const [readFailed, setReadFailed] = useState(false);
  const [revision, setRevision] = useState(0);
  const [rechecking, setRechecking] = useState(false);
  const polling = useRef<AbortController | null>(null);
  const mounted = useRef(true);
  const lastKnownActive = useRef(false);
  const seenActiveTaskId = useRef<number | null>(null);
  const handledTaskId = useRef<number>(0);
  const baselineCaptured = useRef(false);
  const nextReadMode = useRef<NextReadMode>("immediate");

  useEffect(() => {
    mounted.current = true;
    return () => {
      mounted.current = false;
    };
  }, []);

  useEffect(() => {
    polling.current?.abort();
    lastKnownActive.current = false;
    seenActiveTaskId.current = null;
    handledTaskId.current = 0;
    baselineCaptured.current = false;
    nextReadMode.current = "immediate";
    setTask(undefined);
    setReadFailed(false);
    setRechecking(false);
  }, [submissionKey]);

  useEffect(() => {
    if (operation) return;
    const mode = nextReadMode.current;
    nextReadMode.current = "immediate";
    if (mode === "skip") return;

    const controller = new AbortController();
    polling.current = controller;
    let timer: number | undefined;

    function schedule(delay: number) {
      timer = window.setTimeout(() => void read(), delay);
    }

    async function read() {
      if (controller.signal.aborted) return;
      try {
        await submissions.get(submissionKey)?.catch(() => {});
        if (controller.signal.aborted) return;
        const latest = await DevToolsService.getScopedToolInstall.with({
          signal: controller.signal,
        })(tool, project);
        if (controller.signal.aborted) return;
        const activeNow = isActive(latest);
        lastKnownActive.current = activeNow;
        if (activeNow && latest) {
          seenActiveTaskId.current = latest.id;
        }
        if (!baselineCaptured.current) {
          baselineCaptured.current = true;
          if (latest && !activeNow) {
            handledTaskId.current = latest.id;
          }
        }
        setTask(latest);
        setReadFailed(false);
        if (activeNow) schedule(750);
      } catch {
        if (controller.signal.aborted) return;
        setReadFailed(true);
        if (lastKnownActive.current) schedule(1500);
      }
    }

    if (mode === "delayed") {
      schedule(750);
    } else {
      void read();
    }
    return () => {
      controller.abort();
      window.clearTimeout(timer);
    };
  }, [operation, project, revision, submissionKey, tool]);

  useEffect(() => {
    if (
      task &&
      !isActive(task) &&
      (project || seenActiveTaskId.current === task.id) &&
      handledTaskId.current !== task.id
    ) {
      handledTaskId.current = task.id;
      if (seenActiveTaskId.current === task.id) {
        seenActiveTaskId.current = null;
        const actionText = (project ? getScopedActionLabelOverride(tool, task.action) : undefined)
          ?? toolInstallActionLabels[task.action];
        const outcome = task.status === "succeeded"
          ? { title: `${name} ${actionText}完成`, type: "success" as const }
          : task.status === "canceled"
            ? { title: `已取消 ${name} ${actionText}`, type: "info" as const }
            : { title: `${name} ${actionText}未完成`, type: "error" as const };
        toast.add({
          ...outcome,
          description: task.message,
        });
      }
      setRechecking(true);
      void reload().finally(() => {
        if (mounted.current) setRechecking(false);
      });
    }
  }, [name, project, task, reload, tool]);

  const reread = useCallback(() => {
    polling.current?.abort();
    nextReadMode.current = "immediate";
    setRevision((value) => value + 1);
  }, []);

  const runSubmission = useCallback(
    async (
      kind: OperationKind,
      invoke: () => Promise<ToolInstallTask | null>,
      failureTitle: string,
    ) => {
      if (submissions.has(submissionKey)) return;
      polling.current?.abort();
      setOperation(kind);
      let nextMode: NextReadMode = "immediate";
      try {
        const request = invoke();
        submissions.set(submissionKey, request);
        const latest = await request;
        const activeNow = isActive(latest);
        baselineCaptured.current = true;
        lastKnownActive.current = activeNow;
        if (activeNow && latest) {
          seenActiveTaskId.current = latest.id;
          nextMode = "delayed";
        } else {
          nextMode = "skip";
        }
        if (mounted.current) {
          setTask(latest);
          setReadFailed(false);
        }
      } catch (err) {
        toast.add({
          title: failureTitle,
          description: getErrorMessage(err, ""),
          type: "error",
        });
        if (project && kind !== "canceling" && mounted.current) await reload();
      } finally {
        submissions.delete(submissionKey);
        nextReadMode.current = nextMode;
        if (mounted.current) setOperation(null);
      }
    },
    [project, reload, submissionKey],
  );

  const startInstall = useCallback(
    (channel?: InstallChannel, replace = false, revisionOverride?: number) =>
      runSubmission(
        "install",
        () =>
          DevToolsService.startScopedToolAction(
            tool,
            (channel ?? "") as InstallChannel,
            project,
            replace ? "replace" : "install",
            revisionOverride ?? projectRevision,
          ),
        `无法启动 ${name} ${replace ? "替换" : "安装"}`,
      ),
    [name, project, projectRevision, runSubmission, tool],
  );

  const startUpdate = useCallback(
    (channel?: InstallChannel) =>
      runSubmission(
        "update",
        () =>
          DevToolsService.startScopedToolAction(
            tool,
            (channel ?? "") as InstallChannel,
            project,
            "update",
            projectRevision,
          ),
        `无法启动 ${name} 更新`,
      ),
    [name, project, projectRevision, runSubmission, tool],
  );

  const startUninstall = useCallback(
    (channel?: InstallChannel, revisionOverride?: number) => {
      if (!project) return Promise.resolve();
      return runSubmission(
        "uninstall",
        () =>
          DevToolsService.startScopedToolAction(
            tool,
            (channel ?? "") as InstallChannel,
            project,
            "uninstall",
            revisionOverride ?? projectRevision,
          ),
        `无法卸载 ${name}`,
      );
    },
    [name, project, projectRevision, runSubmission, tool],
  );

  const cancel = useCallback(
    (id: number) =>
      runSubmission(
        "canceling",
        () => DevToolsService.cancelScopedToolInstall(tool, project, id),
        `无法取消 ${name} 操作`,
      ),
    [name, project, runSubmission, tool],
  );

  const active = isActive(task);
  return {
    task,
    active,
    rechecking: rechecking || Boolean(project && task && !active && handledTaskId.current !== task.id),
    operation,
    readFailed,
    reread,
    startInstall,
    startUpdate,
    startUninstall,
    runSubmission,
    cancel,
  };
}
