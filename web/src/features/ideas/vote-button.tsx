// Copied from Quackback apps/web/src/components/public/vote-button.tsx @6ca7a1f (AGPL-3.0); changed: shadcn's toggle
// (Base UI) in place of the button, lucide's chevron for heroicons', the idea API's vote, Vietnamese labels, no
// board access or sign-in states (anyone may vote), the voted tint is the brand.
import { ChevronUpIcon } from "lucide-react"
import { useRef } from "react"

import { Toggle } from "@/components/ui/toggle"
import { cn } from "@/lib/utils"

import { useIdeaVote } from "./use-idea-vote"

type VoteButtonProps = {
  idea: { id: string; voted: boolean; voteCount: number }
  /** Compact horizontal variant for inline use */
  compact?: boolean
  /** Pill variant — vertical, self-stretches to parent height */
  pill?: boolean
  className?: string
}

export function VoteButton({ idea, compact = false, pill = false, className }: VoteButtonProps) {
  const arrow = useRef<SVGSVGElement>(null)
  const { voted, voteCount, isPending, toggle } = useIdeaVote(idea, () => {
    if (!window.matchMedia?.("(prefers-reduced-motion: reduce)").matches)
      arrow.current?.animate?.(
        [{ transform: "translateY(0)" }, { transform: "translateY(-3px)" }, { transform: "translateY(0)" }],
        { duration: 260, easing: "ease-out" },
      )
  })

  return (
    <Toggle
      data-testid="vote-button"
      pressed={voted}
      onPressedChange={toggle}
      aria-busy={isPending || undefined}
      aria-label={voted ? `Bỏ upvote (${voteCount} upvote)` : `Upvote ý tưởng này (${voteCount} upvote)`}
      className={cn(
        "group/vote relative flex h-auto min-w-0 shrink-0 items-center justify-center rounded-md border px-0",
        compact
          ? "flex-row gap-1 px-2.5 py-1.5 text-xs"
          : pill
            ? "flex-col gap-1 self-stretch px-3.5 py-1.5"
            : "w-12 flex-col gap-0.5 py-2",
        "cursor-pointer transition-colors duration-200",
        voted
          ? "border-primary/60 bg-primary/15 bg-clip-padding text-brand-ink aria-pressed:bg-primary/15 hover:bg-primary/20"
          : "border-border/50 bg-muted/40 text-muted-foreground hover:border-border hover:bg-muted/60 hover:text-foreground/80",
        isPending && "cursor-wait opacity-70",
        className,
      )}
    >
      <ChevronUpIcon
        ref={arrow}
        strokeWidth={2.5}
        className={cn(
          compact || pill ? "size-3.5" : "size-4",
          "transition-transform duration-200",
          !isPending && "group-hover/vote:-translate-y-0.5",
        )}
      />
      <span
        data-testid="vote-count"
        className={cn(
          "font-semibold tabular-nums",
          compact || pill ? "text-xs" : "text-sm",
          voted ? "text-brand-ink" : "text-foreground",
        )}
      >
        {voteCount}
      </span>
    </Toggle>
  )
}
