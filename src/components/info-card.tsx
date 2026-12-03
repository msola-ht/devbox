import { AlertCircleIcon, RefreshCwIcon } from "lucide-react";

import { Alert, AlertAction, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardAction,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyTitle,
} from "@/components/ui/empty";
import {
  Item,
  ItemContent,
  ItemDescription,
  ItemGroup,
  ItemTitle,
} from "@/components/ui/item";
import { Skeleton } from "@/components/ui/skeleton";
import { Spinner } from "@/components/ui/spinner";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import { cn } from "@/lib/utils";

export interface InfoField {
  label: string;
  value?: string | null;
  mono?: boolean;
}

interface InfoCardProps {
  title: string;
  description?: string;
  items: InfoField[];
  gridClassName: string;
  hasData: boolean;
  busy: boolean;
  failed: boolean;
  refreshLabel: string;
  failedWithDataMessage: string;
  failedEmptyMessage: string;
  onRefresh: () => void;
}

export function InfoCard({
  title,
  description,
  items,
  gridClassName,
  hasData,
  busy,
  failed,
  refreshLabel,
  failedWithDataMessage,
  failedEmptyMessage,
  onRefresh,
}: InfoCardProps) {
  const loading = !hasData && busy;
  const activeRefreshLabel = busy ? `正在${refreshLabel}` : refreshLabel;

  return (
    <Card>
      <CardHeader>
        <CardTitle>{title}</CardTitle>
        {description && <CardDescription>{description}</CardDescription>}
        <CardAction>
          <Tooltip>
            <TooltipTrigger
              render={
                <Button
                  type="button"
                  variant="ghost"
                  size="icon-sm"
                  disabled={busy}
                  focusableWhenDisabled
                  aria-label={activeRefreshLabel}
                  onClick={onRefresh}
                >
                  {busy ? <Spinner aria-hidden /> : <RefreshCwIcon aria-hidden />}
                </Button>
              }
            />
            <TooltipContent>{activeRefreshLabel}</TooltipContent>
          </Tooltip>
        </CardAction>
      </CardHeader>
      <CardContent className="@container flex flex-col gap-4">
        {failed && (
          <Alert variant="destructive">
            <AlertCircleIcon aria-hidden />
            <AlertDescription>
              {hasData ? failedWithDataMessage : failedEmptyMessage}
            </AlertDescription>
            <AlertAction>
              <Button
                type="button"
                size="sm"
                variant="outline"
                disabled={busy}
                focusableWhenDisabled
                onClick={onRefresh}
              >
                {busy && <Spinner data-icon="inline-start" aria-hidden />}
                重试
              </Button>
            </AlertAction>
          </Alert>
        )}
        {hasData || loading ? (
          <ItemGroup
            className={cn("grid", gridClassName)}
            aria-label={loading ? `正在读取${title}` : title}
            aria-busy={busy}
          >
            {items.map(({ label, value, mono }) => (
              <Item key={label} className="min-w-0 p-0" role="listitem">
                <ItemContent className="min-w-0">
                  <ItemDescription>{label}</ItemDescription>
                  {loading ? (
                    <Skeleton className="h-5 w-24" />
                  ) : mono && value ? (
                    <ItemTitle className="line-clamp-none">
                      <code className="wrap-anywhere font-normal">{value}</code>
                    </ItemTitle>
                  ) : value ? (
                    <ItemTitle className="line-clamp-none wrap-anywhere">
                      {value}
                    </ItemTitle>
                  ) : (
                    <ItemTitle className="line-clamp-none font-normal text-muted-foreground">
                      暂不可用
                    </ItemTitle>
                  )}
                </ItemContent>
              </Item>
            ))}
          </ItemGroup>
        ) : !failed ? (
          <Empty className="border py-6">
            <EmptyHeader>
              <EmptyTitle>暂无{title}</EmptyTitle>
              <EmptyDescription>点击下方按钮重新读取当前环境数据。</EmptyDescription>
            </EmptyHeader>
            <EmptyContent>
              <Button type="button" size="sm" variant="outline" onClick={onRefresh}>
                <RefreshCwIcon data-icon="inline-start" aria-hidden />
                {refreshLabel}
              </Button>
            </EmptyContent>
          </Empty>
        ) : null}
      </CardContent>
    </Card>
  );
}
