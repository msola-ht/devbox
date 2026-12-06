import { Fragment } from "react";

import { TruncatedPath } from "@/components/truncated-path";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import {
  Item,
  ItemContent,
  ItemDescription,
  ItemGroup,
  ItemSeparator,
  ItemTitle,
} from "@/components/ui/item";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import type { ToolDetection, ToolSource, ToolStatus } from "@/mygo";

export const statusLabels: Record<Exclude<ToolStatus, "available">, string> = {
  not_found: "当前环境未找到",
  unsupported: "当前平台不适用",
  failed: "检测失败",
  project_unavailable: "工作区目录不可用",
  unverified: "已有入口，来源待确认",
  execution_blocked: "已安装，运行受限",
};

const sourceLabels: Record<Exclude<ToolSource, "">, string> = {
  unknown: "未知",
  system: "系统自带",
  apple_developer_tools: "Apple 开发工具",
  homebrew: "Homebrew",
  fnm: "fnm",
  nvm: "nvm",
  nvm_windows: "nvm-windows",
  uv: "uv",
  corepack: "Corepack",
};

export function ToolResultsDialog({
  name,
  results,
}: {
  name: string;
  results: ToolDetection[];
}) {
  const label = `查看 ${name} 的 ${results.length} 条检测结果`;
  const primaryIndex = results.findIndex(({ status }) => status === "available");

  return (
    <Dialog>
      <Tooltip>
        <DialogTrigger
          render={
            <TooltipTrigger
              render={
                <Button
                  type="button"
                  variant="secondary"
                  size="icon-sm"
                  aria-label={label}
                />
              }
            />
          }
        >
          {results.length}
        </DialogTrigger>
        <TooltipContent>{label}</TooltipContent>
      </Tooltip>
      <DialogContent className="max-h-[calc(100dvh-2rem)] grid-cols-1 grid-rows-[auto_minmax(0,1fr)] sm:max-w-lg">
        <DialogHeader className="min-h-7 min-w-0 justify-center pr-8">
          <DialogTitle>{name} 安装详情</DialogTitle>
          <DialogDescription>共 {results.length} 条检测结果</DialogDescription>
        </DialogHeader>
        <ItemGroup
          className="-mx-1 -my-0.5 min-h-0 gap-3 overflow-y-auto rounded-sm px-1 py-0.5 focus-visible:outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
          aria-label={`${name} 检测结果`}
          tabIndex={0}
        >
          {results.map((result, index) => (
            <Fragment key={`${result.path}\0${result.status}\0${result.version}\0${index}`}>
              {index > 0 && <ItemSeparator />}
              <ToolResult result={result} primary={index === primaryIndex} />
            </Fragment>
          ))}
        </ItemGroup>
      </DialogContent>
    </Dialog>
  );
}

export function ToolResult({
  result,
  compact = false,
  primary = false,
  copyablePath = !compact,
}: {
  result: ToolDetection;
  compact?: boolean;
  primary?: boolean;
  copyablePath?: boolean;
}) {
  if (compact && result.status === "not_found") {
    if (!result.path) return <span>{statusLabels.not_found}</span>;
    return (
      <Tooltip>
        <TooltipTrigger
          render={
            <span
              className="rounded-sm focus-visible:outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
              tabIndex={0}
            />
          }
        >
          {statusLabels.not_found}
        </TooltipTrigger>
        <TooltipContent>
          <div className="flex min-w-0 flex-col wrap-anywhere">
            {result.message && <span>{result.message}</span>}
            <code>{result.path}</code>
          </div>
        </TooltipContent>
      </Tooltip>
    );
  }

  let title =
    result.status === "available"
      ? result.version
      : statusLabels[result.status];
  if (result.status === "not_found" && result.path && result.message) {
    title = result.message;
  }
  const role = compact ? undefined : "listitem";
  const path = result.path && <TruncatedPath path={result.path} copyable={copyablePath} />;

  if (compact && result.status === "available") {
    return (
      <div className="flex min-w-0 items-baseline gap-x-1.5">
        {result.source && (
          <span className="shrink-0 text-muted-foreground">
            <span className="sr-only">安装来源 </span>
            {sourceLabels[result.source]}
            {path && <span aria-hidden> ·</span>}
          </span>
        )}
        {path}
      </div>
    );
  }

  if (result.status === "failed" || result.status === "project_unavailable") {
    return (
      <div role={role}>
        <Alert variant="destructive">
          <AlertTitle>{title}</AlertTitle>
          <AlertDescription className="flex min-w-0 flex-col gap-1 wrap-anywhere">
            {result.message && <div>{result.message}</div>}
            {path}
          </AlertDescription>
        </Alert>
      </div>
    );
  }

  return (
    <Item className="p-0" role={role}>
      <ItemContent className="min-w-0">
        {title && (
          <ItemTitle className="line-clamp-none max-w-full wrap-anywhere">
            {title}
            {primary && (
              <span className="text-xs font-normal text-muted-foreground">· 当前优先</span>
            )}
          </ItemTitle>
        )}
        {result.status !== "not_found" && result.message && (
          <ItemDescription className="line-clamp-none wrap-anywhere">
            {result.message}
          </ItemDescription>
        )}
        {path}
        {result.source && (
          <ItemDescription className="line-clamp-none">
            安装来源 · {sourceLabels[result.source]}
          </ItemDescription>
        )}
      </ItemContent>
    </Item>
  );
}
