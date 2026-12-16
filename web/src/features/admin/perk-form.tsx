import { useForm } from "@tanstack/react-form"
import { useMutation, useQueryClient } from "@tanstack/react-query"
import { useEffect, useMemo, useState } from "react"
import { toast } from "sonner"

import { messageOf } from "@/api/client"
import { createPerk, setPerkLogo, updatePerk, type AdminPerkBody, type Question } from "@/api/generated"
import { Button } from "@/components/ui/button"
import { Checkbox } from "@/components/ui/checkbox"
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Switch } from "@/components/ui/switch"
import { Textarea } from "@/components/ui/textarea"
import { perkStatuses, type PerkStatus } from "@/features/perks/meta"
import { PerkLogo } from "@/features/perks/perk-logo"

const questionTypeLabels: Record<Question["type"], string> = {
  text: "một dòng",
  paragraph: "đoạn văn",
  email: "email",
  url: "link",
  phone: "số điện thoại",
  number: "số",
  country: "quốc gia",
  choice: "chọn một",
  choices: "chọn nhiều",
  consent: "đồng ý",
}

const maxLogoBytes = 1024 * 1024
const logoTypes = ["image/jpeg", "image/png", "image/webp"]

type Values = {
  name: string
  offer: string
  category: string
  description: string
  steps: string
  about: string
  terms: string
  termsUrl: string
  sortOrder: string
  status: PerkStatus
  featured: boolean
  preregister: boolean
}

function valuesOf(p?: AdminPerkBody): Values {
  return {
    name: p?.name ?? "",
    offer: p?.offer ?? "",
    category: p?.category ?? "",
    description: p?.description ?? "",
    steps: p?.steps?.join("\n") ?? "",
    about: p?.about ?? "",
    terms: p?.terms ?? "",
    termsUrl: p?.termsUrl ?? "",
    sortOrder: String(p?.sortOrder ?? 0),
    status: p?.status ?? "active",
    featured: p?.featured ?? false,
    preregister: p?.preregister ?? false,
  }
}

// Adds or changes a perk, as the challenge form does (challenge-form.tsx: TanStack Form, then the image sent as the
// body), with the steps one per line and the logo checked here as the server checks it: JPEG, PNG or WebP up to 1 MB.
// The page's about, terms and terms address are learned from the owner's earlier perk module (its perk form fields,
// web/src/features/perk/perk-form.tsx:42-59, 97-101); the questions are loaded by the owner and shown read-only.
export function PerkForm({ perk, onSaved }: { perk?: AdminPerkBody; onSaved: () => void }) {
  const queryClient = useQueryClient()
  // Once created, the perk is changed, not added again, when its logo is refused and the form is sent once more.
  const [saved, setSaved] = useState(perk)
  const [logo, setLogo] = useState<File | null>(null)
  const [logoError, setLogoError] = useState<string>()
  const logoUrl = useMemo(() => (logo ? URL.createObjectURL(logo) : undefined), [logo])
  useEffect(
    () => () => {
      if (logoUrl) URL.revokeObjectURL(logoUrl)
    },
    [logoUrl],
  )

  const save = useMutation({
    mutationFn: async (v: Values) => {
      const body = {
        name: v.name.trim(),
        offer: v.offer.trim(),
        category: v.category.trim(),
        description: v.description.trim(),
        steps: v.steps
          .split("\n")
          .map((s) => s.trim())
          .filter(Boolean),
        about: v.about.trim(),
        terms: v.terms.trim(),
        termsUrl: v.termsUrl.trim(),
        sortOrder: Number.parseInt(v.sortOrder, 10) || 0,
        featured: v.status === "active" && v.featured,
        status: v.status,
        preregister: v.preregister,
      }
      let next = saved
        ? (await updatePerk({ path: { perkId: saved.id }, body })).data
        : (await createPerk({ body })).data
      setSaved(next)
      if (logo)
        next = (await setPerkLogo({ path: { perkId: next.id }, body: logo, headers: { "Content-Type": logo.type } }))
          .data
      return next
    },
    onSettled: () => {
      for (const _id of ["listAdminPerks", "listPerkRequests", "getPerk"])
        void queryClient.invalidateQueries({ queryKey: [{ _id }] })
      void queryClient.invalidateQueries({ queryKey: ["perks"] })
    },
    onSuccess: () => {
      toast.success("Đã lưu perk")
      onSaved()
    },
  })

  const form = useForm({
    defaultValues: valuesOf(perk),
    onSubmit: ({ value }) => save.mutateAsync(value).catch(() => undefined),
  })

  return (
    <form
      noValidate
      className="flex flex-col gap-6"
      onSubmit={(event) => {
        event.preventDefault()
        void form.handleSubmit()
      }}
    >
      <FieldGroup>
        <form.Field
          name="name"
          validators={{
            onSubmit: ({ value }) =>
              value.trim() === ""
                ? "Nhập tên perk."
                : value.trim().length > 120
                  ? "Tên perk tối đa 120 ký tự."
                  : undefined,
          }}
        >
          {(field) => (
            <Field data-invalid={field.state.meta.errors.length > 0 || undefined}>
              <FieldLabel htmlFor="perk-name">Tên perk</FieldLabel>
              <Input
                id="perk-name"
                value={field.state.value}
                onBlur={field.handleBlur}
                onChange={(e) => field.handleChange(e.target.value)}
                aria-invalid={field.state.meta.errors.length > 0 || undefined}
              />
              <FieldError>{field.state.meta.errors[0]}</FieldError>
            </Field>
          )}
        </form.Field>
        <form.Field name="offer">
          {(field) => (
            <Field>
              <FieldLabel htmlFor="perk-offer">Ưu đãi</FieldLabel>
              <Input
                id="perk-offer"
                maxLength={120}
                placeholder="Ví dụ: Miễn phí 3 tháng"
                value={field.state.value}
                onBlur={field.handleBlur}
                onChange={(e) => field.handleChange(e.target.value)}
              />
            </Field>
          )}
        </form.Field>
        <form.Field name="category">
          {(field) => (
            <Field>
              <FieldLabel htmlFor="perk-category">Nhóm</FieldLabel>
              <Input
                id="perk-category"
                maxLength={60}
                placeholder="Ví dụ: Cloud & AI"
                value={field.state.value}
                onBlur={field.handleBlur}
                onChange={(e) => field.handleChange(e.target.value)}
              />
              <FieldDescription>
                Cloud & AI, Công cụ, Dữ liệu, Tư vấn, Thiết kế hoặc Khác có biểu tượng riêng.
              </FieldDescription>
            </Field>
          )}
        </form.Field>
        <form.Field name="description">
          {(field) => (
            <Field>
              <FieldLabel htmlFor="perk-description">Mô tả ngắn</FieldLabel>
              <Textarea
                id="perk-description"
                rows={2}
                maxLength={500}
                value={field.state.value}
                onBlur={field.handleBlur}
                onChange={(e) => field.handleChange(e.target.value)}
              />
            </Field>
          )}
        </form.Field>
        <form.Field
          name="steps"
          validators={{
            onSubmit: ({ value }) =>
              value.split("\n").filter((s) => s.trim()).length > 10 ? "Tối đa 10 bước." : undefined,
          }}
        >
          {(field) => (
            <Field data-invalid={field.state.meta.errors.length > 0 || undefined}>
              <FieldLabel htmlFor="perk-steps">Cách nhận</FieldLabel>
              <Textarea
                id="perk-steps"
                rows={4}
                placeholder={"Gửi yêu cầu\nNhận mã qua email"}
                value={field.state.value}
                onBlur={field.handleBlur}
                onChange={(e) => field.handleChange(e.target.value)}
              />
              <FieldDescription>Mỗi dòng một bước, theo thứ tự.</FieldDescription>
              <FieldError>{field.state.meta.errors[0]}</FieldError>
            </Field>
          )}
        </form.Field>
        <form.Field name="about">
          {(field) => (
            <Field>
              <FieldLabel htmlFor="perk-about">Giới thiệu</FieldLabel>
              <Textarea
                id="perk-about"
                rows={4}
                maxLength={4000}
                value={field.state.value}
                onBlur={field.handleBlur}
                onChange={(e) => field.handleChange(e.target.value)}
              />
              <FieldDescription>Hiện đầy đủ trên trang perk. Tối đa 4000 ký tự.</FieldDescription>
            </Field>
          )}
        </form.Field>
        <form.Field name="terms">
          {(field) => (
            <Field>
              <FieldLabel htmlFor="perk-terms">Điều khoản</FieldLabel>
              <Textarea
                id="perk-terms"
                rows={3}
                maxLength={4000}
                value={field.state.value}
                onBlur={field.handleBlur}
                onChange={(e) => field.handleChange(e.target.value)}
              />
            </Field>
          )}
        </form.Field>
        <form.Field
          name="termsUrl"
          validators={{
            onSubmit: ({ value }) =>
              value.trim() !== "" && !/^https:\/\/\S+$/.test(value.trim())
                ? "Link điều khoản phải bắt đầu bằng https://."
                : undefined,
          }}
        >
          {(field) => (
            <Field data-invalid={field.state.meta.errors.length > 0 || undefined}>
              <FieldLabel htmlFor="perk-terms-url">Link điều khoản</FieldLabel>
              <Input
                id="perk-terms-url"
                type="url"
                inputMode="url"
                maxLength={2048}
                placeholder="https://"
                value={field.state.value}
                onBlur={field.handleBlur}
                onChange={(e) => field.handleChange(e.target.value)}
                aria-invalid={field.state.meta.errors.length > 0 || undefined}
              />
              <FieldError>{field.state.meta.errors[0]}</FieldError>
            </Field>
          )}
        </form.Field>
        <Field>
          <FieldLabel>Câu hỏi khi xin perk</FieldLabel>
          {(perk?.questions ?? []).length > 0 ? (
            <ol className="flex list-decimal flex-col gap-1 pl-5 text-sm" data-testid="perk-questions">
              {(perk?.questions ?? []).map((q) => (
                <li key={q.id}>
                  {q.label}
                  <span className="text-muted-foreground">
                    {" "}
                    · {questionTypeLabels[q.type]}
                    {q.required ? " · bắt buộc" : ""}
                  </span>
                </li>
              ))}
            </ol>
          ) : (
            <FieldDescription>Không có. Người xin chỉ ghi ý tưởng và việc sẽ dùng.</FieldDescription>
          )}
        </Field>
        <form.Field name="sortOrder">
          {(field) => (
            <Field>
              <FieldLabel htmlFor="perk-sort">Thứ tự</FieldLabel>
              <Input
                id="perk-sort"
                type="number"
                min={-1000}
                max={1000}
                className="w-28"
                value={field.state.value}
                onBlur={field.handleBlur}
                onChange={(e) => field.handleChange(e.target.value)}
              />
              <FieldDescription>Số nhỏ hiện trước.</FieldDescription>
            </Field>
          )}
        </form.Field>
        <form.Field name="status">
          {(field) => (
            <Field>
              <FieldLabel htmlFor="perk-status">Trạng thái</FieldLabel>
              <Select
                items={perkStatuses}
                value={field.state.value}
                onValueChange={(v) => {
                  const next = (v as PerkStatus | null) ?? "active"
                  field.handleChange(next)
                  if (next !== "active") form.setFieldValue("featured", false)
                }}
              >
                <SelectTrigger id="perk-status" className="h-10 w-44 sm:h-8" aria-label="Trạng thái">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {perkStatuses.map((s) => (
                    <SelectItem key={s.value} value={s.value}>
                      {s.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </Field>
          )}
        </form.Field>
        <form.Subscribe selector={(s) => s.values.status}>
          {(status) => (
            <>
              {status === "coming_soon" && (
                <form.Field name="preregister">
                  {(field) => (
                    <Field orientation="horizontal">
                      <Switch
                        id="perk-preregister"
                        checked={field.state.value}
                        onCheckedChange={(checked) => field.handleChange(checked)}
                      />
                      <div className="grid gap-0.5">
                        <FieldLabel htmlFor="perk-preregister">Cho đăng ký trước</FieldLabel>
                        <FieldDescription>Cho phép người đã đăng nhập đăng ký trước khi perk mở.</FieldDescription>
                      </div>
                    </Field>
                  )}
                </form.Field>
              )}
              <form.Field name="featured">
                {(field) => (
                  <Field orientation="horizontal">
                    <Checkbox
                      id="perk-featured"
                      disabled={status !== "active"}
                      checked={status === "active" && field.state.value}
                      onCheckedChange={(checked) => field.handleChange(checked === true)}
                    />
                    <div className="grid gap-0.5">
                      <FieldLabel htmlFor="perk-featured">Nổi bật</FieldLabel>
                      <FieldDescription>Hiện to ở đầu trang Perk. Chỉ một perk đang mở được nổi bật.</FieldDescription>
                    </div>
                  </Field>
                )}
              </form.Field>
            </>
          )}
        </form.Subscribe>
        <Field data-invalid={logoError ? true : undefined}>
          <FieldLabel htmlFor="perk-logo">Logo</FieldLabel>
          <form.Subscribe selector={(s) => [s.values.name, s.values.category] as const}>
            {([name, category]) => <PerkLogo perk={{ name, category, logoUrl: logoUrl ?? saved?.logoUrl }} size="lg" />}
          </form.Subscribe>
          <Input
            id="perk-logo"
            type="file"
            accept={logoTypes.join(",")}
            onChange={(e) => {
              const file = e.target.files?.[0] ?? null
              setLogoError(undefined)
              if (file && !logoTypes.includes(file.type)) return setLogoError("Logo là ảnh JPEG, PNG hoặc WebP.")
              if (file && file.size > maxLogoBytes) return setLogoError("Logo tối đa 1 MB.")
              setLogo(file)
            }}
          />
          <FieldDescription>JPEG, PNG hoặc WebP, tối đa 1 MB. Ảnh vuông nền trong hiện đẹp nhất.</FieldDescription>
          <FieldError>{logoError}</FieldError>
        </Field>
        {save.isError && <FieldError>{messageOf(save.error)}</FieldError>}
      </FieldGroup>
      <Button type="submit" disabled={save.isPending || !!logoError}>
        Lưu perk
      </Button>
    </form>
  )
}
