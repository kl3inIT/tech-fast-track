import { useMutation, useQueryClient } from "@tanstack/react-query"
import { useState } from "react"
import { toast } from "sonner"

import { messageOf, problemOf } from "@/api/client"
import { submitPerk, type PerkSubmissionBody } from "@/api/generated"
import { Button } from "@/components/ui/button"
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { Textarea } from "@/components/ui/textarea"

import { myPerkSubmissionsQuery } from "./queries"

type Values = {
  name: string
  offer: string
  termsUrl: string
  description: string
  category: string
  submitterNote: string
}

type Errors = Partial<Record<keyof Values | "form", string>>

const blank: Values = { name: "", offer: "", termsUrl: "", description: "", category: "", submitterNote: "" }

// "Đề xuất perk" (issue #56's approved design): a signed-in member names the vendor or perk, the offer and its link,
// with an optional short description, group and note for admins; terms, steps and the logo are the admin's after
// approval. The fields and the note only admins read are OpenAlternative's submit form
// (apps/web/app/(web)/submit/form.tsx:109-170, apps/web/server/schemas.ts:13-21 @3a9906b); the waiting toast is
// Quackback's (apps/web/src/components/public/feedback/feedback-header-animated.tsx:320-326 @ab5db47). The form is the
// request dialog's (request-dialog.tsx).
export function SubmitPerkDialog({
  open,
  onOpenChange,
  onSent,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  onSent: (submission: PerkSubmissionBody) => void
}) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[calc(100svh-2rem)] gap-5 overflow-y-auto p-6 sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>Đề xuất perk</DialogTitle>
          <DialogDescription>
            Bạn biết một ưu đãi hay? Gửi để quản trị viên xem xét và thêm vào trang Perk.
          </DialogDescription>
        </DialogHeader>
        {open && <SubmitForm onSent={onSent} />}
      </DialogContent>
    </Dialog>
  )
}

function check(v: Values): Errors {
  const errors: Errors = {}
  if (!v.name.trim()) errors.name = "Bạn ghi tên nhà cung cấp hoặc perk."
  if (!v.offer.trim()) errors.offer = "Bạn ghi ưu đãi, ví dụ: Miễn phí 3 tháng."
  if (!/^https:\/\/\S+$/.test(v.termsUrl.trim())) errors.termsUrl = "Liên kết phải bắt đầu bằng https://."
  return errors
}

function SubmitForm({ onSent }: { onSent: (submission: PerkSubmissionBody) => void }) {
  const queryClient = useQueryClient()
  const [values, setValues] = useState<Values>(blank)
  const [errors, setErrors] = useState<Errors>({})
  const set = (key: keyof Values) => (e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) =>
    setValues((v) => ({ ...v, [key]: e.target.value }))

  const send = useMutation({
    mutationFn: async () =>
      (
        await submitPerk({
          body: {
            name: values.name.trim(),
            offer: values.offer.trim(),
            termsUrl: values.termsUrl.trim(),
            ...(values.description.trim() && { description: values.description.trim() }),
            ...(values.category.trim() && { category: values.category.trim() }),
            ...(values.submitterNote.trim() && { submitterNote: values.submitterNote.trim() }),
          },
        })
      ).data,
    onSuccess: (created) => {
      queryClient.setQueryData<PerkSubmissionBody[]>(myPerkSubmissionsQuery.queryKey, (old) => [
        created,
        ...(old ?? []),
      ])
      void queryClient.invalidateQueries({ queryKey: myPerkSubmissionsQuery.queryKey })
      toast.success("Đã gửi đề xuất, quản trị viên sẽ xem xét")
      onSent(created)
    },
    onError: (err) =>
      setErrors(
        problemOf(err).code === "PERK_SUBMISSION_DUPLICATE" ? { termsUrl: messageOf(err) } : { form: messageOf(err) },
      ),
  })

  const field = (key: keyof Values) => ({
    id: `submit-${key}`,
    value: values[key],
    onChange: set(key),
    "aria-invalid": errors[key] ? true : undefined,
  })

  return (
    <form
      noValidate
      className="flex flex-col gap-4"
      onSubmit={(event) => {
        event.preventDefault()
        const found = check(values)
        setErrors(found)
        const first = (["name", "offer", "termsUrl"] as const).find((k) => found[k])
        if (first) {
          document.getElementById(`submit-${first}`)?.focus()
          return
        }
        send.mutate()
      }}
    >
      <FieldGroup className="gap-4">
        <Field data-invalid={errors.name ? true : undefined}>
          <FieldLabel htmlFor="submit-name">Tên nhà cung cấp / perk</FieldLabel>
          <Input {...field("name")} maxLength={120} className="h-10 sm:h-8" />
          <FieldError>{errors.name}</FieldError>
        </Field>
        <Field data-invalid={errors.offer ? true : undefined}>
          <FieldLabel htmlFor="submit-offer">Ưu đãi</FieldLabel>
          <Input {...field("offer")} maxLength={120} placeholder="Ví dụ: Miễn phí 3 tháng" className="h-10 sm:h-8" />
          <FieldError>{errors.offer}</FieldError>
        </Field>
        <Field data-invalid={errors.termsUrl ? true : undefined}>
          <FieldLabel htmlFor="submit-termsUrl">Liên kết ưu đãi</FieldLabel>
          <Input
            {...field("termsUrl")}
            type="url"
            inputMode="url"
            maxLength={2048}
            placeholder="https://"
            className="h-10 sm:h-8"
          />
          <FieldError>{errors.termsUrl}</FieldError>
        </Field>
        <Field>
          <FieldLabel htmlFor="submit-description">Mô tả ngắn</FieldLabel>
          <Textarea {...field("description")} rows={2} maxLength={500} />
          <FieldDescription>Không bắt buộc.</FieldDescription>
        </Field>
        <Field>
          <FieldLabel htmlFor="submit-category">Nhóm</FieldLabel>
          <Input {...field("category")} maxLength={60} placeholder="Ví dụ: Cloud & AI" className="h-10 sm:h-8" />
          <FieldDescription>Không bắt buộc.</FieldDescription>
        </Field>
        <Field>
          <FieldLabel htmlFor="submit-submitterNote">Ghi chú cho quản trị viên</FieldLabel>
          <Textarea {...field("submitterNote")} rows={2} maxLength={500} />
          <FieldDescription>Không bắt buộc. Chỉ quản trị viên đọc.</FieldDescription>
        </Field>
      </FieldGroup>
      {errors.form && <FieldError>{errors.form}</FieldError>}
      <Button type="submit" size="lg" className="h-10 w-full" disabled={send.isPending}>
        Gửi đề xuất
      </Button>
    </form>
  )
}
