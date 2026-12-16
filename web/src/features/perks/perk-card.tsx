import { Link } from "@tanstack/react-router"
import { CheckIcon, ClockIcon, XIcon } from "lucide-react"

import type { PerkBody, PerkRequestBody } from "@/api/generated"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardFooter } from "@/components/ui/card"
import { Skeleton } from "@/components/ui/skeleton"
import { cn } from "@/lib/utils"

import { requestStatusLabel, requestStatusLabels } from "./meta"
import { PerkLogo } from "./perk-logo"

// A perk in the grid, laid out as the prototype's perk card (docs/prototype.html:163-168, 463-490): logo, name, the
// offer in large type, one line of description, the category, then the action. The whole card links to the perk's
// page by its name's link stretched over it, the action staying above, as the idea card does (Quackback
// globals.css:572-599, `.post-card__link` in index.css). The hover is Upvora's post card
// (public/pages/Home/components/PostsContainer.scss:124-145 @cf85aef, AGPL-3.0), as the challenge card has it.
export function PerkCard({
  perk,
  request,
  onOpen,
}: {
  perk: PerkBody
  request?: PerkRequestBody
  onOpen: (perk: PerkBody) => void
}) {
  return (
    <Card
      data-testid="perk-card"
      className="post-card group/perk relative h-full gap-0 transition-[box-shadow,transform] duration-160 ease-out hover:-translate-y-px hover:shadow-[0_14px_34px_-22px_rgba(0,0,0,.35)] hover:ring-brand/40 motion-reduce:transition-none motion-reduce:hover:translate-y-0"
    >
      <CardContent className="flex flex-1 flex-col gap-3">
        <div className="flex items-start justify-between gap-3">
          <PerkLogo perk={perk} />
          <div className="flex flex-wrap justify-end gap-1">
            {perk.status === "coming_soon" && <Badge variant="outline">Sắp có</Badge>}
            {perk.category && <Badge variant="secondary">{perk.category}</Badge>}
          </div>
        </div>
        <div className="flex flex-col gap-1">
          <h2 className="line-clamp-1 font-medium transition-colors group-hover/perk:text-brand-ink">
            <Link to="/perks/$perkId" params={{ perkId: perk.id }} className="post-card__link">
              {perk.name}
            </Link>
          </h2>
          {perk.offer && (
            <p className="font-heading text-lg leading-snug font-semibold tracking-tight text-balance">{perk.offer}</p>
          )}
          {perk.description && <p className="line-clamp-1 text-muted-foreground">{perk.description}</p>}
        </div>
      </CardContent>
      <CardFooter className="mt-4 border-t py-3">
        <PerkAction perk={perk} request={request} onOpen={onOpen} className="w-full" />
      </CardFooter>
    </Card>
  )
}

const statusIcons = { pending: ClockIcon, approved: CheckIcon, declined: XIcon } as const

export const statusText: Record<PerkRequestBody["status"], string> = {
  pending: "text-warning-foreground",
  approved: "text-success-foreground",
  declined: "text-muted-foreground",
}

// "Xin perk", or the state of the caller's latest request for the perk; either opens the perk's dialog. An approved
// perk is granted, so it is not asked for again; a declined one is, with "Xin lại". The `xl` size matches the owner's
// earlier perk module (web/src/components/actions/button.tsx:20) without altering shadcn's Button.
export function PerkAction({
  perk,
  request,
  onOpen,
  size = "default",
  className,
}: {
  perk: PerkBody
  request?: PerkRequestBody
  onOpen: (perk: PerkBody) => void
  size?: "default" | "xl"
  className?: string
}) {
  const sizeClass = size === "xl" ? "h-11 rounded-xl px-6 text-sm" : "h-10 sm:h-8"
  const locked = perk.status === "coming_soon" && !perk.preregister
  if (!request) {
    if (locked)
      return (
        <Button variant="outline" disabled className={cn(sizeClass, className)}>
          Sắp mở
        </Button>
      )
    return (
      <Button className={cn(sizeClass, className)} onClick={() => onOpen(perk)}>
        {perk.status === "coming_soon" ? "Đăng ký trước" : "Xin perk"}
      </Button>
    )
  }
  const Icon = statusIcons[request.status]
  if (request.status === "declined")
    return (
      <div className={cn("flex items-center justify-between gap-3", className)}>
        <span className={cn("inline-flex items-center gap-1.5", statusText.declined)}>
          <Icon className="size-4" />
          {requestStatusLabels.declined}
        </span>
        {locked ? (
          <Button variant="outline" disabled className={sizeClass}>
            Sắp mở
          </Button>
        ) : (
          <Button className={sizeClass} onClick={() => onOpen(perk)}>
            {perk.status === "coming_soon" ? "Đăng ký trước" : "Xin lại"}
          </Button>
        )}
      </div>
    )
  return (
    <Button
      variant="outline"
      className={cn(sizeClass, statusText[request.status], className)}
      onClick={() => onOpen(perk)}
    >
      <Icon data-icon="inline-start" />
      {requestStatusLabel(request)}
    </Button>
  )
}

export function PerkCardSkeleton() {
  return (
    <Card className="gap-0">
      <CardContent className="flex flex-col gap-3">
        <Skeleton className="size-11 rounded-[10px]" />
        <Skeleton className="h-4 w-32" />
        <Skeleton className="h-6 w-44" />
        <Skeleton className="h-4 w-full" />
      </CardContent>
      <CardFooter className="mt-4 border-t py-3">
        <Skeleton className="h-8 w-full" />
      </CardFooter>
    </Card>
  )
}
