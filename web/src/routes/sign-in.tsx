import { createFileRoute, Link, useNavigate } from "@tanstack/react-router"
import { ZapIcon } from "lucide-react"

import { LoginForm } from "@/components/login-form"

type Search = { redirect?: string }

// The page of shadcn's login-03 block: the form centered on a muted background under the product's name.
export const Route = createFileRoute("/sign-in")({
  validateSearch: (search: Record<string, unknown>): Search => ({
    redirect:
      typeof search.redirect === "string" && search.redirect.startsWith("/") && !search.redirect.startsWith("//")
        ? search.redirect
        : undefined,
  }),
  component: SignInPage,
})

function SignInPage() {
  const { redirect } = Route.useSearch()
  const navigate = useNavigate()

  return (
    <div className="flex min-h-svh flex-col items-center justify-center gap-6 bg-muted p-6 md:p-10">
      <div className="flex w-full max-w-sm flex-col gap-6">
        <Link to="/" className="flex items-center gap-2 self-center font-medium">
          <div className="flex size-6 items-center justify-center rounded-md bg-primary text-primary-foreground">
            <ZapIcon className="size-4" />
          </div>
          Technology Fast Track
        </Link>
        <LoginForm onSignedIn={() => void navigate({ to: redirect ?? "/" })} />
      </div>
    </div>
  )
}
