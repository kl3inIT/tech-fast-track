import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { Link } from "@tanstack/react-router"
import { createColumnHelper } from "@tanstack/react-table"
import { DownloadIcon } from "lucide-react"
import { useId, useState } from "react"
import { toast } from "sonner"

import { messageOf } from "@/api/client"
import { decidePerkRequest, type PerkRequestBody } from "@/api/generated"
import { listAdminPerksOptions, listPerkRequestsOptions } from "@/api/generated/@tanstack/react-query.gen"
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
import { Button, buttonVariants } from "@/components/ui/button"
import { Field, FieldDescription, FieldLabel } from "@/components/ui/field"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from "@/components/ui/sheet"
import { Textarea } from "@/components/ui/textarea"
import { formatDate } from "@/features/challenges/deadline"
import { requestKindLabels, requestStatusLabels, type RequestKind, type RequestStatus } from "@/features/perks/meta"
import { countryName } from "@/features/perks/countries"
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
// keyed by the filter so a new filter starts on its first page, as the ideas table is since PR #9. A request opens in
// a sheet with its answers under their questions, and a perk's requests download as XLSX or CSV with a column for
// each question, learned from the owner's earlier perk module (docs/specs/perk.md:184-185, :225-227,
// PerkRequests.java:186-236).
export function AdminPerkRequestsPage({
  status,
  kind,
  perkId,
  onStatusChange,
  onKindChange,
  onPerkChange,
}: {
  status: StatusFilter
  kind: KindFilter
  perkId: string
  onStatusChange: (status: StatusFilter) => void
  onKindChange: (kind: KindFilter) => void
  onPerkChange: (perkId: string) => void
}) {
  const requests = useQuery(
    listPerkRequestsOptions({
      query: {
        ...(status !== "all" && { status }),
        ...(kind !== "all" && { kind }),
        ...(perkId !== ALL_PERKS && { perkId }),
      },
    }),
  )
  const perks = useQuery(listAdminPerksOptions())
  const perkItems = [
    { value: ALL_PERKS, label: "Mọi perk" },
    ...(perks.data?.items ?? []).map((p) => ({ value: p.id, label: p.name })),
  ]
  const [shown, setShown] = useState<PerkRequestBody | null>(null)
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
        return (
          <div className="flex justify-end gap-2">
            <Button variant="ghost" size="sm" onClick={() => setShown(r)}>
              Xem
            </Button>
            {r.status === "pending" && (
              <>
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
              </>
            )}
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
        <Select items={perkItems} value={perkId} onValueChange={(v) => onPerkChange((v as string) ?? ALL_PERKS)}>
          <SelectTrigger className="h-10 w-full sm:h-8 sm:w-56" aria-label="Lọc theo perk">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {perkItems.map((p) => (
              <SelectItem key={p.value} value={p.value}>
                {p.label}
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
        {perkId !== ALL_PERKS && (
          <div className="flex gap-2 sm:ml-auto">
            {(["xlsx", "csv"] as const).map((format) => (
              <a
                key={format}
                href={`/api/admin/perks/${encodeURIComponent(perkId)}/requests/export?format=${format}`}
                download
                className={buttonVariants({ variant: "outline", className: "h-10 flex-1 sm:h-8 sm:flex-none" })}
              >
                <DownloadIcon data-icon="inline-start" />
                Tải {format.toUpperCase()}
              </a>
            ))}
          </div>
        )}
      </div>
      {requests.isPending ? (
        <TableSkeleton />
      ) : (
        <DataTable
          key={`${status}:${kind}:${perkId}`}
          columns={columns}
          data={requests.data?.items ?? []}
          getRowId={(r) => r.id}
          emptyText={
            status === "all" && kind === "all" && perkId === ALL_PERKS
              ? "Chưa có yêu cầu perk nào."
              : "Không có yêu cầu nào khớp bộ lọc."
          }
        />
      )}
      <RequestSheet request={shown} onOpenChange={(open) => !open && setShown(null)} />
    </div>
  )
}

const ALL_PERKS = "all"

// A request as its sheet reads it: who asked, for which idea and what for, then each answer under its question, as
// learned from the owner's earlier perk module (docs/specs/perk.md:225-227).
function RequestSheet({
  request,
  onOpenChange,
}: {
  request: PerkRequestBody | null
  onOpenChange: (open: boolean) => void
}) {
  const r = request
  const who = r?.requester
  return (
    <Sheet open={r !== null} onOpenChange={onOpenChange}>
      <SheetContent className="w-full overflow-y-auto sm:max-w-lg">
        {r && (
          <>
            <SheetHeader className="flex-row items-center gap-3">
              <PerkLogo perk={r.perk} />
              <div className="flex min-w-0 flex-col gap-0.5">
                <SheetTitle>{r.perk.name}</SheetTitle>
                <SheetDescription>
                  {requestKindLabels[r.kind]} · {formatDate(r.createdAt)}
                </SheetDescription>
              </div>
            </SheetHeader>
            <dl className="flex flex-col gap-4 px-4 pb-6 wrap-anywhere">
              <Answer label="Người xin">
                <span className="font-medium">{who?.name || who?.email}</span>
                {who?.name && <span className="block text-muted-foreground">{who.email}</span>}
                {who?.team && <span className="block text-muted-foreground">{who.team}</span>}
              </Answer>
              <Answer label="Trạng thái">
                <span className={cn("font-medium", statusText[r.status])}>{requestStatusLabels[r.status]}</span>
                {r.adminNote && <span className="block text-muted-foreground">{r.adminNote}</span>}
              </Answer>
              {r.idea && (
                <Answer label="Dùng cho ý tưởng nào">
                  <Link to="/ideas/$id" params={{ id: r.idea.id }} className="underline-offset-4 hover:underline">
                    {r.idea.title}
                  </Link>
                </Answer>
              )}
              <Answer label="Bạn sẽ dùng để làm gì">
                <span className="whitespace-pre-line">{r.purpose}</span>
              </Answer>
              {(r.answers ?? []).map((a) => (
                <Answer key={a.id} label={a.label}>
                  <span className="whitespace-pre-line">
                    {a.type === "consent" ? "Đồng ý" : a.type === "country" ? countryName(a.answer) : a.answer}
                  </span>
                </Answer>
              ))}
            </dl>
          </>
        )}
      </SheetContent>
    </Sheet>
  )
}

function Answer({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div className="flex flex-col gap-1">
      <dt className="text-xs font-medium tracking-wide text-muted-foreground uppercase">{label}</dt>
      <dd className="text-sm">{children}</dd>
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
