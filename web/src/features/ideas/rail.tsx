// The right rail of the home page, ported from Upvora public/pages/Home/Home.page.tsx:180-245 and Home.page.scss:137-200
// @cf85aef (AGPL-3.0): panels with a 14px radius and 16px 18px padding, an 11.5px uppercase title (0.11em, bold), the
// call-to-action panel whose button breathes (index.css .cta-pulse). Changed: the open challenges in place of the
// status and product breakdowns, each a card with its cover (aspect-ratio, object-cover, a scrim under the title, owner
// 2026-12-15); no gradient behind the call to action (owner, 2026-12-15).
import { Link } from "@tanstack/react-router"
import { ArrowRightIcon, FlagIcon } from "lucide-react"
import type { ReactNode } from "react"

import type { ChallengeBody } from "@/api/generated"
import { AspectRatio } from "@/components/ui/aspect-ratio"
import { Button } from "@/components/ui/button"
import { Skeleton } from "@/components/ui/skeleton"
import { cn } from "@/lib/utils"

export function Panel({
  title,
  action,
  className,
  children,
}: {
  title: string
  action?: ReactNode
  className?: string
  children: ReactNode
}) {
  return (
    <section className={cn("rounded-[14px] border bg-card px-[18px] py-4", className)}>
      <div className="mb-3 flex items-center justify-between gap-2">
        <h2 className="text-[11.5px] font-bold tracking-[0.11em] text-muted-foreground uppercase">{title}</h2>
        {action}
      </div>
      {children}
    </section>
  )
}

export function CtaPanel({ onPost }: { onPost: () => void }) {
  return (
    <Panel title="Đăng ý tưởng" className="hidden lg:block">
      <p className="mb-3 text-[13.5px] leading-[1.55] text-muted-foreground">
        Ghi rõ ý tưởng giải quyết chuyện gì và cần gì để làm. Ai quan tâm sẽ upvote, góp ý hoặc vào làm cùng.
      </p>
      <Button
        className="cta-pulse h-auto w-full justify-center py-[13px] text-[15.5px] font-bold tracking-[-0.01em]"
        onClick={onPost}
      >
        Đăng ý tưởng
      </Button>
    </Panel>
  )
}

const DAY = 24 * 60 * 60 * 1000

export function deadlineLabel(challenge: ChallengeBody): string | null {
  if (challenge.status === "closed") return "Đã đóng nhận ý tưởng"
  if (!challenge.deadline) return null
  const days = Math.ceil((new Date(challenge.deadline).getTime() - Date.now()) / DAY)
  if (days < 0) return "Đã đóng nhận ý tưởng"
  return days === 0 ? "Hôm nay là hạn cuối" : `Còn ${days} ngày`
}

export function ChallengeRail({ challenges, loading }: { challenges: ChallengeBody[]; loading: boolean }) {
  const open = challenges.filter((c) => c.status === "open")
  if (!loading && open.length === 0) return null
  return (
    <Panel
      title="Đề bài đang mở"
      action={
        <Link
          to="/challenges"
          className="inline-flex items-center gap-1 rounded text-xs font-medium text-brand-ink hover:underline"
        >
          Xem tất cả
          <ArrowRightIcon className="size-3" />
        </Link>
      }
    >
      <ul className="-mx-[18px] flex snap-x gap-3 overflow-x-auto px-[18px] pb-1 lg:mx-0 lg:flex-col lg:overflow-visible lg:px-0 lg:pb-0">
        {loading
          ? [0, 1].map((i) => (
              <li key={i} className="w-64 shrink-0 lg:w-auto">
                <Skeleton className="h-36 w-full rounded-lg" />
              </li>
            ))
          : open.slice(0, 4).map((challenge) => (
              <li key={challenge.id} className="w-64 shrink-0 snap-start lg:w-auto">
                <ChallengeCard challenge={challenge} />
              </li>
            ))}
      </ul>
    </Panel>
  )
}

function ChallengeCard({ challenge }: { challenge: ChallengeBody }) {
  const deadline = deadlineLabel(challenge)
  return (
    <Link
      to="/challenges/$id"
      params={{ id: challenge.slug }}
      className="idea-card group block overflow-hidden rounded-lg border bg-card"
      data-testid="challenge-card"
    >
      {challenge.coverUrl ? (
        <AspectRatio ratio={16 / 9} className="overflow-hidden bg-muted">
          <img src={challenge.coverUrl} alt="" className="size-full object-cover" loading="lazy" />
          <div className="absolute inset-x-0 bottom-0 bg-linear-to-t from-black/70 via-black/30 to-transparent px-3 pt-8 pb-2.5">
            <h3 className="line-clamp-2 text-sm font-semibold text-white">{challenge.title}</h3>
          </div>
        </AspectRatio>
      ) : (
        <div className="flex items-start gap-2 px-3 pt-3">
          <FlagIcon className="mt-0.5 size-4 shrink-0 text-muted-foreground" />
          <h3 className="idea-card__title line-clamp-2 text-sm font-semibold transition-colors">{challenge.title}</h3>
        </div>
      )}
      <div className="grid gap-0.5 px-3 py-2.5 text-xs text-muted-foreground">
        {challenge.setBy && (
          <div className="flex gap-1">
            <span>Người đặt đề:</span>
            <span className="truncate font-medium text-foreground">{challenge.setBy}</span>
          </div>
        )}
        <div className="flex items-center gap-2">
          {deadline && <span>{deadline}</span>}
          {deadline && <span aria-hidden>·</span>}
          <span className="tabular-nums">{challenge.ideaCount} ý tưởng</span>
        </div>
      </div>
    </Link>
  )
}
