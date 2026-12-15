import { createFileRoute, Outlet } from "@tanstack/react-router"

import { SiteHeader } from "@/features/shell/site-header"

// The pages everyone reads, under the portal's top bar.
export const Route = createFileRoute("/_portal")({
  component: () => (
    <div className="min-h-svh bg-muted/30">
      <SiteHeader />
      <main className="mx-auto w-full max-w-6xl px-4 py-8 sm:px-6">
        <Outlet />
      </main>
    </div>
  ),
})
