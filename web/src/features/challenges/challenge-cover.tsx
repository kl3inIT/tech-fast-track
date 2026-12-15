import { FlagIcon } from "lucide-react"
import type { ReactNode } from "react"

import type { ChallengeBody } from "@/api/generated"
import { AspectRatio } from "@/components/ui/aspect-ratio"
import { cn } from "@/lib/utils"

// A challenge's cover: the image cropped to the ratio with object-cover, or a quiet muted panel with the flag, and a
// soft scrim under the title so white text reads on any image (the owner's polish list; the cover-first card is
// Contra's challenge cards, Mobbin screen fa21806d).
export function ChallengeCover({
  challenge,
  ratio,
  className,
  children,
}: {
  challenge: ChallengeBody
  ratio: number
  className?: string
  children?: ReactNode
}) {
  return (
    <AspectRatio ratio={ratio} className={cn("overflow-hidden bg-muted", className)}>
      {challenge.coverUrl ? (
        <img src={challenge.coverUrl} alt="" className="absolute inset-0 size-full object-cover" loading="lazy" />
      ) : (
        <div className="absolute inset-0 flex items-start justify-end p-4 text-muted-foreground">
          <FlagIcon className="size-5" aria-hidden />
        </div>
      )}
      {children && (
        <div className="absolute inset-x-0 bottom-0 bg-linear-to-t from-black/75 via-black/35 to-transparent p-4 pt-12 text-white">
          {children}
        </div>
      )}
    </AspectRatio>
  )
}
