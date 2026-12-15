import { useMutation } from "@tanstack/react-query"
import { useState } from "react"

import { messageOf } from "@/api/client"
import { revealCommentAuthor, revealIdeaAuthor, type RevealedBody } from "@/api/generated"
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
import { Field, FieldError, FieldLabel } from "@/components/ui/field"
import { Textarea } from "@/components/ui/textarea"

// "Xem người đăng": the admin gives a reason first, the server records the look with it in the audit trail, and only
// then shows the account. shadcn's alert-dialog asks before an action that cannot be taken back, as the look cannot.
export function RevealAuthorDialog({ kind, postId }: { kind: "idea" | "comment"; postId: string }) {
  const [open, setOpen] = useState(false)
  const [reason, setReason] = useState("")
  const [missing, setMissing] = useState(false)
  const reveal = useMutation({
    mutationFn: async (): Promise<RevealedBody> => {
      const options = { path: { postId }, body: { reason: reason.trim() } }
      return (kind === "idea" ? await revealIdeaAuthor(options) : await revealCommentAuthor(options)).data
    },
  })

  function onOpenChange(next: boolean) {
    setOpen(next)
    if (!next) {
      setReason("")
      setMissing(false)
      reveal.reset()
    }
  }

  const shown = reveal.data
  return (
    <AlertDialog open={open} onOpenChange={onOpenChange}>
      <AlertDialogTrigger render={<Button variant="outline" size="sm" />}>Xem người đăng</AlertDialogTrigger>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{shown ? "Người đăng" : "Xem người đăng?"}</AlertDialogTitle>
          <AlertDialogDescription>
            {shown
              ? "Lần xem này đã được ghi vào nhật ký, kèm lý do của bạn."
              : "Bài này được đăng ẩn danh. Lần xem sẽ được ghi vào nhật ký, kèm tên bạn và lý do."}
          </AlertDialogDescription>
        </AlertDialogHeader>
        {shown ? (
          <dl className="grid grid-cols-[auto_1fr] gap-x-4 gap-y-2 text-sm">
            <dt className="text-muted-foreground">Tên</dt>
            <dd className="font-medium">{shown.displayName || "Chưa đặt tên"}</dd>
            <dt className="text-muted-foreground">Email</dt>
            <dd className="font-medium break-all">{shown.email}</dd>
            {shown.team && (
              <>
                <dt className="text-muted-foreground">Nhóm</dt>
                <dd className="font-medium">{shown.team}</dd>
              </>
            )}
          </dl>
        ) : (
          <Field data-invalid={missing || undefined}>
            <FieldLabel htmlFor={`reveal-${postId}`}>Lý do xem?</FieldLabel>
            <Textarea
              id={`reveal-${postId}`}
              value={reason}
              maxLength={500}
              placeholder="Ví dụ: bài bị báo cáo lộ thông tin cá nhân"
              aria-invalid={missing || undefined}
              onChange={(e) => {
                setReason(e.target.value)
                setMissing(false)
              }}
            />
            <FieldError>
              {missing ? "Bạn ghi lý do trước khi xem." : reveal.isError ? messageOf(reveal.error) : undefined}
            </FieldError>
          </Field>
        )}
        <AlertDialogFooter>
          {shown ? (
            <AlertDialogCancel>Đóng</AlertDialogCancel>
          ) : (
            <>
              <AlertDialogCancel>Huỷ</AlertDialogCancel>
              <AlertDialogAction
                disabled={reveal.isPending}
                onClick={() => {
                  if (reason.trim() === "") return setMissing(true)
                  reveal.mutate()
                }}
              >
                Xem người đăng
              </AlertDialogAction>
            </>
          )}
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  )
}
