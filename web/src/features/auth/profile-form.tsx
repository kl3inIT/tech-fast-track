import { useForm } from "@tanstack/react-form"
import { useMutation, useQueryClient } from "@tanstack/react-query"

import { messageOf } from "@/api/client"
import { setMyProfile, type AccountBody } from "@/api/generated"
import { Button } from "@/components/ui/button"
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { meQuery } from "@/features/auth/session"

// The name and team people see beside what someone posts, set after the first sign-in and changed from the menu.
export function ProfileForm({
  account,
  submitLabel,
  onSaved,
  onSkip,
}: {
  account: AccountBody
  submitLabel: string
  onSaved: (account: AccountBody) => void
  onSkip?: () => void
}) {
  const queryClient = useQueryClient()
  const save = useMutation({
    mutationFn: async (value: { displayName: string; team: string }) => (await setMyProfile({ body: value })).data,
    onSuccess: (saved) => {
      queryClient.setQueryData(meQuery.queryKey, saved)
      onSaved(saved)
    },
  })

  const form = useForm({
    defaultValues: { displayName: account.displayName, team: account.team },
    onSubmit: ({ value }) => save.mutateAsync(value).catch(() => undefined),
  })

  return (
    <form
      noValidate
      onSubmit={(event) => {
        event.preventDefault()
        void form.handleSubmit()
      }}
    >
      <FieldGroup>
        <form.Field
          name="displayName"
          validators={{
            onSubmit: ({ value }) =>
              value.trim() === ""
                ? "Nhập tên hiển thị."
                : value.trim().length > 50
                  ? "Tên hiển thị tối đa 50 ký tự."
                  : undefined,
          }}
        >
          {(field) => (
            <Field data-invalid={field.state.meta.errors.length > 0 || undefined}>
              <FieldLabel htmlFor="displayName">Tên hiển thị</FieldLabel>
              <Input
                id="displayName"
                autoComplete="name"
                placeholder="Nguyễn Văn An"
                value={field.state.value}
                onBlur={field.handleBlur}
                onChange={(e) => field.handleChange(e.target.value)}
                aria-invalid={field.state.meta.errors.length > 0 || undefined}
              />
              <FieldError>{field.state.meta.errors[0]}</FieldError>
            </Field>
          )}
        </form.Field>
        <form.Field
          name="team"
          validators={{
            onSubmit: ({ value }) => (value.trim().length > 50 ? "Tên nhóm tối đa 50 ký tự." : undefined),
          }}
        >
          {(field) => (
            <Field data-invalid={field.state.meta.errors.length > 0 || undefined}>
              <FieldLabel htmlFor="team">Nhóm / phòng ban</FieldLabel>
              <Input
                id="team"
                autoComplete="organization-title"
                placeholder="Nhóm Dữ liệu"
                value={field.state.value}
                onBlur={field.handleBlur}
                onChange={(e) => field.handleChange(e.target.value)}
              />
              <FieldDescription>Hiện cạnh tên khi bạn đăng ý tưởng không ẩn danh.</FieldDescription>
              <FieldError>{field.state.meta.errors[0]}</FieldError>
            </Field>
          )}
        </form.Field>
        {save.isError && <FieldError>{messageOf(save.error)}</FieldError>}
        <Field>
          <Button type="submit" disabled={save.isPending}>
            {submitLabel}
          </Button>
          {onSkip && (
            <Button type="button" variant="ghost" onClick={onSkip}>
              Bỏ qua
            </Button>
          )}
        </Field>
      </FieldGroup>
    </form>
  )
}
