import { InfoCard, type InfoField } from "@/components/info-card";
import { formatBytes } from "@/features/system/formatters";
import type { SystemSnapshot } from "@/mygo";

interface SystemInfoCardProps {
  snapshot: SystemSnapshot | null;
  busy: boolean;
  failed: boolean;
  onRefresh: () => void;
}

function formatCollectedAt(value?: string) {
  if (!value) return undefined;
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return undefined;
  return `采集于 ${date.toLocaleString("zh-CN", {
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
  })}`;
}

export function SystemInfoCard({ snapshot, busy, failed, onRefresh }: SystemInfoCardProps) {
  const systemInfo = snapshot?.info;
  const isAppleSilicon =
    systemInfo?.os === "darwin" && systemInfo.cpuModel.startsWith("Apple ");
  const graphics = systemInfo?.gpus
    .map(({ model }) => model)
    .filter(Boolean)
    .join("、");
  const memory = formatBytes(systemInfo?.memoryTotalBytes);
  const disk = formatBytes(systemInfo?.diskTotalBytes);

  const items: InfoField[] = [
    {
      label: "操作系统",
      value: [systemInfo?.osName, systemInfo?.osVersion].filter(Boolean).join(" "),
    },
    {
      label: isAppleSilicon ? "芯片配置" : "处理器",
      value: systemInfo?.cpuModel,
    },
    ...(systemInfo && !isAppleSilicon
      ? [{ label: "图形处理器", value: graphics }]
      : []),
    {
      label: "内存与存储",
      value: systemInfo
        ? [memory ?? "内存容量暂不可用", disk ?? "硬盘容量暂不可用"].join(" · ")
        : undefined,
    },
  ];

  return (
    <InfoCard
      title="系统信息"
      description={formatCollectedAt(snapshot?.collectedAt)}
      items={items}
      gridClassName="@xs:grid-cols-2 @lg:grid-cols-3"
      hasData={snapshot !== null}
      busy={busy}
      failed={failed}
      refreshLabel="刷新系统信息"
      failedWithDataMessage="刷新失败，当前显示上次采集的信息。"
      failedEmptyMessage="暂时无法读取系统信息。"
      onRefresh={onRefresh}
    />
  );
}
