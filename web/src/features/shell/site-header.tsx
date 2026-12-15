// Learned from Quackback apps/web/src/components/public/portal-header.tsx @6ca7a1f (AGPL-3.0), rebuilt with shadcn.
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { Link, useNavigate, useRouterState } from "@tanstack/react-router"
import { FlagIcon, GiftIcon, LightbulbIcon, LogOutIcon, ShieldCheckIcon, UserRoundPenIcon } from "lucide-react"
import { useState } from "react"
import { toast } from "sonner"

import { messageOf } from "@/api/client"
import { signOut } from "@/api/generated"
import { Avatar, AvatarFallback } from "@/components/ui/avatar"
import { Button } from "@/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import {
  NavigationMenu,
  NavigationMenuItem,
  NavigationMenuLink,
  NavigationMenuList,
} from "@/components/ui/navigation-menu"
import { ProfileDialog } from "@/features/auth/profile-dialog"
import { avatarToneOf, displayNameOf, initialsOf, meQuery, useMe } from "@/features/auth/session"
import { siteSettingsQuery } from "@/features/ideas/queries"
import { Logo } from "@/features/shell/logo"

const tabs = [
  { to: "/", label: "Ý tưởng", icon: LightbulbIcon, exact: true },
  { to: "/challenges", label: "Đề bài", icon: FlagIcon, exact: false },
  { to: "/perks", label: "Perk", icon: GiftIcon, exact: false },
] as const

// The glass of the bar is Upvora's sticky header (public/components/Header.scss:3-11 @cf85aef, AGPL-3.0).
// The portal's top bar, learned from Quackback's components/public/portal-header.tsx: one sticky row with the logo,
// the tabs beside it and the account controls at the end; on a phone the tabs take a row of their own below.
// The active tab takes the brand (owner, 2026-12-15). The name is the site settings' product name, as Quackback's header
// shows the workspace's (portal-header.tsx:106-108).
export function SiteHeader() {
  const pathname = useRouterState({ select: (s) => s.location.pathname })
  const settings = useQuery(siteSettingsQuery)

  return (
    <header className="sticky top-0 z-40 w-full border-b border-border bg-card/78 py-2 backdrop-blur-[14px] backdrop-saturate-[1.2]">
      <div className="mx-auto w-full max-w-6xl px-4 sm:px-6">
        <div className="flex flex-wrap items-center gap-x-4 md:flex-nowrap">
          <Link to="/" className="flex h-12 shrink-0 items-center gap-2">
            <Logo />
            <span className="hidden font-heading font-semibold sm:block">
              {settings.data?.productName ?? "Technology Fast Track"}
            </span>
          </Link>
          <div className="order-last -mx-1 mt-1 basis-full overflow-x-auto px-1 md:order-none md:mt-0 md:min-w-0 md:flex-1 md:basis-auto">
            <NavigationMenu aria-label="Điều hướng chính">
              <NavigationMenuList>
                {tabs.map((tab) => {
                  const active = tab.exact
                    ? pathname === tab.to || pathname.startsWith("/ideas/")
                    : pathname.startsWith(tab.to)
                  return (
                    <NavigationMenuItem key={tab.to}>
                      <NavigationMenuLink
                        active={active}
                        className="font-medium text-muted-foreground hover:text-foreground data-active:text-brand-ink"
                        render={<Link to={tab.to} />}
                      >
                        <tab.icon />
                        {tab.label}
                      </NavigationMenuLink>
                    </NavigationMenuItem>
                  )
                })}
              </NavigationMenuList>
            </NavigationMenu>
          </div>
          <div className="ms-auto shrink-0 md:ms-0">
            <AccountControls />
          </div>
        </div>
      </div>
    </header>
  )
}

function AccountControls() {
  const me = useMe()
  const here = useRouterState({ select: (s) => s.location.href })
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const [profileOpen, setProfileOpen] = useState(false)

  const leave = useMutation({
    mutationFn: () => signOut(),
    onSuccess: () => {
      // Signing out drops the account's cached votes and viewer-scoped data (Quackback portal-header.tsx:229-232).
      queryClient.clear()
      queryClient.setQueryData(meQuery.queryKey, null)
      void navigate({ to: "/" })
    },
    onError: (error) => toast.error(messageOf(error)),
  })

  if (me.isPending) return <div className="size-9" />

  const account = me.data
  if (!account) {
    return (
      <Button size="sm" render={<Link to="/sign-in" search={{ redirect: here }} />} nativeButton={false}>
        Đăng nhập
      </Button>
    )
  }

  const isAdmin = account.role === "admin"

  return (
    <div className="flex items-center gap-2">
      {isAdmin && (
        <Button
          variant="outline"
          size="sm"
          className="hidden sm:inline-flex"
          render={<Link to="/admin" />}
          nativeButton={false}
        >
          <ShieldCheckIcon />
          Quản trị
        </Button>
      )}
      <DropdownMenu>
        <DropdownMenuTrigger
          render={<Button variant="ghost" size="icon" className="rounded-full" aria-label="Mở menu tài khoản" />}
        >
          <Avatar>
            <AvatarFallback className={avatarToneOf(account)}>{initialsOf(account)}</AvatarFallback>
          </Avatar>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" className="w-56">
          <DropdownMenuGroup>
            <DropdownMenuLabel>
              <div className="flex flex-col gap-0.5">
                <span className="truncate text-sm font-medium text-foreground">{displayNameOf(account)}</span>
                <span className="truncate text-xs">{account.team || account.email}</span>
              </div>
            </DropdownMenuLabel>
          </DropdownMenuGroup>
          <DropdownMenuSeparator />
          <DropdownMenuGroup>
            {isAdmin && (
              <DropdownMenuItem render={<Link to="/admin" />}>
                <ShieldCheckIcon />
                Quản trị
              </DropdownMenuItem>
            )}
            <DropdownMenuItem onClick={() => setProfileOpen(true)}>
              <UserRoundPenIcon />
              Hồ sơ của tôi
            </DropdownMenuItem>
          </DropdownMenuGroup>
          <DropdownMenuSeparator />
          <DropdownMenuItem onClick={() => leave.mutate()} disabled={leave.isPending}>
            <LogOutIcon />
            Đăng xuất
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
      <ProfileDialog account={account} open={profileOpen} onOpenChange={setProfileOpen} />
    </div>
  )
}
