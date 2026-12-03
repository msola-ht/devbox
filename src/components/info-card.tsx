import { RefreshCwIcon } from "lucide-react";

import { Alert, AlertDescription } from "@/components/ui/alert";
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
            <AlertDescription className="flex flex-wrap items-center gap-2">
              {hasData ? failedWithDataMessage : failedEmptyMessage}
              <Button type="button" size="sm" variant="outline" disabled={busy} onClick={onRefresh}>
                重试
              </Button>
            </AlertDescription>
          </Alert>
        )}
        {(hasData || loading) && (
          <ItemGroup
            className={cn("grid", gridClassName)}
            aria-label={loading ? `正在读取${title}` : title}
            aria-live="polite"
            aria-busy={busy}
          >
            {items.map(({ label, value, mono }) => (
              <Item key={label} className="min-w-0 p-0" role="listitem">
                <ItemContent className="min-w-0">
                  <ItemDescription>{label}</ItemDescription>
                  {loading ? (
                    <Skeleton className="h-5 w-24" />
                  ) : mono && value ? (
                    <ItemTitle title={value}>
                      <code className="wrap-anywhere font-normal">{value}</code>
                    </ItemTitle>
                  ) : (
                    <ItemTitle title={value || undefined}>
                      {value || "暂不可用"}
                    </ItemTitle>
                  )}
                </ItemContent>
              </Item>
            ))}
          </ItemGroup>
        )}
      </CardContent>
    </Card>
  );
}
