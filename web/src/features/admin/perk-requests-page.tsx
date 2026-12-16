import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { Link } from "@tanstack/react-router"
import { createColumnHelper } from "@tanstack/react-table"
import { useId, useState } from "react"
import { toast } from "sonner"

import { messageOf } from "@/api/client"
import { decidePerkRequest, type PerkRequestBody } from "@/api/generated"
import { listPerkRequestsOptions } from "@/api/generated/@tanstack/react-query.gen"
import { DataTable } from "@/components/data-table/data-table"
import type { DataTableFeatures } from "@/components/data-table/data-table-features"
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
import { Field, FieldDescription, FieldLabel } from "@/components/ui/field"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Textarea } from "@/components/ui/textarea"
import { formatDate } from "@/features/challenges/deadline"
import { requestKindLabels, requestStatusLabels, type RequestKind, type RequestStatus } from "@/features/perks/meta"
import { statusText } from "@/features/perks/perk-card"
import { PerkLogo } from "@/features/perks/perk-logo"
import { cn } from "@/lib/utils"

import { AdminPageHeader } from "./admin-page"
import { TableSkeleton } from "./ideas-page"

export type StatusFilter = RequestStatus | "all"
export type KindFilter = RequestKind | "all"

const statusItems: { value: StatusFilter; label: string }[] = [
  { value: "all", label: "Mọi trạng thái" },
  { value: "pending", label: requestStatusLabels.pending },
  { value: "approved", label: requestStatusLabels.approved },
  { value: "declined", label: requestStatusLabels.declined },
]

const kindItems: { value: KindFilter; label: string }[] = [
  { value: "all", label: "Mọi loại" },
  { value: "request", label: requestKindLabels.request },
  { value: "preregister", label: requestKindLabels.preregister },
]

const column = createColumnHelper<DataTableFeatures, PerkRequestBody>()

// "Yêu cầu perk": every request in the shared data table, the pending first, with a status filter; approving or
// declining asks in shadcn's alert-dialog for an optional note to the requester (issue #1 "Admin" row). The table is
// keyed by the filter so a new filter starts on its first page, as the ideas table is since PR #9.
export function AdminPerkRequestsPage({
  status,
  kind,
  onStatusChange,
  onKindChange,
}: {
  status: StatusFilter
  kind: KindFilter
  onStatusChange: (status: StatusFilter) => void
  onKindChange: (kind: KindFilter) => void
}) {
  const requests = useQuery(
    listPerkRequestsOptions({
      query: {
        ...(status !== "all" && { status }),
        ...(kind !== "all" && { kind }),
      },
    }),
  )
  const queryClient = useQueryClient()

  const decide = useMutation({
    mutationFn: async (v: { id: string; status: "approved" | "declined"; note: string }) =>
      (await decidePerkRequest({ path: { requestId: v.id }, body: { status: v.status, note: v.note.trim() } })).data,
    onSuccess: (r) => {
      toast.success(r.status === "approved" ? "Đã duyệt yêu cầu" : "Đã từ chối yêu cầu")
      for (const _id of ["listPerkRequests", "listAdminPerks"])
        void queryClient.invalidateQueries({ queryKey: [{ _id }] })
    },
    onError: (error) => toast.error(messageOf(error)),
  })

  const columns = column.columns([
    column.display({
      id: "perk",
      header: "Perk",
      cell: ({ row }) => {
        const r = row.original
        return (
          <div className="flex min-w-44 items-center gap-3 whitespace-normal">
            <PerkLogo perk={r.perk} />
            <span className="line-clamp-2 font-medium">{r.perk.name}</span>
          </div>
        )
      },
    }),
    column.display({
      id: "requester",
      header: "Người xin",
      cell: ({ row }) => {
        const who = row.original.requester
        return (
          <div className="flex min-w-40 flex-col gap-0.5 whitespace-normal">
            <span className="font-medium">{who?.name || who?.email}</span>
            {who?.name && <span className="text-xs text-muted-foreground">{who.email}</span>}
            {who?.team && <span className="text-xs text-muted-foreground">{who.team}</span>}
          </div>
        )
      },
    }),
    column.accessor("purpose", {
      header: "Dùng để làm gì",
      cell: ({ row }) => {
        const r = row.original
        return (
          <div className="flex max-w-[24rem] min-w-48 flex-col gap-1 whitespace-normal">
            <span className="line-clamp-3">{r.purpose}</span>
            {r.idea && (
              <Link
                to="/ideas/$id"
                params={{ id: r.idea.id }}
                className="line-clamp-1 text-xs text-muted-foreground underline-offset-4 hover:underline"
              >
                Ý tưởng: {r.idea.title}
              </Link>
            )}
          </div>
        )
      },
    }),
    column.accessor("status", {
      header: "Trạng thái",
      cell: ({ row }) => {
        const r = row.original
        return (
          <div className="flex max-w-56 flex-col gap-1 whitespace-normal">
            <div className="flex flex-wrap items-center gap-1.5">
              <span className={cn("font-medium", statusText[r.status])}>{requestStatusLabels[r.status]}</span>
              {r.kind === "preregister" && <Badge variant="outline">Đăng ký trước</Badge>}
            </div>
            {r.adminNote && <span className="line-clamp-2 text-xs text-muted-foreground">{r.adminNote}</span>}
          </div>
        )
      },
    }),
    column.accessor("createdAt", {
      header: "Ngày gửi",
      cell: ({ getValue }) => <span className="text-muted-foreground tabular-nums">{formatDate(getValue())}</span>,
    }),
    column.display({
      id: "actions",
      header: () => <span className="sr-only">Thao tác</span>,
      cell: ({ row }) => {
        const r = row.original
        if (r.status !== "pending") return null
        return (
          <div className="flex justify-end gap-2">
            <DecideButton
              request={r}
              decision="approved"
              pending={decide.isPending}
              onConfirm={(note) => decide.mutateAsync({ id: r.id, status: "approved", note })}
            />
            <DecideButton
              request={r}
              decision="declined"
              pending={decide.isPending}
              onConfirm={(note) => decide.mutateAsync({ id: r.id, status: "declined", note })}
            />
          </div>
        )
      },
    }),
  ])

  return (
    <div className="flex flex-col gap-4">
      <AdminPageHeader
        title="Yêu cầu perk"
        description="Duyệt hoặc từ chối, kèm ghi chú nếu cần. Người xin nhận email kết quả."
      />
      <div className="flex flex-wrap gap-2">
        <Select items={statusItems} value={status} onValueChange={(v) => onStatusChange((v as StatusFilter) ?? "all")}>
          <SelectTrigger className="h-10 w-full sm:h-8 sm:w-44" aria-label="Lọc theo trạng thái">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {statusItems.map((s) => (
              <SelectItem key={s.value} value={s.value}>
                {s.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <Select items={kindItems} value={kind} onValueChange={(v) => onKindChange((v as KindFilter) ?? "all")}>
          <SelectTrigger className="h-10 w-full sm:h-8 sm:w-44" aria-label="Lọc theo loại">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {kindItems.map((k) => (
              <SelectItem key={k.value} value={k.value}>
                {k.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>
      {requests.isPending ? (
        <TableSkeleton />
      ) : (
        <DataTable
          key={`${status}:${kind}`}
          columns={columns}
          data={requests.data?.items ?? []}
          getRowId={(r) => r.id}
          emptyText={
            status === "all" && kind === "all" ? "Chưa có yêu cầu perk nào." : "Không có yêu cầu nào khớp bộ lọc."
          }
        />
      )}
    </div>
  )
}

function DecideButton({
  request,
  decision,
  pending,
  onConfirm,
}: {
  request: PerkRequestBody
  decision: "approved" | "declined"
  pending: boolean
  onConfirm: (note: string) => Promise<unknown>
}) {
  const [open, setOpen] = useState(false)
  const [note, setNote] = useState("")
  const noteId = useId()
  const approve = decision === "approved"
  const who = request.requester?.name || request.requester?.email || "người xin"
  return (
    <AlertDialog open={open} onOpenChange={setOpen}>
      <AlertDialogTrigger render={<Button variant={approve ? "default" : "outline"} size="sm" />}>
        {approve ? "Duyệt" : "Từ chối"}
      </AlertDialogTrigger>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{approve ? "Duyệt yêu cầu này?" : "Từ chối yêu cầu này?"}</AlertDialogTitle>
          <AlertDialogDescription>
            {request.perk.name} cho {who}. Người xin nhận email kèm ghi chú của bạn.
          </AlertDialogDescription>
        </AlertDialogHeader>
        <Field>
          <FieldLabel htmlFor={noteId}>Ghi chú</FieldLabel>
          <Textarea
            id={noteId}
            rows={3}
            maxLength={500}
            placeholder={approve ? "Ví dụ: mã sẽ gửi trong tuần này" : "Ví dụ: đợt này đã hết suất"}
            value={note}
            onChange={(e) => setNote(e.target.value)}
          />
          <FieldDescription>Không bắt buộc.</FieldDescription>
        </Field>
        <AlertDialogFooter>
          <AlertDialogCancel>Huỷ</AlertDialogCancel>
          <AlertDialogAction
            variant={approve ? "default" : "destructive"}
            disabled={pending}
            onClick={() =>
              void onConfirm(note).then(
                () => setOpen(false),
                () => undefined,
              )
            }
          >
            {approve ? "Duyệt" : "Từ chối"}
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  )
}
