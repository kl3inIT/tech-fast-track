// Copied from Quackback apps/web/src/components/ui/status-badge.tsx @6ca7a1f (AGPL-3.0); changed: the class helper is
// this repository's `cn`.
import type { ReactElement } from "react"

import { cn } from "@/lib/utils"

interface StatusBadgeProps {
  name: string
  color?: string | null
  className?: string
}

/**
 * Status indicator displaying a colored dot with text.
 * Falls back to muted styling when no color is provided.
 */
export function StatusBadge({ name, color, className }: StatusBadgeProps): ReactElement {
  const dotStyles = color ? { backgroundColor: color } : undefined

  return (
    <span
      className={cn(
        "inline-flex items-center gap-1.5 text-xs font-medium text-foreground",
        !color && "text-muted-foreground",
        className,
      )}
    >
      <span
        className={cn("size-1.5 shrink-0 rounded-full", !color && "bg-muted-foreground")}
        style={dotStyles}
        aria-hidden="true"
      />
      {/* A workspace's status name keeps its own direction. */}
      <span dir="auto">{name}</span>
    </span>
  )
}
