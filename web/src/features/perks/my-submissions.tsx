import { Link } from "@tanstack/react-router"

import type { PerkSubmissionBody } from "@/api/generated"
import { Card, CardContent } from "@/components/ui/card"
import { formatDate } from "@/features/challenges/deadline"
import { cn } from "@/lib/utils"

import { submissionStatusLabels } from "./meta"
import { statusText } from "./perk-card"
import { PerkLogo } from "./perk-logo"

// "Đề xuất của tôi": one card per submission, the latest first, with its state, the reason of a decline and, once
// approved, a link to the perk; as ever-works lists a client's submissions with the rejection reason
// (apps/web/components/submissions/submission-item.tsx:380-395 @cbc4a4a) and OpenAlternative a user's tools by status
// (apps/web/app/(web)/dashboard/listing.tsx:12-25 @3a9906b). The cards are "Yêu cầu của tôi"'s (my-requests.tsx).
export function MySubmissions({ submissions }: { submissions: PerkSubmissionBody[] }) {
  return (
    <ul className="flex flex-col gap-3" data-testid="my-perk-submissions">
      {submissions.map((s) => (
        <li key={s.id}>
          <Card size="sm">
            <CardContent className="flex items-start gap-3">
              <PerkLogo perk={{ name: s.name, category: s.category }} />
              <div className="flex min-w-0 flex-1 flex-col gap-1 wrap-anywhere">
                <div className="flex flex-wrap items-baseline justify-between gap-x-3 gap-y-1">
                  {s.status === "approved" && s.perkId ? (
                    <Link
                      to="/perks/$perkId"
                      params={{ perkId: s.perkId }}
                      className="font-medium underline-offset-4 hover:underline"
                    >
                      {s.name}
                    </Link>
                  ) : (
                    <span className="font-medium">{s.name}</span>
                  )}
                  <span className={cn("text-sm font-medium", statusText[s.status])}>
                    {submissionStatusLabels[s.status]}
                  </span>
                </div>
                <span className="text-muted-foreground">{s.offer}</span>
                {s.adminNote && (
                  <p className="rounded-md bg-muted/60 px-2.5 py-1.5">
                    {s.status === "declined" ? "Lý do" : "Ghi chú"}: {s.adminNote}
                  </p>
                )}
                <span className="text-xs text-muted-foreground tabular-nums">
                  Gửi {formatDate(s.createdAt)}
                  {s.decidedAt && ` · Xử lý ${formatDate(s.decidedAt)}`}
                </span>
              </div>
            </CardContent>
          </Card>
        </li>
      ))}
    </ul>
  )
}
