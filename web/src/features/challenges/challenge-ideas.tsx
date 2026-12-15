import { useQuery } from "@tanstack/react-query"
import { LightbulbIcon } from "lucide-react"

import { listIdeasOptions } from "@/api/generated/@tanstack/react-query.gen"
import { Empty, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/ui/empty"
import { IdeaCard, IdeaCardSkeleton } from "@/features/ideas/idea-card"

// A challenge's ideas, most upvoted first, on the feed's post card.
export function ChallengeIdeas({ challengeId }: { challengeId: string }) {
  const ideas = useQuery(listIdeasOptions({ query: { challengeId, sort: "top", limit: 50 } }))

  if (ideas.isPending)
    return (
      <div className="flex flex-col gap-3">
        {[0, 1, 2].map((i) => (
          <IdeaCardSkeleton key={i} />
        ))}
      </div>
    )

  const items = ideas.data?.items ?? []
  if (items.length === 0)
    return (
      <Empty className="border bg-card">
        <EmptyHeader>
          <EmptyMedia className="[&_svg:not([class*='size-'])]:size-4">
            <LightbulbIcon />
          </EmptyMedia>
          <EmptyTitle>Chưa có ý tưởng nào cho đề này.</EmptyTitle>
        </EmptyHeader>
      </Empty>
    )

  return (
    <div className="flex flex-col gap-3">
      {items.map((idea) => (
        <IdeaCard key={idea.id} idea={idea} />
      ))}
    </div>
  )
}
