import { createElement } from "react"

import type { PerkBody } from "@/api/generated"
import { cn } from "@/lib/utils"

import { categoryIcon } from "./meta"

// A perk's mark: the uploaded logo on the card's own neutral surface, or the category's lucide icon on the same
// surface, never on a coloured tile (owner, 2026-12-15). The square with a hairline ring is the size and radius of the
// prototype's .plogo (docs/prototype.html:166, 44px at 10px).
export function PerkLogo({
  perk,
  size = "md",
  className,
}: {
  perk: Pick<PerkBody, "name" | "category" | "logoUrl">
  size?: "md" | "lg"
  className?: string
}) {
  return (
    <span
      className={cn(
        "grid shrink-0 place-items-center overflow-hidden rounded-[10px] bg-background ring-1 ring-foreground/10",
        size === "lg" ? "size-14" : "size-11",
        className,
      )}
    >
      {perk.logoUrl ? (
        <img src={perk.logoUrl} alt="" className="size-full object-contain p-1.5" />
      ) : (
        <CategoryIcon category={perk.category} />
      )}
    </span>
  )
}

function CategoryIcon({ category }: { category: string }) {
  return createElement(categoryIcon(category), { className: "size-5 text-muted-foreground", "aria-hidden": true })
}
