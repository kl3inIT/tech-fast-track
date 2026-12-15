// Copied from Quackback apps/web/src/components/ui/status-badge.tsx @6ca7a1f (AGPL-3.0); changed: takes an idea
// status and its owner-given Vietnamese name, coloured from index.css.
import { cn } from "@/lib/utils"

import { statusOf, type IdeaStatus } from "./meta"

export function StatusBadge({ status, className }: { status: IdeaStatus; className?: string }) {
  const { label, color } = statusOf(status)
  return (
    <span className={cn("inline-flex items-center gap-1.5 text-xs font-medium text-foreground", className)}>
      <span className="size-1.5 shrink-0 rounded-full" style={{ backgroundColor: color }} aria-hidden="true" />
      <span>{label}</span>
    </span>
  )
}
