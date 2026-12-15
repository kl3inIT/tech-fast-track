import { createRootRouteWithContext, Outlet } from "@tanstack/react-router"

import type { RouterContext } from "@/router"

export const Route = createRootRouteWithContext<RouterContext>()({
  component: Outlet,
  notFoundComponent: () => (
    <main className="flex min-h-svh items-center justify-center p-6 text-muted-foreground">
      Không tìm thấy trang này.
    </main>
  ),
})
