// The "Báo cáo" dialog: shadcn's dialog with a radio group of reasons laid out as the registry's field-radio example
// (apps/v4/registry/bases/base/examples, base-nova: FieldSet, FieldLegend, a Field per choice with its FieldLabel), an
// optional note and the footer's two buttons. No reference product has a report dialog; the reasons and words are the
// owner's (issue #1, 2026-12-15).
import { useMutation } from "@tanstack/react-query"
import { useId, useState } from "react"
import { toast } from "sonner"

import { messageOf } from "@/api/client"
import { reportComment, reportIdea, type ReportIdeaRequest } from "@/api/generated"
import { Button } from "@/components/ui/button"
import { Dialog, DialogClose, DialogContent, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { Field, FieldLabel, FieldLegend, FieldSet } from "@/components/ui/field"
import { RadioGroup, RadioGroupItem } from "@/components/ui/radio-group"
import { Textarea } from "@/components/ui/textarea"

type Reason = ReportIdeaRequest["reason"]

const reasons: { value: Reason; label: string }[] = [
  { value: "abuse", label: "Công kích, xúc phạm" },
  { value: "personal_info", label: "Lộ thông tin cá nhân" },
  { value: "spam", label: "Spam" },
  { value: "other", label: "Lý do khác" },
]

type ReportDialogProps = {
  target: { type: "idea" | "comment"; id: string }
  open: boolean
  onOpenChange: (open: boolean) => void
}

export function ReportDialog({ target, open, onOpenChange }: ReportDialogProps) {
  const [reason, setReason] = useState<Reason>("abuse")
  const [note, setNote] = useState("")
  const [error, setError] = useState("")
  const id = useId()

  const send = useMutation({
    mutationFn: async () => {
      const options = { path: { targetId: target.id }, body: { reason, note: note.trim() || undefined } }
      return target.type === "idea" ? reportIdea(options) : reportComment(options)
    },
    onSuccess: () => {
      onOpenChange(false)
      setReason("abuse")
      setNote("")
      setError("")
      toast.success("Đã gửi báo cáo, cảm ơn bạn.")
    },
    onError: (err) => setError(messageOf(err)),
  })

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Báo cáo nội dung này?</DialogTitle>
        </DialogHeader>
        <form
          id={id}
          className="flex flex-col gap-4"
          onSubmit={(e) => {
            e.preventDefault()
            send.mutate()
          }}
        >
          <FieldSet>
            <FieldLegend variant="label" className="sr-only">
              Lý do
            </FieldLegend>
            <RadioGroup value={reason} onValueChange={(value) => setReason(value as Reason)}>
              {reasons.map((r) => (
                <Field key={r.value} orientation="horizontal">
                  <RadioGroupItem value={r.value} id={`${id}-${r.value}`} />
                  <FieldLabel htmlFor={`${id}-${r.value}`} className="font-normal">
                    {r.label}
                  </FieldLabel>
                </Field>
              ))}
            </RadioGroup>
          </FieldSet>
          <Textarea
            aria-label="Ghi chú thêm"
            placeholder="Ghi chú thêm, nếu có"
            value={note}
            maxLength={500}
            onChange={(e) => setNote(e.target.value)}
            className="min-h-16"
          />
          {error && (
            <p role="alert" className="text-sm text-destructive">
              {error}
            </p>
          )}
        </form>
        <DialogFooter>
          <DialogClose render={<Button variant="outline" />}>Huỷ</DialogClose>
          <Button type="submit" form={id} disabled={send.isPending}>
            Gửi báo cáo
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
