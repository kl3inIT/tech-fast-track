import type { AuthorBody } from "@/api/generated"
import { Avatar, AvatarFallback } from "@/components/ui/avatar"
import { Badge } from "@/components/ui/badge"
import { avatarToneFor, initialsFor } from "@/features/auth/session"
import { cn } from "@/lib/utils"

import { authorLabel, splitNickname } from "./meta"

// A member shows coloured initials, as the account menu does (second-bite DESIGN.md:350); an animal nickname shows
// its emoji in a tinted circle (owner, 2026-12-15), and a guest's chosen text name shows initials in the same circle.
export function AuthorAvatar({
  author,
  size = "default",
  className,
}: {
  author: AuthorBody
  size?: "sm" | "default"
  className?: string
}) {
  const name = authorLabel(author)
  if (author.kind === "nickname") {
    const { emoji } = splitNickname(name)
    return (
      <Avatar size={size} className={className}>
        <AvatarFallback className="bg-accent leading-none">{emoji || initialsFor(name)}</AvatarFallback>
      </Avatar>
    )
  }
  return (
    <Avatar size={size} className={className}>
      <AvatarFallback className={cn("font-semibold", avatarToneFor(name))}>{initialsFor(name)}</AvatarFallback>
    </Avatar>
  )
}

export function AuthorName({ author, className }: { author: AuthorBody; className?: string }) {
  const name = authorLabel(author)
  const shown = author.kind === "nickname" ? splitNickname(name).rest || name : name
  return (
    <span className="inline-flex min-w-0 items-center gap-1.5">
      <span className={className}>
        {shown}
        {author.kind === "member" && author.team && (
          <span className="font-normal text-muted-foreground"> · {author.team}</span>
        )}
      </span>
      {author.kind === "nickname" && (
        <Badge variant="outline" className="h-4.5 px-1.5 text-[11px] font-normal text-muted-foreground">
          Khách
        </Badge>
      )}
    </span>
  )
}
