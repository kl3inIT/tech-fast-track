import type { ChallengeBody } from "@/api/generated"
import { Progress } from "@/components/ui/progress"

import { deadlineOf, formatDate } from "./deadline"

// The small uppercase labels are Upvora's rail panel titles (public/pages/Home/Home.page.scss:166-173 @cf85aef,
// AGPL-3.0): 11.5px, bold, 0.11em tracking, muted.
export function FactLabel({ children }: { children: React.ReactNode }) {
  return <dt className="text-[11.5px] font-bold tracking-[0.11em] text-muted-foreground uppercase">{children}</dt>
}

// "Người đặt đề", "Hạn" with its progress, and "Được hỗ trợ", as the card and the challenge page show them.
export function ChallengeFacts({ challenge, clampOffered }: { challenge: ChallengeBody; clampOffered?: boolean }) {
  const deadline = deadlineOf(challenge)
  return (
    <dl className="flex flex-col gap-3 text-sm">
      {challenge.setBy && (
        <div className="flex flex-col gap-1">
          <FactLabel>Người đặt đề</FactLabel>
          <dd className="font-medium">{challenge.setBy}</dd>
        </div>
      )}
      <div className="flex flex-col gap-1.5">
        <FactLabel>Hạn</FactLabel>
        <dd className="flex flex-col gap-1.5">
          <span className="flex items-baseline justify-between gap-2">
            <span className={deadline.closed ? "text-muted-foreground" : "font-medium"}>{deadline.label}</span>
            {challenge.deadline && (
              <span className="text-xs text-muted-foreground tabular-nums">{formatDate(challenge.deadline)}</span>
            )}
          </span>
          {deadline.progress !== undefined && (
            <Progress value={Math.round(deadline.progress)} aria-label={`Hạn: ${deadline.label}`} />
          )}
        </dd>
      </div>
      {challenge.offered && (
        <div className="flex flex-col gap-1">
          <FactLabel>Được hỗ trợ</FactLabel>
          <dd
            className={
              clampOffered ? "line-clamp-2 text-muted-foreground" : "whitespace-pre-line text-muted-foreground"
            }
          >
            {challenge.offered}
          </dd>
        </div>
      )}
    </dl>
  )
}
