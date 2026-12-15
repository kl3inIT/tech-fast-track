import { useQuery } from "@tanstack/react-query"
import { Link } from "@tanstack/react-router"
import { ChevronUpIcon, LightbulbIcon, MessageCircleIcon, UsersIcon } from "lucide-react"

import type { IdeaBody } from "@/api/generated"
import { listIdeasOptions } from "@/api/generated/@tanstack/react-query.gen"
import { StatusBadge } from "@/components/status-badge"
import { Empty, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/ui/empty"
import { Skeleton } from "@/components/ui/skeleton"
import { ideaStatusOf } from "@/lib/idea-status"

// A small list of a challenge's ideas, most upvoted first. It keeps to the post card's order of things (Quackback
// apps/web/src/components/public/post-card.tsx: the vote count at the start, the title clamped, the status and the
// meta row under it) and is meant to give way to the feed's full post card.
export function ChallengeIdeas({ challengeId }: { challengeId: string }) {
  const ideas = useQuery(listIdeasOptions({ query: { challengeId, sort: "top", limit: 50 } }))

  if (ideas.isPending)
    return (
      <div className="flex flex-col gap-3">
        {[0, 1, 2].map((i) => (
          <Skeleton key={i} className="h-20 w-full rounded-xl" />
        ))}
      </div>
    )

  const items = ideas.data?.items ?? []
  if (items.length === 0)
    return (
      <Empty className="border bg-card">
        <EmptyHeader>
          <EmptyMedia variant="icon">
            <LightbulbIcon />
          </EmptyMedia>
          <EmptyTitle>Chưa có ý tưởng nào cho đề này.</EmptyTitle>
        </EmptyHeader>
      </Empty>
    )

  return (
    <ul className="flex flex-col gap-3">
      {items.map((idea) => (
        <li key={idea.id}>
          <IdeaRow idea={idea} />
        </li>
      ))}
    </ul>
  )
}

function IdeaRow({ idea }: { idea: IdeaBody }) {
  const status = ideaStatusOf(idea.status)
  return (
    <Link
      to="/ideas/$id"
      params={{ id: idea.id }}
      className="group/idea flex gap-4 rounded-xl border bg-card p-4 transition-[border-color,box-shadow,transform] duration-160 ease-out hover:-translate-y-px hover:border-brand/40 hover:shadow-[0_14px_34px_-22px_rgba(0,0,0,.35)] motion-reduce:transition-none motion-reduce:hover:translate-y-0"
    >
      <div
        className={`flex w-12 shrink-0 flex-col items-center justify-center rounded-lg border py-1.5 text-sm font-semibold tabular-nums ${idea.voted ? "border-brand/40 text-brand-dark dark:text-brand-light" : "text-foreground"}`}
        aria-label={`${idea.voteCount} lượt upvote`}
      >
        <ChevronUpIcon className="size-4" aria-hidden />
        {idea.voteCount}
      </div>
      <div className="flex min-w-0 flex-1 flex-col gap-1.5">
        <h3 className="line-clamp-2 font-medium text-balance transition-colors group-hover/idea:text-brand-dark dark:group-hover/idea:text-brand-light">
          {idea.title}
        </h3>
        {idea.description && <p className="line-clamp-2 text-sm text-muted-foreground">{idea.description}</p>}
        <div className="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-muted-foreground">
          <StatusBadge name={status.label} color={status.color} />
          <span>{idea.author.name}</span>
          <span className="inline-flex items-center gap-1 tabular-nums">
            <MessageCircleIcon className="size-3.5" aria-hidden />
            {idea.commentCount}
          </span>
          <span className="inline-flex items-center gap-1 tabular-nums">
            <UsersIcon className="size-3.5" aria-hidden />
            {idea.joinCount} người tham gia
          </span>
        </div>
      </div>
    </Link>
  )
}
