import { createFileRoute, Link, useNavigate } from "@tanstack/react-router"

import { LoginForm } from "@/components/login-form"
import { Logo } from "@/features/shell/logo"

type Search = { redirect?: string; reason?: "perk" | "submit" }

// Why an action sent the person here, said above the form; the key, not the words, travels in the URL.
const reasons = { perk: "Đăng nhập để xin perk", submit: "Đăng nhập để đề xuất perk" } as const

// The page of shadcn's login-03 block (apps/v4/registry/bases/base/blocks/login-03/page.tsx:8-23 @e6e247e, MIT):
// the form centred under the product's mark. Changed: the page keeps the plain background, the mark is the logo with
// nothing behind it and a line under the name says what the product is.
export const Route = createFileRoute("/sign-in")({
  validateSearch: (search: Record<string, unknown>): Search => ({
    redirect:
      typeof search.redirect === "string" && search.redirect.startsWith("/") && !search.redirect.startsWith("//")
        ? search.redirect
        : undefined,
    reason: search.reason === "perk" || search.reason === "submit" ? search.reason : undefined,
  }),
  component: SignInPage,
})

function SignInPage() {
  const { redirect, reason } = Route.useSearch()
  const navigate = useNavigate()

  return (
    <div className="flex min-h-svh flex-col items-center justify-center gap-6 p-6 md:p-10">
      <div className="flex w-full max-w-sm flex-col gap-6">
        <Link to="/" className="flex flex-col items-center gap-3 self-center rounded-lg text-center">
          <Logo className="size-12" />
          <span className="flex flex-col gap-1">
            <span className="font-heading text-lg font-semibold tracking-tight">Technology Fast Track</span>
            <span className="text-sm text-balance text-muted-foreground">
              Ý tưởng công nghệ của bạn, làm thử nhanh hơn.
            </span>
          </span>
        </Link>
        {reason && (
          <output className="rounded-md bg-muted/60 px-3 py-2 text-center text-sm font-medium">
            {reasons[reason]}
          </output>
        )}
        <LoginForm onSignedIn={() => void navigate({ to: redirect ?? "/" })} />
      </div>
    </div>
  )
}
