import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { createColumnHelper } from "@tanstack/react-table"
import { ArrowUpRightIcon } from "lucide-react"
import { useId, useState } from "react"
import { toast } from "sonner"

import { messageOf } from "@/api/client"
import { decidePerkSubmission, type PerkSubmissionBody } from "@/api/generated"
import { listPerkSubmissionsOptions } from "@/api/generated/@tanstack/react-query.gen"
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
import { Button } from "@/components/ui/button"
import { Field, FieldDescription, FieldError, FieldLabel } from "@/components/ui/field"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Textarea } from "@/components/ui/textarea"
import { formatDate } from "@/features/challenges/deadline"
import { submissionStatusLabels, type SubmissionStatus } from "@/features/perks/meta"
import { statusText } from "@/features/perks/perk-card"
import { cn } from "@/lib/utils"

import { TableSkeleton } from "./ideas-page"

export type SubmissionFilter = SubmissionStatus | "all"

const statusItems: { value: SubmissionFilter; label: string }[] = [
  { value: "all", label: "Mọi trạng thái" },
  { value: "pending", label: submissionStatusLabels.pending },
  { value: "approved", label: submissionStatusLabels.approved },
  { value: "declined", label: submissionStatusLabels.declined },
]

const MIN_REASON = 10

const column = createColumnHelper<DataTableFeatures, PerkSubmissionBody>()

// "Đề xuất chờ duyệt" in /admin/perks (issue #56's approved design): members' submissions in the shared data table,
// the pending first, then the latest, as Quackback's moderation queue (apps/web/src/lib/server/domains/moderation/
// moderation.service.ts:205-230 @ab5db47) and "Yêu cầu perk" (perk-requests-page.tsx) list theirs. Approving makes a
// coming_soon perk; the row then links to that perk's edit form, as OpenAlternative's admin table links each tool to
// its edit page (apps/web/app/admin/tools/_components/tools-table-columns.tsx:53 @3a9906b). Declining asks for a
// reason of 10 characters at least, as ever-works does (apps/web/lib/utils/review-notes.ts:15-43 @cbc4a4a).
export function PerkSubmissionsQueue({
  status,
  onStatusChange,
  onEditPerk,
}: {
  status: SubmissionFilter
  onStatusChange: (status: SubmissionFilter) => void
  onEditPerk: (perkId: string) => void
}) {
  const submissions = useQuery(listPerkSubmissionsOptions({ query: status === "all" ? {} : { status } }))
  const queryClient = useQueryClient()

  const decide = useMutation({
    mutationFn: async (v: { id: string; status: "approved" | "declined"; note: string }) =>
      (await decidePerkSubmission({ path: { submissionId: v.id }, body: { status: v.status, note: v.note.trim() } }))
        .data,
    onSuccess: (s) => {
      toast.success(s.status === "approved" ? "Đã duyệt đề xuất. Perk đang ở trạng thái Sắp có." : "Đã từ chối đề xuất")
      for (const _id of ["listPerkSubmissions", "listAdminPerks"])
        void queryClient.invalidateQueries({ queryKey: [{ _id }] })
      void queryClient.invalidateQueries({ queryKey: ["perks"] })
    },
    onError: (error) => toast.error(messageOf(error)),
  })

  const columns = column.columns([
    column.accessor("name", {
      header: "Đề xuất",
      cell: ({ row }) => {
        const s = row.original
        return (
          <div className="flex max-w-[22rem] min-w-52 flex-col gap-0.5 whitespace-normal">
            <span className="font-medium">{s.name}</span>
            <span className="text-xs text-muted-foreground">{s.offer}</span>
            <a
              href={s.termsUrl}
              target="_blank"
              rel="noopener noreferrer nofollow"
              className="inline-flex w-fit items-center gap-1 text-xs break-all text-brand-ink underline-offset-4 hover:underline"
            >
              {s.termsUrl}
              <ArrowUpRightIcon className="size-3 shrink-0" aria-hidden />
            </a>
            {(s.category || s.description) && (
              <span className="line-clamp-2 text-xs text-muted-foreground">
                {[s.category, s.description].filter(Boolean).join(" · ")}
              </span>
            )}
          </div>
        )
      },
    }),
    column.display({
      id: "submitter",
      header: "Người đề xuất",
      cell: ({ row }) => {
        const who = row.original.submitter
        return (
          <div className="flex min-w-40 flex-col gap-0.5 whitespace-normal">
            <span className="font-medium">{who?.name || who?.email}</span>
            {who?.name && <span className="text-xs text-muted-foreground">{who.email}</span>}
          </div>
        )
      },
    }),
    column.accessor("submitterNote", {
      header: "Ghi chú",
      cell: ({ getValue }) =>
        getValue() ? (
          <span className="line-clamp-3 max-w-64 min-w-40 whitespace-normal">{getValue()}</span>
        ) : (
          <span className="text-muted-foreground">Không có</span>
        ),
    }),
    column.accessor("status", {
      header: "Trạng thái",
      cell: ({ row }) => {
        const s = row.original
        return (
          <div className="flex max-w-56 flex-col gap-1 whitespace-normal">
            <span className={cn("font-medium", statusText[s.status])}>{submissionStatusLabels[s.status]}</span>
            {s.adminNote && <span className="line-clamp-2 text-xs text-muted-foreground">{s.adminNote}</span>}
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
        const s = row.original
        if (s.status === "approved" && s.perkId) {
          const perkId = s.perkId
          return (
            <div className="flex justify-end">
              <Button variant="outline" size="sm" onClick={() => onEditPerk(perkId)}>
                Sửa perk
              </Button>
            </div>
          )
        }
        if (s.status !== "pending") return null
        return (
          <div className="flex justify-end gap-2">
            <ApproveButton
              submission={s}
              pending={decide.isPending}
              onConfirm={() => decide.mutateAsync({ id: s.id, status: "approved", note: "" })}
            />
            <DeclineButton
              submission={s}
              pending={decide.isPending}
              onConfirm={(reason) => decide.mutateAsync({ id: s.id, status: "declined", note: reason })}
            />
          </div>
        )
      },
    }),
  ])

  return (
    <div className="flex flex-col gap-4">
      <Select
        items={statusItems}
        value={status}
        onValueChange={(v) => onStatusChange((v as SubmissionFilter) ?? "all")}
      >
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
      {submissions.isPending ? (
        <TableSkeleton />
      ) : (
        <DataTable
          key={status}
          columns={columns}
          data={submissions.data?.items ?? []}
          getRowId={(s) => s.id}
          emptyText={status === "all" ? "Chưa có đề xuất nào." : "Không có đề xuất nào khớp bộ lọc."}
        />
      )}
    </div>
  )
}

function ApproveButton({
  submission,
  pending,
  onConfirm,
}: {
  submission: PerkSubmissionBody
  pending: boolean
  onConfirm: () => Promise<unknown>
}) {
  const [open, setOpen] = useState(false)
  return (
    <AlertDialog open={open} onOpenChange={setOpen}>
      <AlertDialogTrigger render={<Button size="sm" />}>Duyệt</AlertDialogTrigger>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Duyệt đề xuất này?</AlertDialogTitle>
          <AlertDialogDescription>
            {submission.name} thành perk Sắp có, ghi tên người đề xuất. Bạn sửa nội dung, thêm logo rồi mở perk sau.
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>Huỷ</AlertDialogCancel>
          <AlertDialogAction
            disabled={pending}
            onClick={() =>
              void onConfirm().then(
                () => setOpen(false),
                () => undefined,
              )
            }
          >
            Duyệt
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  )
}

function DeclineButton({
  submission,
  pending,
  onConfirm,
}: {
  submission: PerkSubmissionBody
  pending: boolean
  onConfirm: (reason: string) => Promise<unknown>
}) {
  const [open, setOpen] = useState(false)
  const [reason, setReason] = useState("")
  const [error, setError] = useState("")
  const reasonId = useId()
  return (
    <AlertDialog
      open={open}
      onOpenChange={(next) => {
        setOpen(next)
        if (!next) {
          setReason("")
          setError("")
        }
      }}
    >
      <AlertDialogTrigger render={<Button variant="outline" size="sm" />}>Từ chối</AlertDialogTrigger>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Từ chối đề xuất này?</AlertDialogTitle>
          <AlertDialogDescription>
            {submission.name}. Người đề xuất nhận email kèm lý do của bạn.
          </AlertDialogDescription>
        </AlertDialogHeader>
        <Field data-invalid={error ? true : undefined}>
          <FieldLabel htmlFor={reasonId}>Lý do</FieldLabel>
          <Textarea
            id={reasonId}
            rows={3}
            maxLength={500}
            placeholder="Ví dụ: ưu đãi này đã hết hạn"
            value={reason}
            aria-invalid={error ? true : undefined}
            onChange={(e) => {
              setReason(e.target.value)
              setError("")
            }}
          />
          {error ? <FieldError>{error}</FieldError> : <FieldDescription>Bắt buộc, ít nhất 10 ký tự.</FieldDescription>}
        </Field>
        <AlertDialogFooter>
          <AlertDialogCancel>Huỷ</AlertDialogCancel>
          <AlertDialogAction
            variant="destructive"
            disabled={pending}
            onClick={() => {
              if (reason.trim().length < MIN_REASON) {
                setError("Bạn ghi lý do từ chối, ít nhất 10 ký tự.")
                document.getElementById(reasonId)?.focus()
                return
              }
              setError("")
              void onConfirm(reason).then(
                () => setOpen(false),
                () => undefined,
              )
            }}
          >
            Từ chối
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  )
}
