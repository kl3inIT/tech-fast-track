// Changed from shadcn: sidebar-07's sample data, team switcher and projects are gone; the header names the product,
// the menu lists the admin pages in the owner's words and the footer is the signed-in account.
import * as React from "react"
import { Link } from "@tanstack/react-router"
import { ZapIcon } from "lucide-react"

import type { AccountBody } from "@/api/generated"
import { NavMain } from "@/components/nav-main"
import { adminPages } from "@/features/admin/pages"
import { NavUser } from "@/components/nav-user"
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarRail,
} from "@/components/ui/sidebar"

export function AppSidebar({ account, ...props }: React.ComponentProps<typeof Sidebar> & { account: AccountBody }) {
  return (
    <Sidebar collapsible="icon" {...props}>
      <SidebarHeader>
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton size="lg" render={<Link to="/" />}>
              <div className="flex aspect-square size-8 items-center justify-center rounded-lg bg-sidebar-primary text-sidebar-primary-foreground">
                <ZapIcon className="size-4" />
              </div>
              <div className="grid flex-1 text-left text-sm leading-tight">
                <span className="truncate font-medium">Technology Fast Track</span>
                <span className="truncate text-xs">Quản trị</span>
              </div>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarHeader>
      <SidebarContent>
        <NavMain items={adminPages} />
      </SidebarContent>
      <SidebarFooter>
        <NavUser account={account} />
      </SidebarFooter>
      <SidebarRail />
    </Sidebar>
  )
}
