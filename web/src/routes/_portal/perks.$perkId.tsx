import { useQuery } from "@tanstack/react-query"
import { createFileRoute, Link, useNavigate } from "@tanstack/react-router"
import { ArrowLeftIcon, ArrowUpRightIcon, GiftIcon, ListOrderedIcon, ScrollTextIcon, TicketIcon } from "lucide-react"

import { problemOf } from "@/api/client"
import type { PerkBody, PerkRequestBody } from "@/api/generated"
import { getPerkOptions } from "@/api/generated/@tanstack/react-query.gen"
import { Badge } from "@/components/ui/badge"
import { Empty, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/ui/empty"
import { Skeleton } from "@/components/ui/skeleton"
import { useMe } from "@/features/auth/session"
import { PerkAction } from "@/features/perks/perk-card"
import { PerkLogo } from "@/features/perks/perk-logo"
import { PerkSteps } from "@/features/perks/perk-steps"
import { myPerkRequestsQuery } from "@/features/perks/queries"
import { PerkRequestDialog } from "@/features/perks/request-dialog"

type Search = { request?: boolean }

// One perk, laid out as learned from the owner's earlier perk module (web/src/features/perk/perk-page.tsx:97-240):
// a header with the logo, the offer, the name and its badges over the summary; then the about, the numbered steps and
// the terms with their link, beside a panel with the action that stays in view on a wide screen. The back link and the
// rail are the challenge page's (routes/_portal/challenges.$id.tsx). A guest asking signs in first and comes back with
// the dialog open (?request).
export const Route = createFileRoute("/_portal/perks/$perkId")({
  validateSearch: (search: Record<string, unknown>): Search => ({
    request: search.request === true || search.request === "true" || search.request === 1 ? true : undefined,
  }),
  component: PerkPage,
})

function PerkPage() {
  const { perkId } = Route.useParams()
  const perk = useQuery({ ...getPerkOptions({ path: { perkId } }), retry: false })

  return (
    <div className="flex flex-col gap-4">
      <Link
        to="/perks"
        className="inline-flex min-h-10 w-fit items-center gap-1 text-sm text-muted-foreground hover:text-foreground"
      >
        <ArrowLeftIcon className="size-4" />
        Tất cả perk
      </Link>
      {perk.isPending ? (
        <div className="flex flex-col gap-4">
          <Skeleton className="h-24 w-full rounded-xl" />
          <Skeleton className="h-48 w-full rounded-xl" />
        </div>
      ) : perk.isError || !perk.data ? (
        <Empty className="border bg-card">
          <EmptyHeader>
            <EmptyMedia className="[&_svg:not([class*='size-'])]:size-4">
              <GiftIcon />
            </EmptyMedia>
            <EmptyTitle>
              {problemOf(perk.error).status === 404 ? "Không tìm thấy perk này" : "Chưa tải được perk này"}
            </EmptyTitle>
          </EmptyHeader>
        </Empty>
      ) : (
        <PerkView perk={perk.data} />
      )}
    </div>
  )
}

function Part({ icon, title, children }: { icon: React.ReactNode; title: string; children: React.ReactNode }) {
  return (
    <section className="flex flex-col gap-2">
      <h2 className="flex items-center gap-2 font-heading text-lg font-semibold [&_svg]:size-5 [&_svg]:shrink-0 [&_svg]:text-muted-foreground">
        {icon}
        {title}
      </h2>
      {children}
    </section>
  )
}

function PerkView({ perk }: { perk: PerkBody }) {
  const search = Route.useSearch()
  const navigate = useNavigate({ from: Route.fullPath })
  const me = useMe()
  const signedIn = !!me.data
  const mine = useQuery({ ...myPerkRequestsQuery, enabled: signedIn })
  const request = mine.data?.find((r) => r.perk.id === perk.id)
  const open = !!search.request && (signedIn || (perk.status === "coming_soon" && !perk.preregister))
  const setOpen = (next: boolean) =>
    void navigate({ search: { request: next || undefined }, replace: true, resetScroll: false })
  const ask = () => {
    if (signedIn) return setOpen(true)
    void navigate({ to: "/sign-in", search: { redirect: `/perks/${perk.id}?request=true`, reason: "perk" } })
  }
  const steps = perk.steps ?? []

  return (
    <div className="flex flex-col gap-6">
      <header className="flex flex-col gap-3">
        <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:gap-5">
          <PerkLogo perk={perk} size="lg" />
          <div className="flex min-w-0 flex-col gap-1">
            {perk.offer && (
              <p className="font-heading text-lg leading-snug font-semibold tracking-tight">{perk.offer}</p>
            )}
            <h1 className="font-heading text-2xl leading-tight font-semibold text-balance sm:text-3xl">{perk.name}</h1>
            {(perk.status === "coming_soon" || perk.category) && (
              <div className="flex flex-wrap gap-1">
                {perk.status === "coming_soon" && <Badge variant="outline">Sắp có</Badge>}
                {perk.category && <Badge variant="secondary">{perk.category}</Badge>}
              </div>
            )}
          </div>
        </div>
        {perk.description && <p className="max-w-prose text-muted-foreground">{perk.description}</p>}
        {perk.submittedByName && (
          // The member who submitted the perk, by display name only, as a published post names its author
          // (Quackback apps/web/src/components/shared/compact-post-card.tsx:87-91 @ab5db47).
          <p className="text-sm text-muted-foreground" data-testid="perk-credit">
            Đề xuất bởi <span className="font-medium text-foreground">{perk.submittedByName}</span>
          </p>
        )}
      </header>
      <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_320px] lg:gap-8">
        <div className="flex min-w-0 flex-col gap-6 wrap-anywhere">
          {perk.about && (
            <Part icon={<TicketIcon aria-hidden />} title="Giới thiệu">
              <p className="max-w-prose leading-relaxed whitespace-pre-line text-muted-foreground">{perk.about}</p>
            </Part>
          )}
          {steps.length > 0 && (
            <Part icon={<ListOrderedIcon aria-hidden />} title="Cách nhận">
              <PerkSteps steps={steps} />
            </Part>
          )}
          {(perk.terms || perk.termsUrl) && (
            <Part icon={<ScrollTextIcon aria-hidden />} title="Điều khoản">
              {perk.terms && (
                <p className="max-w-prose text-sm whitespace-pre-line text-muted-foreground">{perk.terms}</p>
              )}
              {perk.termsUrl && (
                <a
                  href={perk.termsUrl}
                  target="_blank"
                  rel="noopener noreferrer nofollow"
                  className="inline-flex min-h-10 w-fit items-center gap-1 text-sm font-medium text-brand-ink underline-offset-4 hover:underline"
                >
                  Đọc điều khoản đầy đủ
                  <ArrowUpRightIcon className="size-4" aria-hidden />
                </a>
              )}
            </Part>
          )}
        </div>
        <aside className="order-first lg:order-none">
          <PerkClaimPanel perk={perk} request={request} onOpen={ask} />
        </aside>
      </div>
      <PerkRequestDialog
        perk={open ? perk : null}
        request={request}
        onOpenChange={(isOpen) => !isOpen && setOpen(false)}
      />
    </div>
  )
}

// Learned from the owner's earlier perk module (web/src/features/perk/perk-page.tsx:199,
// web/src/features/perk/perk-claim-panel.tsx:413-420, :541-553): heading, one-line status explanation, xl full-width
// action and a review note when the caller can submit a request.
function PerkClaimPanel({
  perk,
  request,
  onOpen,
}: {
  perk: PerkBody
  request?: PerkRequestBody
  onOpen: (perk: PerkBody) => void
}) {
  const locked = perk.status === "coming_soon" && !perk.preregister
  let heading: string
  let why: string
  let canRequest: boolean

  if (request) {
    heading = "Bạn đã đăng ký"
    canRequest = request.status === "declined" && !locked
    if (request.status === "approved") {
      why = "Yêu cầu đã được duyệt. Xem chi tiết và ghi chú bên dưới."
    } else if (request.status === "declined") {
      why = locked
        ? "Yêu cầu trước chưa được duyệt. Perk hiện chưa mở đăng ký lại."
        : "Yêu cầu trước chưa được duyệt. Bạn có thể xem ghi chú hoặc gửi lại yêu cầu."
    } else {
      why =
        request.kind === "preregister"
          ? "Bạn đã đăng ký trước. Khi perk mở bạn sẽ nhận email thông báo."
          : "Yêu cầu đang được xem xét. Bạn sẽ nhận email khi có kết quả."
    }
  } else if (perk.status === "coming_soon") {
    heading = locked ? "Sắp mở" : "Đăng ký trước"
    why = locked
      ? "Perk sắp mở. Quay lại sau khi mở đăng ký."
      : "Perk sắp mở. Đăng ký trước, khi mở bạn nhận link qua email."
    canRequest = !locked
  } else {
    heading = "Nhận perk"
    why = "Gửi yêu cầu kèm mục đích sử dụng để nhận perk này."
    canRequest = true
  }

  return (
    <div className="flex flex-col gap-4 rounded-2xl border bg-card p-5 shadow-sm md:p-6 lg:sticky lg:top-24">
      <div className="flex flex-col gap-1.5">
        <h2 className="text-base font-medium">{heading}</h2>
        <p className="text-sm text-muted-foreground">{why}</p>
      </div>
      <div className="flex flex-col gap-3">
        <PerkAction perk={perk} request={request} onOpen={onOpen} size="xl" className="w-full" />
        {canRequest && (
          <p className="text-xs text-muted-foreground">
            Yêu cầu sẽ được xem rồi duyệt hoặc từ chối. Bạn sẽ được báo qua email.
          </p>
        )}
      </div>
    </div>
  )
}
