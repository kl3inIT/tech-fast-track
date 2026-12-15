// Copied from Quackback apps/web/src/components/public/post-card.tsx @6ca7a1f (AGPL-3.0); changed: the idea API's
// fields, the needs in place of tags, the challenge beside the status where Quackback links the changelog, joiners
// beside comments, Vietnamese, no admin or author quick actions. The card's hover is Upvora's (index.css .idea-card).
import { Link } from "@tanstack/react-router"
import { MessageCircleIcon, UsersIcon } from "lucide-react"

import type { IdeaBody } from "@/api/generated"
import { Skeleton } from "@/components/ui/skeleton"
import { cn } from "@/lib/utils"

import { AuthorAvatar, AuthorName } from "./author-avatar"
import { NeedsLine } from "./needs-chips"
import { StatusBadge } from "./status-badge"
import { TimeAgo } from "./time-ago"
import { VoteButton } from "./vote-button"

export function IdeaCard({ idea }: { idea: IdeaBody }) {
  const isDone = idea.status === "done"
  return (
    <div
      className="post-card idea-card relative rounded-lg border bg-card shadow-raise"
      data-testid="idea-card"
      data-idea-id={idea.id}
    >
      <div className="flex items-start gap-4 p-4">
        <VoteButton idea={idea} />

        <div className="min-w-0 flex-1">
          <div className="mb-1 flex min-w-0 items-center gap-2">
            <StatusBadge status={idea.status} className="shrink-0" />
            {idea.challenge && (
              <Link
                to="/challenges/$id"
                params={{ id: idea.challenge.slug }}
                className="truncate text-xs text-muted-foreground underline-offset-2 hover:text-foreground hover:underline"
              >
                {idea.challenge.title}
              </Link>
            )}
          </div>
          <h3
            className={cn(
              "idea-card__title line-clamp-2 font-heading text-base font-semibold transition-colors sm:line-clamp-1",
              isDone ? "text-muted-foreground" : "text-foreground",
            )}
          >
            <Link to="/ideas/$id" params={{ id: idea.id }} className="post-card__link">
              {idea.title}
            </Link>
          </h3>

          {idea.description && <p className="mt-1 line-clamp-1 text-sm text-muted-foreground">{idea.description}</p>}

          <NeedsLine needs={idea.needs ?? []} />

          <div className="mt-2.5 flex items-center gap-2 text-xs text-muted-foreground">
            <span className="inline-flex min-w-0 items-center gap-2">
              <AuthorAvatar author={idea.author} size="sm" />
              <AuthorName author={idea.author} className="truncate" />
            </span>
            <span>·</span>
            <TimeAgo date={idea.createdAt} className="shrink-0" />
            <span className="ms-auto flex shrink-0 items-center gap-3">
              {idea.joinCount > 0 && (
                <span className="flex items-center gap-1" title="người tham gia">
                  <UsersIcon className="size-3.5" />
                  <span className="tabular-nums">{idea.joinCount}</span>
                </span>
              )}
              {idea.commentCount > 0 && (
                <span className="flex items-center gap-1" title="bình luận">
                  <MessageCircleIcon className="size-3.5" />
                  <span className="tabular-nums">{idea.commentCount}</span>
                </span>
              )}
            </span>
          </div>
        </div>
      </div>
    </div>
  )
}

// Learned from Quackback apps/web/src/components/public/post-detail/comments-section.tsx:24-35 @6ca7a1f (AGPL-3.0):
// skeleton rows shaped like what they stand for.
export function IdeaCardSkeleton() {
  return (
    <div className="rounded-lg border bg-card p-4 shadow-raise" data-testid="idea-card-skeleton">
      <div className="flex items-start gap-4">
        <Skeleton className="h-14 w-12 shrink-0" />
        <div className="flex-1 space-y-2">
          <Skeleton className="h-3 w-20" />
          <Skeleton className="h-4 w-3/4" />
          <Skeleton className="h-3 w-full" />
          <div className="flex items-center gap-2 pt-1">
            <Skeleton className="size-6 rounded-full" />
            <Skeleton className="h-3 w-32" />
          </div>
        </div>
      </div>
    </div>
  )
}
