import { useCallback, useEffect, useRef, useState } from "react";

import { toast } from "@/components/ui/toast";
import { getErrorMessage } from "@/lib/utils";
import { DevToolsService, type InstallChannel, type InstallTool, type ToolInstallTask } from "@/mygo";

import { getToolUpdateStarter } from "./install-policy";

// Keep a submission visible to the next card if the user navigates away during IPC.
const submissions = new Map<string, Promise<ToolInstallTask | null>>();

function isActive(task: ToolInstallTask | null | undefined) {
  return task?.status === "running" || task?.status === "canceling";
}

type NextReadMode = "immediate" | "delayed" | "skip";
type OperationKind = "install" | "update" | "uninstall" | "canceling";

export function useToolInstall(
  tool: InstallTool,
  name: string,
  reload: () => Promise<void>,
  project = "",
) {
  const submissionKey = `${tool}\0${project}`;
  const [task, setTask] = useState<ToolInstallTask | null>();
  const [operation, setOperation] = useState<OperationKind | null>(null);
  const [readFailed, setReadFailed] = useState(false);
  const [revision, setRevision] = useState(0);
  const [rechecking, setRechecking] = useState(false);
  const polling = useRef<AbortController | null>(null);
  const lastKnownActive = useRef(false);
  const seenActiveTaskId = useRef<number | null>(null);
  const handledTaskId = useRef<number>(0);
  const nextReadMode = useRef<NextReadMode>("immediate");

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
        const latest = project
          ? await DevToolsService.getScopedToolInstall.with({ signal: controller.signal })(
              tool,
              project,
            )
          : await DevToolsService.getToolInstall.with({ signal: controller.signal })(tool);
        if (controller.signal.aborted) return;
        const activeNow = isActive(latest);
        lastKnownActive.current = activeNow;
        if (activeNow && latest) {
          seenActiveTaskId.current = latest.id;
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
      seenActiveTaskId.current === task.id &&
      handledTaskId.current !== task.id
    ) {
      handledTaskId.current = task.id;
      seenActiveTaskId.current = null;
      const actionText =
        task.action === "update" ? "更新" : task.action === "uninstall" ? "卸载" : "安装";
      if (task.status === "succeeded") {
        toast.add({
          title: `${name} ${actionText}完成`,
          description: task.message,
          type: "success",
        });
      } else if (task.status === "canceled") {
        toast.add({
          title: `已取消 ${name} ${actionText}`,
          description: task.message,
          type: "info",
        });
      } else {
        toast.add({
          title: `${name} ${actionText}未完成`,
          description: task.message,
          type: "error",
        });
      }
      setRechecking(true);
      void reload().finally(() => setRechecking(false));
    }
  }, [name, task, reload]);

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
        lastKnownActive.current = activeNow;
        if (activeNow && latest) {
          seenActiveTaskId.current = latest.id;
          nextMode = "delayed";
        } else {
          nextMode = "skip";
        }
        setTask(latest);
        setReadFailed(false);
      } catch (err) {
        toast.add({
          title: failureTitle,
          description: getErrorMessage(err, ""),
          type: "error",
        });
      } finally {
        submissions.delete(submissionKey);
        nextReadMode.current = nextMode;
        setOperation(null);
      }
    },
    [submissionKey],
  );

  const startInstall = useCallback(
    (channel?: InstallChannel) =>
      runSubmission(
        "install",
        () =>
          project
            ? DevToolsService.startScopedToolAction(
                tool,
                (channel ?? "") as InstallChannel,
                project,
                "install",
              )
            : channel
              ? DevToolsService.startToolInstallWithChannel(tool, channel)
              : DevToolsService.startToolInstall(tool),
        `无法启动 ${name} 安装`,
      ),
    [name, project, runSubmission, tool],
  );

  const updateStarter = getToolUpdateStarter(tool);
  const startUpdate = useCallback(
    (channel?: InstallChannel) => {
      if (project) {
        return runSubmission(
          "update",
          () =>
            DevToolsService.startScopedToolAction(
              tool,
              (channel ?? "") as InstallChannel,
              project,
              "update",
            ),
          `无法启动 ${name} 更新`,
        );
      }
      if (!updateStarter) return Promise.resolve();
      return runSubmission("update", updateStarter, `无法启动 ${name} 更新`);
    },
    [name, project, runSubmission, tool, updateStarter],
  );

  const startUninstall = useCallback(
    (channel?: InstallChannel) => {
      if (!project) return Promise.resolve();
      return runSubmission(
        "uninstall",
        () =>
          DevToolsService.startScopedToolAction(
            tool,
            (channel ?? "") as InstallChannel,
            project,
            "uninstall",
          ),
        `无法卸载 ${name}`,
      );
    },
    [name, project, runSubmission, tool],
  );

  const cancel = useCallback(
    (id: number) =>
      runSubmission(
        "canceling",
        () =>
          project
            ? DevToolsService.cancelScopedToolInstall(tool, project, id)
            : DevToolsService.cancelToolInstall(tool, id),
        `无法取消 ${name} 操作`,
      ),
    [name, project, runSubmission, tool],
  );

  const active = isActive(task);
  return {
    task,
    active,
    rechecking,
    operation,
    readFailed,
    reread,
    startInstall,
    startUpdate,
    startUninstall,
    cancel,
  };
}
