import type { AuthorBody } from "@/api/generated"
import { Avatar, AvatarFallback } from "@/components/ui/avatar"
import { avatarToneFor, initialsFor } from "@/features/auth/session"
import { cn } from "@/lib/utils"

import { authorLabel, splitNickname } from "./meta"

// A member shows coloured initials, as the account menu does (second-bite DESIGN.md:350); an animal nickname shows
// its emoji in a tinted circle (owner, 2026-12-15).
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
        <AvatarFallback className="bg-accent leading-none">{emoji || "?"}</AvatarFallback>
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
    <span className={className}>
      {shown}
      {author.kind === "member" && author.team && (
        <span className="font-normal text-muted-foreground"> · {author.team}</span>
      )}
    </span>
  )
}
