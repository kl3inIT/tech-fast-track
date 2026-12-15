import { useInfiniteQuery, useMutation, useQueryClient } from "@tanstack/react-query"
import { Link } from "@tanstack/react-router"
import { FlagIcon } from "lucide-react"
import { useMemo, useState } from "react"
import { toast } from "sonner"

import { messageOf } from "@/api/client"
import { dismissReports, setCommentHidden, setIdeaHidden, type ReportBody } from "@/api/generated"
import { listReportsInfiniteOptions } from "@/api/generated/@tanstack/react-query.gen"
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from "@/components/ui/alert-dialog"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import { Empty, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/ui/empty"
import { formatDate } from "@/features/challenges/deadline"

import { AdminPageHeader } from "./admin-page"
import { TableSkeleton } from "./ideas-page"

const reasonLabels: Record<ReportBody["reason"], string> = {
  abuse: "Công kích, xúc phạm",
  personal_info: "Lộ thông tin cá nhân",
  spam: "Spam",
  other: "Lý do khác",
}

type Target = { key: string; latest: ReportBody; reports: ReportBody[] }

// "Báo cáo": the open reports, one card per reported idea or comment with every reason given, latest first. The admin
// hides what breaks the rules or dismisses the reports of what does not, each behind shadcn's alert-dialog. The queue
// of cards, each with its decision buttons, is Quackback's moderation queue
// (apps/web/src/routes/admin/feedback.moderation.tsx, approve and reject per item). Pages of 100 load on "Tải thêm",
// as the audit trail's do.
export function AdminReportsPage() {
  const reports = useInfiniteQuery({
    ...listReportsInfiniteOptions({ query: { limit: 100 } }),
    initialPageParam: undefined as unknown as string,
    getNextPageParam: (last) => last.nextCursor || undefined,
  })
  const targets = useMemo(() => {
    const byTarget = new Map<string, Target>()
    for (const r of reports.data?.pages.flatMap((p) => p.items ?? []) ?? []) {
      const key = `${r.targetType}:${r.targetId}`
      const t = byTarget.get(key)
      if (t) t.reports.push(r)
      else byTarget.set(key, { key, latest: r, reports: [r] })
    }
    return [...byTarget.values()]
  }, [reports.data])

  return (
    <div className="flex flex-col gap-4">
      <AdminPageHeader title="Báo cáo" description="Nội dung mọi người báo cáo. Ẩn nếu vi phạm, bỏ qua nếu không." />
      {reports.isPending ? (
        <TableSkeleton />
      ) : targets.length === 0 ? (
        <Empty className="border bg-card">
          <EmptyHeader>
            <EmptyMedia className="[&_svg:not([class*='size-'])]:size-4">
              <FlagIcon />
            </EmptyMedia>
            <EmptyTitle>Không còn báo cáo nào cần xử lý.</EmptyTitle>
          </EmptyHeader>
        </Empty>
      ) : (
        <ul className="flex flex-col gap-3">
          {targets.map((t) => (
            <li key={t.key}>
              <ReportCard target={t} />
            </li>
          ))}
        </ul>
      )}
      {reports.hasNextPage && (
        <Button
          variant="outline"
          className="self-center"
          disabled={reports.isFetching}
          onClick={() => void reports.fetchNextPage({ cancelRefetch: false })}
        >
          Tải thêm
        </Button>
      )}
    </div>
  )
}

function ReportCard({ target }: { target: Target }) {
  const r = target.latest
  const isIdea = r.targetType === "idea"
  const queryClient = useQueryClient()
  const refresh = () =>
    Promise.all(
      ["listReports", "listAdminIdeas", "listIdeas", "getIdea", "listComments"].map((_id) =>
        queryClient.invalidateQueries({ queryKey: [{ _id }] }),
      ),
    )

  const hide = useMutation({
    mutationFn: async () => {
      if (isIdea) await setIdeaHidden({ path: { ideaId: r.targetId }, body: { hidden: true } })
      else await setCommentHidden({ path: { commentId: r.targetId }, body: { hidden: true } })
    },
    onSuccess: () => {
      toast.success(isIdea ? "Đã ẩn ý tưởng" : "Đã ẩn bình luận")
      void refresh()
    },
    onError: (error) => toast.error(messageOf(error)),
  })
  const dismiss = useMutation({
    mutationFn: async () => {
      await dismissReports({ body: { targetType: r.targetType, targetId: r.targetId } })
    },
    onSuccess: () => {
      toast.success("Đã bỏ qua báo cáo")
      void refresh()
    },
    onError: (error) => toast.error(messageOf(error)),
  })

  const reasons = [...new Set(target.reports.map((x) => reasonLabels[x.reason]))]
  const notes = target.reports.map((x) => x.note).filter(Boolean)

  return (
    <Card size="sm">
      <CardContent className="flex flex-col gap-3">
        <div className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
          <Badge variant="outline">{isIdea ? "Ý tưởng" : "Bình luận"}</Badge>
          {r.targetHidden && <Badge variant="destructive">Đã ẩn</Badge>}
          {r.targetGone && <Badge variant="secondary">Đã xoá</Badge>}
          <span className="tabular-nums">{r.targetReports} báo cáo</span>
          <span className="tabular-nums">· {formatDate(r.createdAt)}</span>
        </div>
        <p className="line-clamp-3 text-sm font-medium whitespace-pre-line">
          {r.targetText || "Nội dung không còn nữa."}
        </p>
        <div className="flex flex-wrap gap-1.5">
          {reasons.map((reason) => (
            <Badge key={reason} variant="secondary">
              {reason}
            </Badge>
          ))}
        </div>
        {notes.length > 0 && (
          <ul className="flex flex-col gap-1 text-sm text-muted-foreground">
            {notes.map((note, i) => (
              <li key={i}>“{note}”</li>
            ))}
          </ul>
        )}
        <div className="flex flex-wrap items-center gap-2">
          {r.ideaId && !r.targetGone && (
            <Button
              variant="link"
              size="sm"
              className="px-0"
              render={<Link to="/ideas/$id" params={{ id: r.ideaId }} />}
            >
              {isIdea ? "Mở ý tưởng" : "Mở ý tưởng có bình luận này"}
            </Button>
          )}
          <div className="ms-auto flex gap-2">
            <ConfirmButton
              label="Bỏ qua"
              variant="outline"
              title="Bỏ qua báo cáo này?"
              description={
                r.targetGone
                  ? "Nội dung đã bị xoá. Báo cáo rời khỏi danh sách."
                  : r.targetHidden
                    ? "Nội dung vẫn ẩn như cũ và báo cáo rời khỏi danh sách."
                    : "Nội dung vẫn hiện như cũ và báo cáo rời khỏi danh sách."
              }
              pending={dismiss.isPending}
              onConfirm={() => dismiss.mutateAsync()}
            />
            {!r.targetHidden && !r.targetGone && (
              <ConfirmButton
                label="Ẩn"
                variant="destructive"
                title={isIdea ? "Ẩn ý tưởng này?" : "Ẩn bình luận này?"}
                description={
                  isIdea
                    ? "Mọi người sẽ không thấy ý tưởng này nữa. Bạn có thể hiện lại ở trang Ý tưởng."
                    : "Mọi người sẽ không thấy bình luận này nữa."
                }
                pending={hide.isPending}
                onConfirm={() => hide.mutateAsync()}
              />
            )}
          </div>
        </div>
      </CardContent>
    </Card>
  )
}

export function ConfirmButton({
  label,
  variant,
  title,
  description,
  pending,
  onConfirm,
}: {
  label: string
  variant: "outline" | "destructive" | "default"
  title: string
  description: string
  pending: boolean
  onConfirm: () => Promise<unknown>
}) {
  const [open, setOpen] = useState(false)
  return (
    <AlertDialog open={open} onOpenChange={setOpen}>
      <AlertDialogTrigger render={<Button variant={variant} size="sm" />}>{label}</AlertDialogTrigger>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{title}</AlertDialogTitle>
          <AlertDialogDescription>{description}</AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>Huỷ</AlertDialogCancel>
          <AlertDialogAction
            variant={variant === "destructive" ? "destructive" : "default"}
            disabled={pending}
            onClick={() =>
              void onConfirm().then(
                () => setOpen(false),
                () => undefined,
              )
            }
          >
            {label}
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  )
}
