// The chip is Quackback's tag chip (apps/web/src/components/public/post-card.tsx:507-508 @6ca7a1f, AGPL-3.0), with a
// lucide icon per kind of need (owner, 2026-12-15). Changed: the neutral muted tint in place of a tag's colour.
import type { NeedBody } from "@/api/generated"
import { cn } from "@/lib/utils"

import { needKindOf } from "./meta"

export function NeedChip({ need, className }: { need: NeedBody; className?: string }) {
  const kind = needKindOf(need.kind)
  return (
    <span
      className={cn(
        "inline-flex max-w-full items-center gap-1 rounded bg-muted px-1.5 py-0.5 text-[11px] font-medium text-foreground/80",
        className,
      )}
      title={kind.label}
    >
      <kind.icon className="size-3 shrink-0 text-muted-foreground" aria-label={kind.label} />
      <span className="truncate">{need.text}</span>
    </span>
  )
}

const SHOWN = 3

export function NeedsLine({ needs }: { needs: NeedBody[] }) {
  if (needs.length === 0) return null
  return (
    <div className="mt-1.5 flex min-w-0 flex-wrap items-center gap-1">
      <span className="text-xs text-muted-foreground">Cần:</span>
      {needs.slice(0, SHOWN).map((need, i) => (
        <NeedChip key={i} need={need} />
      ))}
      {needs.length > SHOWN && <span className="text-xs text-muted-foreground">+{needs.length - SHOWN}</span>}
    </div>
  )
}
