import { useQuery } from "@tanstack/react-query"
import { createFileRoute, Link } from "@tanstack/react-router"
import { ArrowLeftIcon, FlagIcon, LightbulbIcon } from "lucide-react"

import { problemOf } from "@/api/client"
import type { ChallengeBody } from "@/api/generated"
import { getChallengeOptions } from "@/api/generated/@tanstack/react-query.gen"
import { buttonVariants } from "@/components/ui/button"
import { Empty, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/ui/empty"
import { Skeleton } from "@/components/ui/skeleton"
import { ChallengeCover } from "@/features/challenges/challenge-cover"
import { ChallengeFacts } from "@/features/challenges/challenge-facts"
import { ChallengeIdeas } from "@/features/challenges/challenge-ideas"
import { deadlineOf } from "@/features/challenges/deadline"

// One challenge: its cover with the title, its words and ideas, and a rail panel with who set it, the deadline, what
// is offered and the way to post an idea for it. The rail is Upvora's (public/pages/Home/Home.page.tsx:180-187 and
// Home.page.scss:44-60, 141-180 @cf85aef, AGPL-3.0): a 14px-round panel, 16px 18px of padding, sticky on wide screens,
// after the main column on a phone.
export const Route = createFileRoute("/_portal/challenges/$id")({
  component: ChallengePage,
})

function ChallengePage() {
  const { id } = Route.useParams()
  const challenge = useQuery({ ...getChallengeOptions({ path: { slug: id } }), retry: false })

  return (
    <div className="flex flex-col gap-4">
      <Link
        to="/challenges"
        className="inline-flex min-h-10 w-fit items-center gap-1 text-sm text-muted-foreground hover:text-foreground"
      >
        <ArrowLeftIcon className="size-4" />
        Tất cả đề bài
      </Link>
      {challenge.isPending ? (
        <div className="flex flex-col gap-4">
          <Skeleton className="aspect-video w-full rounded-xl sm:aspect-[3/1]" />
          <Skeleton className="h-24 w-full rounded-xl" />
        </div>
      ) : challenge.isError || !challenge.data ? (
        <Empty className="border bg-card">
          <EmptyHeader>
            <EmptyMedia className="[&_svg:not([class*='size-'])]:size-4">
              <FlagIcon />
            </EmptyMedia>
            <EmptyTitle>
              {problemOf(challenge.error).status === 404 ? "Không tìm thấy đề bài này" : "Chưa tải được đề bài này"}
            </EmptyTitle>
          </EmptyHeader>
        </Empty>
      ) : (
        <ChallengeView challenge={challenge.data} />
      )}
    </div>
  )
}

function ChallengeView({ challenge }: { challenge: ChallengeBody }) {
  const closed = deadlineOf(challenge).closed
  return (
    <div className="flex flex-col gap-6">
      <div className="overflow-hidden rounded-xl ring-1 ring-foreground/10">
        <ChallengeCover challenge={challenge} ratio={3} className="max-sm:aspect-video">
          <h1 className="font-heading text-2xl leading-tight font-semibold text-balance sm:text-3xl">
            {challenge.title}
          </h1>
        </ChallengeCover>
      </div>
      <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_320px] lg:gap-8">
        <div className="flex flex-col gap-6">
          {challenge.description && (
            <p className="max-w-prose leading-relaxed whitespace-pre-line">{challenge.description}</p>
          )}
          <section className="flex flex-col gap-3">
            <h2 className="flex items-center gap-2 font-heading text-lg font-semibold">
              <LightbulbIcon className="size-5 text-muted-foreground" aria-hidden />
              <span className="tabular-nums">{challenge.ideaCount} ý tưởng</span>
            </h2>
            <ChallengeIdeas challengeId={challenge.id} />
          </section>
        </div>
        <aside className="order-first lg:order-none">
          <div className="flex flex-col gap-4 rounded-[14px] border bg-card px-[18px] py-4 lg:sticky lg:top-24">
            <ChallengeFacts challenge={challenge} />
            {!closed && (
              <Link
                to="/"
                search={{ challenge: challenge.slug }}
                hash="composer"
                className={buttonVariants({ size: "lg", className: "h-11 w-full" })}
              >
                Đăng ý tưởng cho đề này
              </Link>
            )}
          </div>
        </aside>
      </div>
    </div>
  )
}
