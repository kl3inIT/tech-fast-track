import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { Link } from "@tanstack/react-router"
import { createColumnHelper } from "@tanstack/react-table"
import { PlusIcon } from "lucide-react"
import { useState } from "react"
import { toast } from "sonner"

import { messageOf } from "@/api/client"
import { updateChallenge, type ChallengeBody } from "@/api/generated"
import { listChallengesOptions } from "@/api/generated/@tanstack/react-query.gen"
import { DataTable } from "@/components/data-table/data-table"
import type { DataTableFeatures } from "@/components/data-table/data-table-features"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyTitle } from "@/components/ui/empty"
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from "@/components/ui/sheet"
import { deadlineOf } from "@/features/challenges/deadline"

import { AdminPageHeader } from "./admin-page"
import { ChallengeForm } from "./challenge-form"
import { TableSkeleton } from "./ideas-page"
import { ConfirmButton } from "./reports-page"

const column = createColumnHelper<DataTableFeatures, ChallengeBody>()

// "Đề bài" in admin: every challenge in the data table, a sheet with the form to add or change one, and closing or
// reopening it behind an alert-dialog. A failed load is the feed's error state (features/ideas/feed.tsx).
export function AdminChallengesPage() {
  const challenges = useQuery(listChallengesOptions())
  const [editing, setEditing] = useState<ChallengeBody | "new" | null>(null)
  const queryClient = useQueryClient()

  const setStatus = useMutation({
    mutationFn: async ({ c, status }: { c: ChallengeBody; status: ChallengeBody["status"] }) =>
      (
        await updateChallenge({
          path: { challengeId: c.id },
          body: {
            title: c.title,
            slug: c.slug,
            description: c.description,
            setBy: c.setBy,
            offered: c.offered,
            status,
            ...(c.deadline && { deadline: c.deadline }),
          },
        })
      ).data,
    onSuccess: (c) => {
      toast.success(c.status === "closed" ? "Đã đóng đề bài" : "Đã mở lại đề bài")
      void queryClient.invalidateQueries({ queryKey: [{ _id: "listChallenges" }] })
      void queryClient.invalidateQueries({ queryKey: [{ _id: "getChallenge" }] })
    },
    onError: (error) => toast.error(messageOf(error)),
  })

  const columns = column.columns([
    column.accessor("title", {
      header: "Đề bài",
      cell: ({ row }) => {
        const c = row.original
        return (
          <div className="flex min-w-56 items-center gap-3 whitespace-normal">
            <div className="aspect-video w-20 shrink-0 overflow-hidden rounded-md bg-muted ring-1 ring-foreground/10">
              {c.coverUrl && <img src={c.coverUrl} alt="" className="size-full object-cover" />}
            </div>
            <div className="flex min-w-0 flex-col gap-0.5">
              <Link
                to="/challenges/$id"
                params={{ id: c.slug }}
                className="line-clamp-2 font-medium hover:text-brand-ink hover:underline"
              >
                {c.title}
              </Link>
              {c.setBy && <span className="text-xs text-muted-foreground">{c.setBy}</span>}
            </div>
          </div>
        )
      },
    }),
    column.display({
      id: "deadline",
      header: "Hạn",
      cell: ({ row }) => {
        const d = deadlineOf(row.original)
        return (
          <div className="flex flex-col items-start gap-1">
            <Badge variant={d.closed ? "secondary" : "outline"}>{d.closed ? "Đã đóng" : "Đang nhận ý tưởng"}</Badge>
            <span className="text-xs text-muted-foreground">{d.label}</span>
          </div>
        )
      },
    }),
    column.accessor("ideaCount", {
      header: "Ý tưởng",
      cell: ({ getValue }) => <span className="tabular-nums">{getValue()}</span>,
    }),
    column.display({
      id: "actions",
      header: () => <span className="sr-only">Thao tác</span>,
      cell: ({ row }) => {
        const c = row.original
        return (
          <div className="flex justify-end gap-2">
            <Button variant="outline" size="sm" onClick={() => setEditing(c)}>
              Sửa
            </Button>
            {c.status === "open" ? (
              <ConfirmButton
                label="Đóng"
                variant="destructive"
                title="Đóng đề bài này?"
                description="Đề bài thôi nhận ý tưởng mới. Ý tưởng đã gửi vẫn giữ nguyên."
                pending={setStatus.isPending}
                onConfirm={() => setStatus.mutateAsync({ c, status: "closed" })}
              />
            ) : (
              <ConfirmButton
                label="Mở lại"
                variant="outline"
                title="Mở lại đề bài này?"
                description="Đề bài nhận ý tưởng trở lại đến hạn của nó."
                pending={setStatus.isPending}
                onConfirm={() => setStatus.mutateAsync({ c, status: "open" })}
              />
            )}
          </div>
        )
      },
    }),
  ])

  const current = editing === "new" ? undefined : (editing ?? undefined)
  return (
    <div className="flex flex-col gap-4">
      <AdminPageHeader
        title="Đề bài"
        description="Đề bài hiện ở trang Đề bài và trong ô chọn đề khi đăng ý tưởng."
        action={
          <Button onClick={() => setEditing("new")}>
            <PlusIcon data-icon="inline-start" />
            Thêm đề bài
          </Button>
        }
      />
      {challenges.isPending ? (
        <TableSkeleton />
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
      ) : (
        <DataTable
          columns={columns}
          data={challenges.data?.items ?? []}
          getRowId={(c) => c.id}
          emptyText="Chưa có đề bài nào. Bạn thêm đề bài đầu tiên nhé."
        />
      )}
      <Sheet open={editing !== null} onOpenChange={(open) => !open && setEditing(null)}>
        <SheetContent className="overflow-y-auto data-[side=right]:w-full data-[side=right]:sm:max-w-lg">
          <SheetHeader>
            <SheetTitle>{current ? "Sửa đề bài" : "Thêm đề bài"}</SheetTitle>
            <SheetDescription>Mọi người thấy đề bài ngay khi bạn lưu.</SheetDescription>
          </SheetHeader>
          <div className="px-4 pb-6">
            {editing !== null && (
              <ChallengeForm challenge={current} onSaved={() => setEditing(null)} onCreated={setEditing} />
            )}
          </div>
        </SheetContent>
      </Sheet>
    </div>
  )
}
