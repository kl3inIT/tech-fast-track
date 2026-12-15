// Copied from Quackback apps/web/src/components/public/similar-posts-card.tsx @6ca7a1f (AGPL-3.0); changed: the idea
// API's similar ideas, a static count in place of the vote pill (the list does not say whether the viewer voted),
// lucide's Lightbulb, the owner's words.
import { AnimatePresence, motion } from "framer-motion"
import { LightbulbIcon } from "lucide-react"
import { memo, useLayoutEffect, useRef, useState } from "react"

import type { SimilarBody } from "@/api/generated"
import { cn } from "@/lib/utils"

import { StatusBadge } from "./status-badge"

function useContentHeight() {
  const ref = useRef<HTMLDivElement>(null)
  const [height, setHeight] = useState(0)

  useLayoutEffect(() => {
    const element = ref.current
    if (!element) return
    const observer = new ResizeObserver((entries) => {
      const entry = entries[0]
      if (entry) setHeight(entry.contentRect.height)
    })
    observer.observe(element)
    return () => observer.disconnect()
  }, [])

  return { ref, height }
}

const MAX_SIMILAR = 3

export const SimilarIdeasCard = memo(function SimilarIdeasCard({
  ideas,
  show,
  className,
}: {
  ideas: SimilarBody[]
  show: boolean
  className?: string
}) {
  const showCard = show && ideas.length > 0
  const { ref: contentRef, height: measuredHeight } = useContentHeight()

  return (
    <AnimatePresence>
      {showCard && (
        <motion.div
          initial={{ opacity: 0, height: 0 }}
          animate={{ opacity: 1, height: measuredHeight || "auto" }}
          exit={{ opacity: 0, height: 0 }}
          transition={{ duration: 0.15, ease: "easeOut" }}
          className={cn("overflow-hidden", className)}
          data-testid="similar-ideas"
        >
          <div ref={contentRef}>
            <p className="mb-2 flex items-center gap-1.5 text-xs text-muted-foreground">
              <LightbulbIcon className="size-3.5 text-muted-foreground" />
              Có ý tưởng gần giống rồi. Bạn có thể upvote hoặc góp ý ở đó.
            </p>
            <div className="space-y-1.5">
              {ideas.slice(0, MAX_SIMILAR).map((idea) => (
                <a
                  key={idea.id}
                  href={`/ideas/${idea.id}`}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="flex w-full cursor-pointer items-center gap-2.5 rounded-lg px-2 py-1.5 text-start transition-colors hover:bg-muted/30"
                >
                  <span className="flex w-10 shrink-0 flex-col items-center rounded-md border border-border/50 bg-muted/40 py-1 text-xs font-semibold text-foreground tabular-nums">
                    {idea.voteCount}
                  </span>
                  <div className="min-w-0 flex-1">
                    <StatusBadge status={idea.status} className="font-normal text-muted-foreground" />
                    <p className="line-clamp-1 text-sm font-semibold text-foreground">{idea.title}</p>
                  </div>
                </a>
              ))}
            </div>
          </div>
        </motion.div>
      )}
    </AnimatePresence>
  )
})
