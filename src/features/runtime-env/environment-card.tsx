import { InfoCard, type InfoField } from "@/components/info-card";
import type { EnvironmentInfo } from "@/mygo";

interface EnvironmentCardProps {
  info: EnvironmentInfo | null;
  busy: boolean;
  failed: boolean;
  onRefresh: () => void;
}

export function EnvironmentCard({ info, busy, failed, onRefresh }: EnvironmentCardProps) {
  const items: InfoField[] = [
    { label: "默认登录 Shell", value: info?.loginShell, mono: true },
    { label: "用户主目录", value: info?.homeDir, mono: true },
  ];

  return (
    <InfoCard
      title="运行环境"
      items={items}
      gridClassName="@xs:grid-cols-2"
      hasData={info !== null}
      busy={busy}
      failed={failed}
      refreshLabel="刷新运行环境"
      failedWithDataMessage="刷新失败，当前显示上次读取的环境。"
      failedEmptyMessage="暂时无法读取运行环境。"
      onRefresh={onRefresh}
    />
  );
}
