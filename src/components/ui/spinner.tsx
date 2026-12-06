import { cn } from "cn"
import { Loader2Icon } from "lucide-react"

function Spinner({
  className,
  ...props
}: React.ComponentProps<"svg"> & { "data-icon"?: string }) {
  const isHidden = props["aria-hidden"] === true || props["aria-hidden"] === "true"
  const hasDataIcon = props["data-icon"] !== undefined

  return (
    <Loader2Icon
      data-slot="spinner"
      role={isHidden ? undefined : "status"}
      aria-label={isHidden ? undefined : "加载中"}
      className={cn(!hasDataIcon && "size-4", "animate-spin", className)}
      {...props}
    />
  )
}

export { Spinner }
