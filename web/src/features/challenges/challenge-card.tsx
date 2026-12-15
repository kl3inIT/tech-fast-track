import { Link } from "@tanstack/react-router"
import { LightbulbIcon } from "lucide-react"

import type { ChallengeBody } from "@/api/generated"
import { Badge } from "@/components/ui/badge"
import { Card, CardContent, CardFooter } from "@/components/ui/card"
import { Skeleton } from "@/components/ui/skeleton"

import { ChallengeCover } from "./challenge-cover"
import { ChallengeFacts } from "./challenge-facts"
import { deadlineOf } from "./deadline"

// A challenge in the grid: cover with the title on its scrim, then who set it, the deadline and what is offered, as
// Contra's challenge cards (Mobbin screen fa21806d) put the prize and time left under the cover. The hover is
// Upvora's post card (public/pages/Home/components/PostsContainer.scss:124-145 @cf85aef, AGPL-3.0): it lifts 1px, its
// edge takes the brand at 40% and the shadow is 0 14px 34px -22px rgba(0,0,0,.35); the title turns the brand colour.
export function ChallengeCard({ challenge }: { challenge: ChallengeBody }) {
  const closed = deadlineOf(challenge).closed
  return (
    <Link
      to="/challenges/$id"
      params={{ id: challenge.slug }}
      className="group/challenge block rounded-xl focus-visible:outline-none"
    >
      <Card className="h-full gap-0 py-0 transition-[border-color,box-shadow,transform] duration-160 ease-out group-hover/challenge:-translate-y-px group-hover/challenge:shadow-[0_14px_34px_-22px_rgba(0,0,0,.35)] group-hover/challenge:ring-brand/40 group-focus-visible/challenge:ring-2 group-focus-visible/challenge:ring-ring motion-reduce:transition-none motion-reduce:group-hover/challenge:translate-y-0">
        <ChallengeCover challenge={challenge} ratio={16 / 9}>
          <h2 className="line-clamp-2 font-heading text-lg leading-snug font-semibold text-balance transition-colors group-hover/challenge:text-brand-light">
            {challenge.title}
          </h2>
        </ChallengeCover>
        <CardContent className="flex-1 py-4">
          <ChallengeFacts challenge={challenge} clampOffered />
        </CardContent>
        <CardFooter className="justify-between gap-2 border-t py-3">
          <span className="inline-flex items-center gap-1.5 text-sm text-muted-foreground tabular-nums">
            <LightbulbIcon className="size-4" aria-hidden />
            {challenge.ideaCount} ý tưởng
          </span>
          <Badge variant={closed ? "secondary" : "outline"}>{closed ? "Đã đóng" : "Đang nhận ý tưởng"}</Badge>
        </CardFooter>
      </Card>
    </Link>
  )
}

export function ChallengeCardSkeleton() {
  return (
    <Card className="gap-0 py-0">
      <Skeleton className="aspect-video rounded-none" />
      <CardContent className="flex flex-col gap-3 py-4">
        <Skeleton className="h-3 w-24" />
        <Skeleton className="h-4 w-40" />
        <Skeleton className="h-1 w-full" />
        <Skeleton className="h-4 w-3/4" />
      </CardContent>
      <CardFooter className="border-t py-3">
        <Skeleton className="h-4 w-20" />
      </CardFooter>
    </Card>
  )
}
