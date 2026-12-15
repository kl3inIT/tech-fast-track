import { useQuery } from "@tanstack/react-query"
import { createFileRoute, Link } from "@tanstack/react-router"
import { FlagIcon } from "lucide-react"

import { messageOf } from "@/api/client"
import { listChallengesOptions } from "@/api/generated/@tanstack/react-query.gen"
import { Button } from "@/components/ui/button"
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/ui/empty"
import { ChallengeCard, ChallengeCardSkeleton } from "@/features/challenges/challenge-card"

// The challenges as a grid of cover cards, the open ones first as the server orders them; the cards are Contra's
// challenge cards (Mobbin screen fa21806d) with Upvora's panel and card values. A failed load is the feed's error
// state (features/ideas/feed.tsx).
export const Route = createFileRoute("/_portal/challenges/")({
  component: ChallengesPage,
})

function ChallengesPage() {
  const challenges = useQuery(listChallengesOptions())
  const items = challenges.data?.items ?? []

  return (
    <div className="flex flex-col gap-6">
      <h1 className="font-heading text-2xl font-semibold tracking-tight text-balance">Đề bài</h1>
      {challenges.isPending ? (
        <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
          {[0, 1, 2].map((i) => (
            <ChallengeCardSkeleton key={i} />
          ))}
        </div>
      ) : challenges.isError ? (
        <Empty className="border bg-card">
          <EmptyHeader>
            <EmptyTitle>Chưa tải được đề bài.</EmptyTitle>
            <EmptyDescription>{messageOf(challenges.error)}</EmptyDescription>
          </EmptyHeader>
          <EmptyContent>
            <Button variant="outline" size="sm" onClick={() => void challenges.refetch()}>
              Thử lại
            </Button>
          </EmptyContent>
        </Empty>
      ) : items.length === 0 ? (
        <Empty className="border bg-card">
          <EmptyHeader>
            <EmptyMedia className="[&_svg:not([class*='size-'])]:size-4">
              <FlagIcon />
            </EmptyMedia>
            <EmptyTitle>Chưa có đề bài nào. Bạn cứ đăng ý tưởng theo đề tự do.</EmptyTitle>
          </EmptyHeader>
          <EmptyContent>
            <Button render={<Link to="/" />}>Xem các ý tưởng</Button>
          </EmptyContent>
        </Empty>
      ) : (
        <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
          {items.map((c) => (
            <ChallengeCard key={c.id} challenge={c} />
          ))}
        </div>
      )}
    </div>
  )
}
