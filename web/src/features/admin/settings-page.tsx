import { useForm } from "@tanstack/react-form"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { toast } from "sonner"

import { messageOf } from "@/api/client"
import { saveSiteSettings, type SettingsBody } from "@/api/generated"
import { getSiteSettingsOptions } from "@/api/generated/@tanstack/react-query.gen"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { Textarea } from "@/components/ui/textarea"
import { siteSettingsQuery } from "@/features/ideas/queries"

import { AdminPageHeader } from "./admin-page"
import { TableSkeleton } from "./ideas-page"

type Values = Omit<SettingsBody, "updatedAt">

export const fields: {
  name: keyof Values
  label: string
  max: number
  required?: boolean
  long?: boolean
  hint?: string
}[] = [
  {
    name: "productName",
    label: "Tên sản phẩm",
    max: 100,
    required: true,
    hint: "Hiện ở thanh trên cùng.",
  },
  { name: "heroEyebrow", label: "Dòng nhỏ trên tiêu đề", max: 100, hint: "Để trống nếu không cần." },
  { name: "heroTitle", label: "Tiêu đề trang chủ", max: 200, required: true },
  { name: "heroSubtitle", label: "Mô tả dưới tiêu đề", max: 500, long: true },
]

// "Cài đặt trang": the site's own words, in one TanStack Form as the profile form, saved whole.
export function AdminSettingsPage() {
  const settings = useQuery(getSiteSettingsOptions())
  return (
    <div className="flex max-w-2xl flex-col gap-4">
      <AdminPageHeader title="Cài đặt trang" description="Chữ trên trang chủ. Mọi người thấy ngay khi bạn lưu." />
      {settings.isPending ? (
        <TableSkeleton />
      ) : settings.data ? (
        <SettingsForm settings={settings.data} />
      ) : (
        <FieldError>{messageOf(settings.error)}</FieldError>
      )}
    </div>
  )
}

function SettingsForm({ settings }: { settings: SettingsBody }) {
  const queryClient = useQueryClient()
  const save = useMutation({
    mutationFn: async (body: Values) => (await saveSiteSettings({ body })).data,
    onSuccess: (saved) => {
      queryClient.setQueryData(getSiteSettingsOptions().queryKey, saved)
      void queryClient.invalidateQueries({ queryKey: siteSettingsQuery.queryKey })
      toast.success("Đã lưu cài đặt trang")
    },
  })
  const form = useForm({
    defaultValues: {
      productName: settings.productName,
      heroEyebrow: settings.heroEyebrow,
      heroTitle: settings.heroTitle,
      heroSubtitle: settings.heroSubtitle,
    } satisfies Values,
    onSubmit: ({ value }) => save.mutateAsync(value).catch(() => undefined),
  })

  return (
    <Card>
      <CardContent>
        <form
          noValidate
          onSubmit={(event) => {
            event.preventDefault()
            void form.handleSubmit()
          }}
        >
          <FieldGroup>
            {fields.map((f) => (
              <form.Field
                key={f.name}
                name={f.name}
                validators={{
                  onSubmit: ({ value }) =>
                    f.required && value.trim() === ""
                      ? `Nhập ${f.label.toLowerCase()}.`
                      : value.length > f.max
                        ? `Tối đa ${f.max} ký tự.`
                        : undefined,
                }}
              >
                {(field) => {
                  const invalid = field.state.meta.errors.length > 0 || undefined
                  const props = {
                    id: `settings-${f.name}`,
                    value: field.state.value,
                    maxLength: f.max,
                    onBlur: field.handleBlur,
                    "aria-invalid": invalid,
                  }
                  return (
                    <Field data-invalid={invalid}>
                      <FieldLabel htmlFor={props.id}>{f.label}</FieldLabel>
                      {f.long ? (
                        <Textarea rows={3} {...props} onChange={(e) => field.handleChange(e.target.value)} />
                      ) : (
                        <Input {...props} onChange={(e) => field.handleChange(e.target.value)} />
                      )}
                      {f.hint && <FieldDescription>{f.hint}</FieldDescription>}
                      <FieldError>{field.state.meta.errors[0]}</FieldError>
                    </Field>
                  )
                }}
              </form.Field>
            ))}
            {save.isError && <FieldError>{messageOf(save.error)}</FieldError>}
            <Field orientation="horizontal">
              <Button type="submit" disabled={save.isPending}>
                Lưu
              </Button>
            </Field>
          </FieldGroup>
        </form>
      </CardContent>
    </Card>
  )
}
