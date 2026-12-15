import { useForm } from "@tanstack/react-form"
import { useMutation, useQueryClient } from "@tanstack/react-query"
import { useEffect, useMemo, useState } from "react"
import { toast } from "sonner"

import { messageOf } from "@/api/client"
import { createChallenge, setChallengeCover, updateChallenge, type ChallengeBody } from "@/api/generated"
import { Button } from "@/components/ui/button"
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { Textarea } from "@/components/ui/textarea"

const maxCoverBytes = 5 * 1024 * 1024
const coverTypes = ["image/jpeg", "image/png", "image/webp"]

type Values = { title: string; description: string; setBy: string; offered: string; deadline: string }

function valuesOf(c?: ChallengeBody): Values {
  return {
    title: c?.title ?? "",
    description: c?.description ?? "",
    setBy: c?.setBy ?? "",
    offered: c?.offered ?? "",
    // The date input holds the local day of the deadline.
    deadline: c?.deadline ? new Date(c.deadline).toLocaleDateString("en-CA") : "",
  }
}

// Adds or changes a challenge with TanStack Form, as the profile form does, then sends the cover chosen, if any, as
// the image itself (the server takes JPEG, PNG or WebP up to 5 MB). A deadline is the end of the chosen day.
// A challenge made before its cover fails stays in the form, which then changes it, so a retry makes no second one.
export function ChallengeForm({
  challenge: given,
  onSaved,
  onCreated,
}: {
  challenge?: ChallengeBody
  onSaved: () => void
  onCreated: (challenge: ChallengeBody) => void
}) {
  const queryClient = useQueryClient()
  const [challenge, setChallenge] = useState(given)
  const [cover, setCover] = useState<File | null>(null)
  const [coverError, setCoverError] = useState<string>()
  const [uploadError, setUploadError] = useState<string>()
  const coverUrl = useMemo(() => (cover ? URL.createObjectURL(cover) : undefined), [cover])
  useEffect(
    () => () => {
      if (coverUrl) URL.revokeObjectURL(coverUrl)
    },
    [coverUrl],
  )
  const preview = coverUrl ?? challenge?.coverUrl

  const save = useMutation({
    mutationFn: async (v: Values) => {
      const body = {
        title: v.title.trim(),
        description: v.description.trim(),
        setBy: v.setBy.trim(),
        offered: v.offered.trim(),
        ...(v.deadline && { deadline: new Date(`${v.deadline}T23:59:59`).toISOString() }),
        ...(challenge && { slug: challenge.slug, status: challenge.status }),
      }
      setUploadError(undefined)
      const saved = challenge
        ? (await updateChallenge({ path: { challengeId: challenge.id }, body })).data
        : (await createChallenge({ body })).data
      setChallenge(saved)
      if (!challenge) onCreated(saved)
      if (!cover) return saved
      try {
        return (
          await setChallengeCover({
            path: { challengeId: saved.id },
            body: cover,
            headers: { "Content-Type": cover.type },
          })
        ).data
      } catch (error) {
        setUploadError(`Đã lưu đề bài nhưng chưa tải được ảnh bìa. ${messageOf(error)}`)
        throw error
      }
    },
    onSettled: () => {
      void queryClient.invalidateQueries({ queryKey: [{ _id: "listChallenges" }] })
    },
    onSuccess: () => {
      toast.success("Đã lưu đề bài")
      void queryClient.invalidateQueries({ queryKey: [{ _id: "getChallenge" }] })
      onSaved()
    },
  })

  const form = useForm({
    defaultValues: valuesOf(challenge),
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
          name="title"
          validators={{
            onSubmit: ({ value }) =>
              value.trim() === ""
                ? "Nhập tên đề bài."
                : value.trim().length > 200
                  ? "Tên đề bài tối đa 200 ký tự."
                  : undefined,
          }}
        >
          {(field) => (
            <Field data-invalid={field.state.meta.errors.length > 0 || undefined}>
              <FieldLabel htmlFor="challenge-title">Tên đề bài</FieldLabel>
              <Input
                id="challenge-title"
                value={field.state.value}
                onBlur={field.handleBlur}
                onChange={(e) => field.handleChange(e.target.value)}
                aria-invalid={field.state.meta.errors.length > 0 || undefined}
              />
              <FieldError>{field.state.meta.errors[0]}</FieldError>
            </Field>
          )}
        </form.Field>
        <form.Field name="description">
          {(field) => (
            <Field>
              <FieldLabel htmlFor="challenge-description">Mô tả</FieldLabel>
              <Textarea
                id="challenge-description"
                rows={5}
                maxLength={5000}
                placeholder="Đề bài cần giải quyết chuyện gì, cho ai, đo kết quả bằng gì"
                value={field.state.value}
                onBlur={field.handleBlur}
                onChange={(e) => field.handleChange(e.target.value)}
              />
            </Field>
          )}
        </form.Field>
        <form.Field name="setBy">
          {(field) => (
            <Field>
              <FieldLabel htmlFor="challenge-set-by">Người đặt đề</FieldLabel>
              <Input
                id="challenge-set-by"
                maxLength={200}
                placeholder="Ví dụ: Nhóm Vận hành"
                value={field.state.value}
                onBlur={field.handleBlur}
                onChange={(e) => field.handleChange(e.target.value)}
              />
            </Field>
          )}
        </form.Field>
        <form.Field name="offered">
          {(field) => (
            <Field>
              <FieldLabel htmlFor="challenge-offered">Được hỗ trợ</FieldLabel>
              <Textarea
                id="challenge-offered"
                rows={3}
                maxLength={2000}
                placeholder="Ví dụ: dữ liệu thử, giờ tư vấn, ngân sách làm thử"
                value={field.state.value}
                onBlur={field.handleBlur}
                onChange={(e) => field.handleChange(e.target.value)}
              />
            </Field>
          )}
        </form.Field>
        <form.Field name="deadline">
          {(field) => (
            <Field>
              <FieldLabel htmlFor="challenge-deadline">Hạn</FieldLabel>
              <Input
                id="challenge-deadline"
                type="date"
                value={field.state.value}
                onBlur={field.handleBlur}
                onChange={(e) => field.handleChange(e.target.value)}
              />
              <FieldDescription>Nhận ý tưởng đến hết ngày này. Để trống nếu không có hạn.</FieldDescription>
            </Field>
          )}
        </form.Field>
        <Field data-invalid={coverError || uploadError ? true : undefined}>
          <FieldLabel htmlFor="challenge-cover">Ảnh bìa</FieldLabel>
          {preview && (
            <img
              src={preview}
              alt=""
              className="aspect-video w-full rounded-lg object-cover ring-1 ring-foreground/10"
            />
          )}
          <Input
            id="challenge-cover"
            type="file"
            accept={coverTypes.join(",")}
            onChange={(e) => {
              const file = e.target.files?.[0] ?? null
              setCoverError(undefined)
              setUploadError(undefined)
              if (file && !coverTypes.includes(file.type)) return setCoverError("Ảnh bìa là JPEG, PNG hoặc WebP.")
              if (file && file.size > maxCoverBytes) return setCoverError("Ảnh bìa tối đa 5 MB.")
              setCover(file)
            }}
          />
          <FieldDescription>JPEG, PNG hoặc WebP, tối đa 5 MB. Ảnh ngang 16:9 hiện đẹp nhất.</FieldDescription>
          <FieldError>{coverError ?? uploadError}</FieldError>
        </Field>
        {save.isError && !uploadError && <FieldError>{messageOf(save.error)}</FieldError>}
      </FieldGroup>
      <Button type="submit" disabled={save.isPending || !!coverError}>
        Lưu đề bài
      </Button>
    </form>
  )
}
