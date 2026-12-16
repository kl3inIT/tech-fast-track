import { Link } from "@tanstack/react-router"

import type { PerkRequestBody } from "@/api/generated"
import { Badge } from "@/components/ui/badge"
import { Card, CardContent } from "@/components/ui/card"
import { formatDate } from "@/features/challenges/deadline"
import { cn } from "@/lib/utils"

import { requestStatusLabel } from "./meta"
import { statusText } from "./perk-card"
import { PerkLogo } from "./perk-logo"

// "Yêu cầu của tôi": one card per request, the latest first, with its state and the admin's note; the cards are the
// admin report queue's (features/admin/reports-page.tsx, Quackback's moderation queue).
export function MyRequests({ requests }: { requests: PerkRequestBody[] }) {
  return (
    <ul className="flex flex-col gap-3" data-testid="my-perk-requests">
      {requests.map((r) => (
        <li key={r.id}>
          <Card size="sm">
            <CardContent className="flex items-start gap-3">
              <PerkLogo perk={r.perk} />
              <div className="flex min-w-0 flex-1 flex-col gap-1">
                <div className="flex flex-wrap items-baseline justify-between gap-x-3 gap-y-1">
                  <div className="flex flex-wrap items-center gap-2">
                    <span className="font-medium">{r.perk.name}</span>
                    {r.kind === "preregister" && <Badge variant="outline">Đăng ký trước</Badge>}
                  </div>
                  <span className={cn("text-sm font-medium", statusText[r.status])}>{requestStatusLabel(r)}</span>
                </div>
                {r.perk.offer && <span className="text-muted-foreground">{r.perk.offer}</span>}
                {r.idea && (
                  <span className="text-muted-foreground">
                    Cho ý tưởng:{" "}
                    <Link
                      to="/ideas/$id"
                      params={{ id: r.idea.id }}
                      className="text-foreground underline-offset-4 hover:underline"
                    >
                      {r.idea.title}
                    </Link>
                  </span>
                )}
                <p className="line-clamp-3 whitespace-pre-line">{r.purpose}</p>
                {r.adminNote && <p className="rounded-md bg-muted/60 px-2.5 py-1.5">Ghi chú: {r.adminNote}</p>}
                <span className="text-xs text-muted-foreground tabular-nums">
                  Gửi {formatDate(r.createdAt)}
                  {r.decidedAt && ` · Xử lý ${formatDate(r.decidedAt)}`}
                </span>
              </div>
            </CardContent>
          </Card>
        </li>
      ))}
    </ul>
  )
}
