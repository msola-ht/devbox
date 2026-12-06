import { Button } from "@/components/ui/button";
import { Separator } from "@/components/ui/separator";
import type { WorkspacePythonBackup } from "@/mygo";

export type PythonBackupAction = "restore_venv" | "delete_venv_backup";

const formatSavedAt = new Intl.DateTimeFormat("zh-CN", {
  dateStyle: "medium",
  timeStyle: "medium",
});

export function pythonBackupSavedAt(backup: WorkspacePythonBackup) {
  return formatSavedAt.format(backup.savedAt);
}

export function WorkspacePythonBackups({
  backups,
  disabled,
  canRestore,
  onAction,
}: {
  backups: readonly WorkspacePythonBackup[];
  disabled: boolean;
  canRestore: boolean;
  onAction: (action: PythonBackupAction, backup: WorkspacePythonBackup) => void;
}) {
  return (
    <section className="flex min-w-0 flex-col gap-2">
      <Separator />
      <h3 className="text-sm font-medium">已保留的环境</h3>
      <ul className="flex min-w-0 flex-col gap-2">
        {backups.map((backup) => {
          const savedAt = pythonBackupSavedAt(backup);
          const label = `Python ${backup.version}（${savedAt}）`;
          return (
            <li key={backup.id} className="flex flex-wrap items-center justify-between gap-2">
              <div className="min-w-0 wrap-anywhere">
                <p className="text-sm">Python {backup.version}</p>
                <p className="text-xs text-muted-foreground">
                  {savedAt}{backup.deleting ? " · 删除未完成" : !backup.available && " · 基础解释器不可用"}
                </p>
              </div>
              <div className="ml-auto flex flex-wrap gap-2">
                {!backup.deleting && (
                  <Button
                    type="button"
                    size="sm"
                    variant="outline"
                    aria-label={`恢复 ${label}`}
                    disabled={disabled || !canRestore || !backup.available}
                    focusableWhenDisabled
                    onClick={() => onAction("restore_venv", backup)}
                  >
                    恢复
                  </Button>
                )}
                <Button
                  type="button"
                  size="sm"
                  variant="ghost"
                  aria-label={`${backup.deleting ? "继续删除" : "删除"} ${label} 的备份`}
                  disabled={disabled}
                  focusableWhenDisabled
                  onClick={() => onAction("delete_venv_backup", backup)}
                >
                  {backup.deleting ? "继续删除…" : "删除…"}
                </Button>
              </div>
            </li>
          );
        })}
      </ul>
    </section>
  );
}
