import type { ReactNode } from "react"

import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/ui/empty"

// What a page shows until its feature is built: shadcn's empty state with one icon and the page's own words, on a card
// edged and raised as the sign-in card is.
export function Placeholder({ icon, title, description }: { icon: ReactNode; title: string; description?: string }) {
  return (
    <Empty className="bg-card shadow-raise ring-1 ring-foreground/10">
      <EmptyHeader>
        <EmptyMedia className="text-muted-foreground [&_svg:not([class*='size-'])]:size-8">{icon}</EmptyMedia>
        <EmptyTitle>{title}</EmptyTitle>
        {description && <EmptyDescription>{description}</EmptyDescription>}
      </EmptyHeader>
    </Empty>
  )
}
