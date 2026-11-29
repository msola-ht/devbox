import { isMyGo } from "mygo-runtime";

import { EnvironmentCard } from "@/features/runtime-env/environment-card";
import { SystemInfoCard } from "@/features/system/system-info-card";
import { useRefreshable } from "@/hooks/use-refreshable";
import { EnvironmentService, SystemService } from "@/mygo";

import { ProjectDirectoryBar } from "./project-directory-bar";

export function WorkspacePage() {
  const system = useRefreshable(SystemService.get);
  const environment = useRefreshable(EnvironmentService.get);

  return (
    <div className="@container flex flex-col gap-4">
      {isMyGo() && <ProjectDirectoryBar />}
      <div className="grid gap-4 @3xl:grid-cols-2">
        <SystemInfoCard
          snapshot={system.data}
          busy={system.pending !== null}
          failed={system.failed}
          onRefresh={() => void system.refresh()}
        />
        <EnvironmentCard
          info={environment.data}
          busy={environment.pending !== null}
          failed={environment.failed}
          onRefresh={() => void environment.refresh()}
        />
      </div>
    </div>
  );
}
