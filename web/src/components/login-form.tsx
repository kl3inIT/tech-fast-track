// Changed from shadcn: login-03's form became the email-code sign-in (email, then the six digits with input-otp, then
// the profile once, after a first sign-in, and skippable); the Apple and Google buttons, the password field and the
// sign-up link are gone and the words are the owner's Vietnamese. The card carries Quackback's raised shadow
// (apps/web/src/globals.css:131 @6ca7a1f, AGPL-3.0) and the steps cross-fade in Quackback's 0.15 s easeOut
// (apps/web/src/components/public/similar-posts-card.tsx:52-58). The code slots fill the form's width, centred and big
// enough to read, as shadcn's otp-03 block (base-nova, apps/v4/public/r/styles/base-nova/otp-03.json @b9f62a8).
import { useForm } from "@tanstack/react-form"
import { useMutation, useQueryClient } from "@tanstack/react-query"
import { cn } from "cn"
import { AnimatePresence, motion } from "framer-motion"
import { REGEXP_ONLY_DIGITS } from "input-otp"
import { useState } from "react"
import { toast } from "sonner"

import { messageOf, problemOf } from "@/api/client"
import { requestSignInCode, signIn, type AccountBody } from "@/api/generated"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { InputOTP, InputOTPGroup, InputOTPSlot } from "@/components/ui/input-otp"
import { ProfileForm } from "@/features/auth/profile-form"
import { markProfileAsked, meQuery, profileStepDue } from "@/features/auth/session"

type Step =
  | { kind: "email" }
  | { kind: "code"; email: string; challengeId?: string; issued: boolean }
  | { kind: "profile"; account: AccountBody }

export function LoginForm({
  className,
  onSignedIn,
  ...props
}: React.ComponentProps<"div"> & { onSignedIn: () => void }) {
  const [step, setStep] = useState<Step>({ kind: "email" })

  return (
    <div className={cn("flex flex-col gap-6", className)} {...props}>
      <Card className="shadow-raise">
        <AnimatePresence mode="wait" initial={false}>
          <motion.div
            key={step.kind}
            initial={{ opacity: 0, y: 4 }}
            animate={{ opacity: 1, y: 0 }}
            exit={{ opacity: 0, y: -4 }}
            transition={{ duration: 0.15, ease: "easeOut" }}
            className="flex flex-col gap-(--card-spacing)"
          >
            {step.kind === "email" && (
              <EmailStep
                onSent={(email, challengeId) => setStep({ kind: "code", email, challengeId, issued: false })}
                onNoEmail={(email) => setStep({ kind: "code", email, issued: true })}
              />
            )}
            {step.kind === "code" && (
              <CodeStep
                step={step}
                onBack={() => setStep({ kind: "email" })}
                onResent={(challengeId) => setStep({ ...step, challengeId, issued: false })}
                onSignedIn={(account) => {
                  if (!profileStepDue(account)) return onSignedIn()
                  markProfileAsked(account)
                  setStep({ kind: "profile", account })
                }}
              />
            )}
            {step.kind === "profile" && (
              <>
                <CardHeader className="text-center">
                  <CardTitle className="text-xl text-balance">Giới thiệu bạn một chút</CardTitle>
                  <CardDescription>
                    Tên và nhóm hiện cạnh ý tưởng bạn đăng. Bạn sửa được sau trong menu tài khoản.
                  </CardDescription>
                </CardHeader>
                <CardContent>
                  <ProfileForm account={step.account} submitLabel="Bắt đầu" onSaved={onSignedIn} onSkip={onSignedIn} />
                </CardContent>
              </>
            )}
          </motion.div>
        </AnimatePresence>
      </Card>
    </div>
  )
}

function EmailStep({
  onSent,
  onNoEmail,
}: {
  onSent: (email: string, challengeId: string) => void
  onNoEmail: (email: string) => void
}) {
  const send = useMutation({
    mutationFn: async (email: string) => (await requestSignInCode({ body: { email } })).data,
  })

  const form = useForm({
    defaultValues: { email: "" },
    onSubmit: async ({ value }) => {
      const email = value.email.trim()
      try {
        const sent = await send.mutateAsync(email)
        onSent(email, sent.challengeId)
      } catch (error) {
        // Before email is configured an operator issues the code (`fasttrack auth issue-code`).
        if (problemOf(error).code === "NOTIFICATION_EMAIL_NOT_CONFIGURED") onNoEmail(email)
      }
    },
  })

  return (
    <>
      <CardHeader className="text-center">
        <CardTitle className="text-xl text-balance">Đăng nhập</CardTitle>
        <CardDescription>
          Đăng nhập không bắt buộc. Đăng nhập để đăng bằng tên thật, tham gia ý tưởng và xin perk.
        </CardDescription>
      </CardHeader>
      <CardContent>
        <form
          noValidate
          onSubmit={(event) => {
            event.preventDefault()
            void form.handleSubmit()
          }}
        >
          <FieldGroup>
            <form.Field
              name="email"
              validators={{
                onSubmit: ({ value }) =>
                  /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value.trim())
                    ? undefined
                    : "Nhập một địa chỉ email, ví dụ ten@example.com.",
              }}
            >
              {(field) => (
                <Field data-invalid={field.state.meta.errors.length > 0 || undefined}>
                  <FieldLabel htmlFor="email">Email của bạn</FieldLabel>
                  <Input
                    id="email"
                    type="email"
                    autoComplete="email"
                    placeholder="ten@example.com"
                    value={field.state.value}
                    onBlur={field.handleBlur}
                    onChange={(e) => field.handleChange(e.target.value)}
                    aria-invalid={field.state.meta.errors.length > 0 || undefined}
                  />
                  <FieldError>{field.state.meta.errors[0]}</FieldError>
                </Field>
              )}
            </form.Field>
            {send.isError && problemOf(send.error).code !== "NOTIFICATION_EMAIL_NOT_CONFIGURED" && (
              <FieldError>{messageOf(send.error)}</FieldError>
            )}
            <Field>
              <Button type="submit" disabled={send.isPending}>
                Gửi mã
              </Button>
            </Field>
          </FieldGroup>
        </form>
      </CardContent>
    </>
  )
}

function CodeStep({
  step,
  onBack,
  onResent,
  onSignedIn,
}: {
  step: Extract<Step, { kind: "code" }>
  onBack: () => void
  onResent: (challengeId: string) => void
  onSignedIn: (account: AccountBody) => void
}) {
  const queryClient = useQueryClient()
  const [code, setCode] = useState("")

  const resend = useMutation({
    mutationFn: async () => (await requestSignInCode({ body: { email: step.email } })).data,
    onSuccess: (sent) => {
      setCode("")
      verify.reset()
      onResent(sent.challengeId)
      toast.success("Đã gửi mã mới")
    },
  })

  const verify = useMutation({
    mutationFn: async (digits: string) =>
      (
        await signIn({
          body: step.challengeId
            ? { challengeId: step.challengeId, code: digits, session: "cookie" }
            : { email: step.email, code: digits, session: "cookie" },
        })
      ).data,
    onSuccess: (session) => {
      // Signing in merges this browser's guest votes into the account, so what was cached as the guest is stale.
      queryClient.clear()
      queryClient.setQueryData(meQuery.queryKey, session.account)
      onSignedIn(session.account)
    },
  })

  const submit = (digits: string) => {
    if (digits.length === 6 && !verify.isPending) verify.mutate(digits)
  }

  return (
    <>
      <CardHeader className="text-center">
        <CardTitle className="text-xl text-balance">Nhập mã đăng nhập</CardTitle>
        <CardDescription>
          {step.issued ? (
            <>Chưa gửi được email lúc này. Nhập mã 6 số quản trị viên đưa cho {step.email}.</>
          ) : (
            <>Mã gồm 6 số đã gửi tới {step.email}. Mã có hiệu lực 10 phút.</>
          )}
        </CardDescription>
      </CardHeader>
      <CardContent>
        <form
          noValidate
          onSubmit={(event) => {
            event.preventDefault()
            submit(code)
          }}
        >
          <FieldGroup>
            <Field data-invalid={verify.isError || undefined} className="items-center">
              <FieldLabel htmlFor="code" className="sr-only">
                Mã đăng nhập
              </FieldLabel>
              <InputOTP
                containerClassName="w-full justify-center tabular-nums"
                id="code"
                maxLength={6}
                pattern={REGEXP_ONLY_DIGITS}
                value={code}
                onChange={(value) => {
                  setCode(value)
                  // The sixth digit sends the code; a new mutate replaces the earlier error.
                  if (value.length === 6) submit(value)
                  else if (verify.isError) verify.reset()
                }}
                aria-invalid={verify.isError || undefined}
              >
                <InputOTPGroup className="w-full gap-2.5 *:data-[slot=input-otp-slot]:h-12 *:data-[slot=input-otp-slot]:flex-1 *:data-[slot=input-otp-slot]:rounded-md *:data-[slot=input-otp-slot]:border *:data-[slot=input-otp-slot]:text-xl">
                  <InputOTPSlot index={0} />
                  <InputOTPSlot index={1} />
                  <InputOTPSlot index={2} />
                  <InputOTPSlot index={3} />
                  <InputOTPSlot index={4} />
                  <InputOTPSlot index={5} />
                </InputOTPGroup>
              </InputOTP>
              {verify.isError && <FieldError className="text-center">{messageOf(verify.error)}</FieldError>}
              {resend.isError && <FieldError className="text-center">{messageOf(resend.error)}</FieldError>}
            </Field>
            <Field>
              <Button type="submit" disabled={code.length !== 6 || verify.isPending}>
                Đăng nhập
              </Button>
              <FieldDescription className="flex justify-center gap-4">
                {!step.issued && (
                  <button
                    type="button"
                    className="underline underline-offset-4"
                    disabled={resend.isPending}
                    onClick={() => resend.mutate()}
                  >
                    Gửi lại mã
                  </button>
                )}
                <button type="button" className="underline underline-offset-4" onClick={onBack}>
                  Đổi email
                </button>
              </FieldDescription>
            </Field>
          </FieldGroup>
        </form>
      </CardContent>
    </>
  )
}
