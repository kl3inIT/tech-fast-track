import { useQuery } from "@tanstack/react-query"
import { createFileRoute, Link } from "@tanstack/react-router"
import { ArrowLeftIcon, CalendarIcon, ChevronUpIcon, FlagIcon, LightbulbIcon, TargetIcon } from "lucide-react"
import { useState } from "react"

import { problemOf } from "@/api/client"
import { Button } from "@/components/ui/button"
import { Skeleton } from "@/components/ui/skeleton"
import { Placeholder } from "@/features/shell/placeholder"
import { AuthorAvatar, AuthorName } from "@/features/ideas/author-avatar"
import { CommentThread } from "@/features/ideas/comment-thread"
import { JoinPanel } from "@/features/ideas/join-panel"
import { NeedChip } from "@/features/ideas/needs-chips"
import { commentsQuery, ideaQuery } from "@/features/ideas/queries"
import { ReportDialog } from "@/features/ideas/report-dialog"
import { StatusBadge } from "@/features/ideas/status-badge"
import { TimeAgo } from "@/features/ideas/time-ago"
import { VoteButton } from "@/features/ideas/vote-button"

export const Route = createFileRoute("/_portal/ideas/$id")({
  component: IdeaPage,
})

function BackLink() {
  return (
    <Link to="/" className="inline-flex w-fit items-center gap-1 text-sm text-muted-foreground hover:text-foreground">
      <ArrowLeftIcon className="size-4" />
      Tất cả ý tưởng
    </Link>
  )
}

// The idea page, learned from Quackback apps/web/src/routes/_portal.b.$slug.posts.$postId.tsx:311-428 @6ca7a1f
// (AGPL-3.0): the back link, one card with the vote column (post-detail/vote-sidebar.tsx:7-8), the content
// (post-detail/post-content-section.tsx:300-330) and from lg the metadata column (post-detail/metadata-sidebar.tsx:
// 474-600), then a second card for the comments (post-detail/comments-section.tsx:162-175).
function IdeaPage() {
  const { id } = Route.useParams()
  const idea = useQuery(ideaQuery(id))
  const comments = useQuery(commentsQuery(id))
  const [reportOpen, setReportOpen] = useState(false)

  if (idea.isError) {
    const missing = problemOf(idea.error).status === 404 || problemOf(idea.error).status === 400
    return (
      <div className="flex flex-col gap-4">
        <BackLink />
        <Placeholder
          icon={<LightbulbIcon />}
          title={missing ? "Không tìm thấy ý tưởng này" : "Chưa tải được ý tưởng này. Bạn thử tải lại trang."}
        />
      </div>
    )
  }

  if (idea.isPending) {
    return (
      <div className="flex flex-col gap-6" aria-busy="true">
        <BackLink />
        <div className="flex overflow-hidden rounded-lg border border-border/40 bg-card">
          <div className="border-e bg-muted/10 px-2 py-3 sm:px-4 sm:py-6">
            <Skeleton className="h-16 w-12 rounded-xl" />
          </div>
          <div className="flex-1 space-y-3 p-6">
            <Skeleton className="h-3 w-24" />
            <Skeleton className="h-7 w-3/4" />
            <Skeleton className="h-4 w-full" />
            <Skeleton className="h-4 w-2/3" />
          </div>
        </div>
      </div>
    )
  }

  const data = idea.data
  const needs = data.needs ?? []
  const createdAt = new Date(data.createdAt)

  return (
    <div className="flex flex-col gap-6 pb-12" data-testid="idea-detail">
      <BackLink />

      <div className="overflow-hidden rounded-lg border border-border/40 bg-card shadow-raise">
        <div className="flex">
          <div className="flex flex-col items-center justify-start border-e border-e-black/5 bg-muted/10 px-2 py-3 sm:px-4 sm:py-6 dark:border-e-white/6">
            <VoteButton idea={data} />
          </div>

          <div className="min-w-0 flex-1 p-4 sm:p-6">
            <div className="mb-3 flex items-start justify-between gap-2">
              <StatusBadge status={data.status} />
              <Button
                variant="ghost"
                size="sm"
                className="-me-2 -mt-1 h-7 px-2 text-xs text-muted-foreground hover:text-foreground"
                onClick={() => setReportOpen(true)}
              >
                <FlagIcon className="size-3" />
                Báo cáo
              </Button>
              <ReportDialog target={{ type: "idea", id: data.id }} open={reportOpen} onOpenChange={setReportOpen} />
            </div>

            <h1 className="mb-3 text-xl font-semibold text-foreground sm:text-2xl">{data.title}</h1>

            <div className="mb-5 flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
              <AuthorAvatar author={data.author} size="sm" />
              <AuthorName author={data.author} className="text-sm font-medium text-foreground" />
              <span>·</span>
              <TimeAgo date={data.createdAt} />
              {data.challenge && (
                <>
                  <span>·</span>
                  <Link
                    to="/challenges/$id"
                    params={{ id: data.challenge.slug }}
                    className="underline-offset-2 hover:text-foreground hover:underline"
                  >
                    {data.challenge.title}
                  </Link>
                </>
              )}
            </div>

            {data.description && (
              <p className="text-sm leading-relaxed break-words whitespace-pre-line text-foreground sm:text-[15px]">
                {data.description}
              </p>
            )}

            {needs.length > 0 && (
              <section aria-labelledby="needs-heading" className="mt-6">
                <h2
                  id="needs-heading"
                  className="mb-2 text-xs font-semibold tracking-wider text-muted-foreground uppercase"
                >
                  Cần gì để làm
                </h2>
                <ul className="flex flex-wrap gap-1.5">
                  {needs.map((need, i) => (
                    <li key={i}>
                      <NeedChip need={need} className="px-2 py-1 text-xs" />
                    </li>
                  ))}
                </ul>
              </section>
            )}

            <div className="mt-6 border-t border-border/50 pt-5">
              <JoinPanel idea={data} />
            </div>
          </div>

          <aside className="hidden w-72 shrink-0 border-s border-border/30 bg-muted/5 lg:block">
            <div className="space-y-5 p-4">
              <MetaRow icon={<ChevronUpIcon className="size-4" />} label="Upvote">
                <VoteButton idea={data} compact />
              </MetaRow>
              <MetaRow label="Trạng thái">
                <StatusBadge status={data.status} />
              </MetaRow>
              <MetaRow icon={<TargetIcon className="size-4" />} label="Đề bài">
                {data.challenge ? (
                  <Link
                    to="/challenges/$id"
                    params={{ id: data.challenge.slug }}
                    className="truncate text-end text-sm font-medium text-foreground hover:underline"
                  >
                    {data.challenge.title}
                  </Link>
                ) : (
                  <span className="text-sm font-medium text-foreground">Đề tự do</span>
                )}
              </MetaRow>
              <MetaRow icon={<CalendarIcon className="size-4" />} label="Ngày đăng">
                <span className="text-sm font-medium text-foreground">{createdAt.toLocaleDateString("vi-VN")}</span>
              </MetaRow>
            </div>
          </aside>
        </div>
      </div>

      <div className="overflow-hidden rounded-lg border border-border/40 bg-card shadow-raise">
        <div className="animate-in fill-mode-backwards p-4 duration-200 fade-in sm:p-6">
          <h2 className="mb-4 text-xs font-semibold tracking-wider text-muted-foreground uppercase">
            Bình luận{data.commentCount > 0 && <span className="tabular-nums"> · {data.commentCount}</span>}
          </h2>
          {comments.isPending ? (
            <div className="space-y-4">
              {[0, 1].map((i) => (
                <div key={i} className="flex gap-3">
                  <Skeleton className="size-8 shrink-0 rounded-full" />
                  <div className="flex-1 space-y-2">
                    <Skeleton className="h-4 w-24" />
                    <Skeleton className="h-4 w-full" />
                  </div>
                </div>
              ))}
            </div>
          ) : (
            <CommentThread ideaId={data.id} comments={comments.data ?? []} />
          )}
        </div>
      </div>
    </div>
  )
}

function MetaRow({ icon, label, children }: { icon?: React.ReactNode; label: string; children: React.ReactNode }) {
  return (
    <div className="flex items-center justify-between gap-3">
      <div className="flex shrink-0 items-center gap-2 text-sm text-muted-foreground">
        {icon}
        <span>{label}</span>
      </div>
      <div className="flex min-w-0 justify-end">{children}</div>
    </div>
  )
}
