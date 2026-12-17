import { useInfiniteQuery, useMutation, useQueryClient } from "@tanstack/react-query"
import { Link } from "@tanstack/react-router"
import { createColumnHelper } from "@tanstack/react-table"
import { DownloadIcon } from "lucide-react"
import { useDeferredValue, useMemo, useState } from "react"
import { toast } from "sonner"

import { messageOf } from "@/api/client"
import { setIdeaHidden, setIdeaStatus, type IdeaBody } from "@/api/generated"
import { listAdminIdeasInfiniteOptions } from "@/api/generated/@tanstack/react-query.gen"
import { DataTable } from "@/components/data-table/data-table"
import type { DataTableFeatures } from "@/components/data-table/data-table-features"
import { StatusBadge } from "@/features/ideas/status-badge"
import { Badge } from "@/components/ui/badge"
import { Button, buttonVariants } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Skeleton } from "@/components/ui/skeleton"
import { formatDate } from "@/features/challenges/deadline"
import { statuses, statusOf, type IdeaStatus } from "@/features/ideas/meta"

import { AdminPageHeader } from "./admin-page"
import { RevealAuthorDialog } from "./reveal-author-dialog"

const allStatuses = "all"
const statusFilterItems = [{ value: allStatuses, label: "Mọi trạng thái" }, ...statuses]
const visibilityItems = [
  { value: "all", label: "Cả ý tưởng đang ẩn" },
  { value: "hidden", label: "Chỉ ý tưởng đang ẩn" },
]

// "Ý tưởng" in admin: every idea, hidden ones included, in shadcn's data table (the tasks example) with the search and
// filters the feed has, a status select on each row, hiding, and "Xem người đăng" on an anonymous idea. "Xuất Excel"
// downloads every visible idea, with CSV beside it, as the perk requests download (perk-requests-page.tsx).
export function AdminIdeasPage() {
  const [search, setSearch] = useState("")
  const q = useDeferredValue(search.trim())
  const [status, setStatus] = useState<string>(allStatuses)
  const [visibility, setVisibility] = useState("all")

  const query = {
    sort: "new" as const,
    limit: 50,
    ...(q && { q }),
    ...(status !== allStatuses && { status: status as IdeaStatus }),
    ...(visibility === "hidden" && { hidden: true }),
  }
  const ideas = useInfiniteQuery({
    ...listAdminIdeasInfiniteOptions({ query }),
    initialPageParam: undefined as unknown as string,
    getNextPageParam: (last) => last.nextCursor || undefined,
  })
  const rows = useMemo(() => ideas.data?.pages.flatMap((p) => p.items ?? []) ?? [], [ideas.data])
  const columns = useIdeaColumns()

  return (
    <div className="flex flex-col gap-4">
      <AdminPageHeader
        title="Ý tưởng"
        description="Đổi trạng thái, ẩn ý tưởng vi phạm, xem người đăng khi cần."
        action={
          <div className="flex w-full gap-2 sm:w-auto">
            <a
              href="/api/admin/ideas/export?format=xlsx"
              download
              className={buttonVariants({ className: "h-10 flex-1 sm:h-8 sm:flex-none" })}
            >
              <DownloadIcon data-icon="inline-start" />
              Xuất Excel
            </a>
            <a
              href="/api/admin/ideas/export?format=csv"
              download
              className={buttonVariants({ variant: "outline", className: "h-10 flex-1 sm:h-8 sm:flex-none" })}
            >
              Tải CSV
            </a>
          </div>
        }
      />
      <div className="flex flex-wrap items-center gap-2">
        <Input
          type="search"
          placeholder="Tìm ý tưởng"
          aria-label="Tìm ý tưởng"
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          className="h-10 w-full sm:h-8 sm:w-64"
        />
        <Select items={statusFilterItems} value={status} onValueChange={(v) => setStatus(v ?? allStatuses)}>
          <SelectTrigger className="h-10 w-full sm:h-8 sm:w-44" aria-label="Lọc theo trạng thái">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {statusFilterItems.map((s) => (
              <SelectItem key={s.value} value={s.value}>
                {s.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <Select items={visibilityItems} value={visibility} onValueChange={(v) => setVisibility(v ?? "all")}>
          <SelectTrigger className="h-10 w-full sm:h-8 sm:w-48" aria-label="Lọc theo hiển thị">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {visibilityItems.map((s) => (
              <SelectItem key={s.value} value={s.value}>
                {s.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>
      {ideas.isPending ? (
        <TableSkeleton />
      ) : (
        <DataTable
          key={`${q}\0${status}\0${visibility}`}
          columns={columns}
          data={rows}
          getRowId={(i) => i.id}
          emptyText={
            q || status !== allStatuses || visibility !== "all"
              ? "Không tìm thấy ý tưởng nào khớp."
              : "Chưa có ý tưởng nào."
          }
        />
      )}
      {ideas.hasNextPage && (
        <Button
          variant="outline"
          className="self-center"
          disabled={ideas.isFetching}
          onClick={() => void ideas.fetchNextPage({ cancelRefetch: false })}
        >
          Tải thêm
        </Button>
      )}
    </div>
  )
}

export function TableSkeleton() {
  return (
    <div className="flex flex-col gap-2 rounded-md border bg-card p-3">
      {[0, 1, 2, 3, 4].map((i) => (
        <Skeleton key={i} className="h-10 w-full" />
      ))}
    </div>
  )
}

const column = createColumnHelper<DataTableFeatures, IdeaBody>()

function useIdeaColumns() {
  const queryClient = useQueryClient()
  const refresh = () =>
    Promise.all(
      ["listAdminIdeas", "listIdeas", "getIdea", "listReports"].map((_id) =>
        queryClient.invalidateQueries({ queryKey: [{ _id }] }),
      ),
    )

  const changeStatus = useMutation({
    mutationFn: async ({ id, status }: { id: string; status: IdeaStatus }) =>
      (await setIdeaStatus({ path: { ideaId: id }, body: { status } })).data,
    onSuccess: (idea) => {
      toast.success(`Đã chuyển sang "${statusOf(idea.status).label}"`)
      void refresh()
    },
    onError: (error) => toast.error(messageOf(error)),
  })
  const hide = useMutation({
    mutationFn: async ({ id, hidden }: { id: string; hidden: boolean }) => {
      await setIdeaHidden({ path: { ideaId: id }, body: { hidden } })
      return hidden
    },
    onSuccess: (hidden) => {
      toast.success(hidden ? "Đã ẩn ý tưởng" : "Đã hiện lại ý tưởng")
      void refresh()
    },
    onError: (error) => toast.error(messageOf(error)),
  })

  return column.columns([
    column.accessor("title", {
      header: "Ý tưởng",
      cell: ({ row }) => {
        const idea = row.original
        return (
          <div className="flex max-w-[28rem] min-w-48 flex-col gap-1 whitespace-normal">
            <Link
              to="/ideas/$id"
              params={{ id: idea.id }}
              className="line-clamp-2 font-medium hover:text-brand-ink hover:underline"
            >
              {idea.title}
            </Link>
            <span className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted-foreground">
              <span>{idea.author.name}</span>
              {idea.anonymous && <Badge variant="outline">Ẩn danh</Badge>}
              {idea.hidden && <Badge variant="destructive">Đang ẩn</Badge>}
              <span>{idea.challenge ? idea.challenge.title : "Đề tự do"}</span>
            </span>
          </div>
        )
      },
    }),
    column.accessor("status", {
      header: "Trạng thái",
      cell: ({ row }) => {
        const idea = row.original
        return (
          <Select
            items={statuses}
            value={idea.status}
            onValueChange={(v) =>
              v && v !== idea.status && changeStatus.mutate({ id: idea.id, status: v as IdeaStatus })
            }
          >
            <SelectTrigger className="h-10 w-44 sm:h-8" aria-label={`Trạng thái của "${idea.title}"`}>
              <SelectValue>{(value: IdeaStatus) => <StatusBadge status={value} />}</SelectValue>
            </SelectTrigger>
            <SelectContent>
              {statuses.map((s) => (
                <SelectItem key={s.value} value={s.value}>
                  <StatusBadge status={s.value} />
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        )
      },
    }),
    column.accessor("voteCount", {
      header: "Upvote",
      cell: ({ getValue }) => <span className="tabular-nums">{getValue()}</span>,
    }),
    column.accessor("createdAt", {
      header: "Ngày đăng",
      cell: ({ getValue }) => <span className="text-muted-foreground tabular-nums">{formatDate(getValue())}</span>,
    }),
    column.display({
      id: "actions",
      header: () => <span className="sr-only">Thao tác</span>,
      cell: ({ row }) => {
        const idea = row.original
        return (
          <div className="flex justify-end gap-2">
            {idea.anonymous && <RevealAuthorDialog kind="idea" postId={idea.id} />}
            <Button
              variant={idea.hidden ? "outline" : "ghost"}
              size="sm"
              disabled={hide.isPending}
              onClick={() => hide.mutate({ id: idea.id, hidden: !idea.hidden })}
            >
              {idea.hidden ? "Hiện lại" : "Ẩn"}
            </Button>
          </div>
        )
      },
    }),
  ])
}
