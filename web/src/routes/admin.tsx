import { createFileRoute, Outlet, redirect, useRouterState } from "@tanstack/react-router"

import { AppSidebar } from "@/components/app-sidebar"
import { Separator } from "@/components/ui/separator"
import { SidebarInset, SidebarProvider, SidebarTrigger } from "@/components/ui/sidebar"
import { adminPages } from "@/features/admin/pages"
import { meQuery } from "@/features/auth/session"

// The admin shell is shadcn's sidebar-07 page. Only an admin enters: a guest signs in first, a member goes home.
export const Route = createFileRoute("/admin")({
  beforeLoad: async ({ context, location }) => {
    const me = await context.queryClient.ensureQueryData(meQuery)
    if (!me) throw redirect({ to: "/sign-in", search: { redirect: location.href } })
    if (me.role !== "admin") throw redirect({ to: "/" })
    return { me }
  },
  component: AdminLayout,
})

function AdminLayout() {
  const { me } = Route.useRouteContext()
  const pathname = useRouterState({ select: (s) => s.location.pathname })
  const page = adminPages.find((p) => pathname.startsWith(p.url))

  return (
    <SidebarProvider>
      <AppSidebar account={me} />
      <SidebarInset>
        <header className="flex h-16 shrink-0 items-center gap-2 transition-[width,height] ease-linear group-has-data-[collapsible=icon]/sidebar-wrapper:h-12">
          <div className="flex items-center gap-2 px-4">
            <SidebarTrigger className="-ml-1" />
            <Separator orientation="vertical" className="mr-2 data-vertical:h-4 data-vertical:self-auto" />
            <span className="text-sm font-medium">{page?.title ?? "Quản trị"}</span>
          </div>
        </header>
        <div className="flex flex-1 flex-col gap-4 p-4 pt-0">
          <Outlet />
        </div>
      </SidebarInset>
    </SidebarProvider>
  )
}
