// Copied from Quackback apps/web/src/components/public/feedback/portal-filter-panel.tsx @6ca7a1f (AGPL-3.0), with its
// status pill and count from feedback/filter-pill.tsx:24-62 and filter-pill-groups.tsx:26-30; changed: challenges in
// place of boards (with "Đề tự do"), the five idea statuses, no views or tags, contrast-safe pressed count, Vietnamese.
import { useId, type ReactNode } from "react"

import type { ChallengeBody } from "@/api/generated"
import { cn } from "@/lib/utils"

import { statuses, type IdeaStatus } from "./meta"

export type FeedFilters = { challenge?: string; status?: IdeaStatus }

export const rowClass = (active: boolean) =>
  cn(
    "flex w-full max-w-full items-center gap-2 rounded-full px-3 py-1.5 text-start text-sm transition-colors",
    active ? "bg-muted font-medium text-foreground" : "text-muted-foreground hover:bg-muted/50 hover:text-foreground",
  )

export function PanelSection({ title, children }: { title: string; children: ReactNode }) {
  const headingId = useId()
  return (
    <fieldset aria-labelledby={headingId} className="m-0 min-w-0 border-0 px-3 py-3">
      <h2 id={headingId} className="px-1 pb-2 text-xs font-semibold tracking-wider text-muted-foreground uppercase">
        {title}
      </h2>
      {children}
    </fieldset>
  )
}

function FilterPill({
  pressed,
  onClick,
  color,
  count,
  size,
  children,
}: {
  pressed: boolean
  onClick: () => void
  color?: string
  count?: string
  size: "sm" | "md"
  children: ReactNode
}) {
  return (
    <button
      type="button"
      aria-pressed={pressed}
      onClick={onClick}
      className={cn(
        "inline-flex max-w-full cursor-pointer items-center gap-1.5 rounded-full border font-medium transition-colors",
        size === "md" ? "h-10 px-3 text-sm" : "h-7 px-2.5 text-xs",
        pressed
          ? "border-foreground bg-foreground text-background"
          : "border-border bg-card text-muted-foreground hover:bg-muted/60 hover:text-foreground",
      )}
    >
      {color && <span aria-hidden className="size-1.5 shrink-0 rounded-full" style={{ backgroundColor: color }} />}
      <span className="min-w-0 truncate">{children}</span>
      {count && (
        <>
          {" "}
          <span
            className={cn(
              "shrink-0 font-normal tabular-nums",
              pressed ? "text-background/80" : "text-muted-foreground",
            )}
          >
            {count}
          </span>
        </>
      )}
    </button>
  )
}

type FilterPanelProps = {
  filters: FeedFilters
  setFilters: (updates: FeedFilters) => void
  challenges: ChallengeBody[]
  statusCounts?: Record<string, number>
  /** The phone sheet puts Status before the challenge list. */
  layout?: "sidebar" | "sheet"
}

export function FilterPanel({ filters, setFilters, challenges, statusCounts, layout = "sidebar" }: FilterPanelProps) {
  const size = layout === "sheet" ? "md" : "sm"

  const challengeSection = (
    <PanelSection key="challenges" title="Đề bài">
      <div className="space-y-1">
        <button
          type="button"
          aria-pressed={!filters.challenge}
          onClick={() => setFilters({ challenge: undefined })}
          className={rowClass(!filters.challenge)}
        >
          <span className="truncate">Tất cả đề bài</span>
        </button>
        {challenges.map((challenge) => (
          <button
            key={challenge.id}
            type="button"
            aria-pressed={filters.challenge === challenge.slug}
            onClick={() => setFilters({ challenge: challenge.slug })}
            className={rowClass(filters.challenge === challenge.slug)}
          >
            <span className="min-w-0 truncate">{challenge.title}</span>
            {challenge.ideaCount > 0 && (
              <span className="ms-auto shrink-0 ps-1 text-xs text-muted-foreground tabular-nums">
                {challenge.ideaCount}
              </span>
            )}
          </button>
        ))}
        <button
          type="button"
          aria-pressed={filters.challenge === "free"}
          onClick={() => setFilters({ challenge: "free" })}
          className={rowClass(filters.challenge === "free")}
        >
          <span className="truncate">Đề tự do</span>
        </button>
      </div>
    </PanelSection>
  )

  const statusSection = (
    <PanelSection key="status" title="Trạng thái">
      <div className="flex flex-wrap gap-1.5 px-1">
        {statuses.map((status) => {
          const count = statusCounts?.[status.value]
          return (
            <FilterPill
              key={status.value}
              size={size}
              color={status.color}
              count={count ? count.toLocaleString("vi-VN") : undefined}
              pressed={filters.status === status.value}
              onClick={() => setFilters({ status: filters.status === status.value ? undefined : status.value })}
            >
              {status.label}
            </FilterPill>
          )
        })}
      </div>
    </PanelSection>
  )

  return (
    <div
      className={cn(
        "divide-y divide-border/50",
        layout === "sheet" ? "overflow-hidden rounded-lg border bg-card" : "rounded-[14px] border bg-card",
      )}
    >
      {layout === "sheet" ? [statusSection, challengeSection] : [challengeSection, statusSection]}
    </div>
  )
}
