import { Link } from "@tanstack/react-router"

import type { PerkBody, PerkRequestBody } from "@/api/generated"
import { Card, CardContent } from "@/components/ui/card"

import { PerkAction } from "./perk-card"
import { PerkLogo } from "./perk-logo"
import { PerkSteps } from "./perk-steps"

// The featured perk: the prototype's two-column banner (docs/prototype.html:172-173, .feat) as a plain bordered card
// with its logo, without the prototype's coloured gradient (owner, 2026-12-15). The eyebrow is small uppercase text
// in the brand colour, as Upvora's (public/pages/Home/components/ShareFeedback.scss:39-47 @cf85aef, AGPL-3.0).
export function FeaturedPerk({
  perk,
  request,
  onOpen,
}: {
  perk: PerkBody
  request?: PerkRequestBody
  onOpen: (perk: PerkBody) => void
}) {
  return (
    <Card data-testid="featured-perk" className="post-card relative">
      <CardContent className="grid gap-6 md:grid-cols-[1.2fr_1fr]">
        <div className="flex flex-col items-start gap-3">
          <span className="text-xs font-semibold tracking-wider text-brand-ink uppercase">Nổi bật</span>
          <div className="flex items-center gap-3">
            <PerkLogo perk={perk} size="lg" />
            <div className="flex min-w-0 flex-col">
              <h2 className="font-medium">
                <Link to="/perks/$perkId" params={{ perkId: perk.id }} className="post-card__link">
                  {perk.name}
                </Link>
              </h2>
              {perk.category && <span className="text-xs text-muted-foreground">{perk.category}</span>}
            </div>
          </div>
          {perk.offer && (
            <p className="font-heading text-2xl leading-tight font-semibold tracking-tight text-balance">
              {perk.offer}
            </p>
          )}
          {perk.description && <p className="text-muted-foreground">{perk.description}</p>}
          <PerkAction perk={perk} request={request} onOpen={onOpen} className="mt-1 w-full sm:w-auto" />
        </div>
        {(perk.steps ?? []).length > 0 && (
          <div className="flex flex-col gap-2 md:border-l md:pl-6">
            <h3 className="font-medium">Cách nhận</h3>
            <PerkSteps steps={perk.steps ?? []} />
          </div>
        )}
      </CardContent>
    </Card>
  )
}
