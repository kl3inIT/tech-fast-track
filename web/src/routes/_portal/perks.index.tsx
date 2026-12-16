import { useQuery } from "@tanstack/react-query"
import { createFileRoute, useNavigate } from "@tanstack/react-router"
import { GiftIcon, InboxIcon, PlusIcon, SearchIcon, XIcon } from "lucide-react"
import { useDeferredValue, useMemo, useState } from "react"

import type { PerkBody, PerkRequestBody } from "@/api/generated"
import { Button } from "@/components/ui/button"
import { Empty, EmptyContent, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/ui/empty"
import { InputGroup, InputGroupAddon, InputGroupButton, InputGroupInput } from "@/components/ui/input-group"
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group"
import { useMe } from "@/features/auth/session"
import { FeaturedPerk } from "@/features/perks/featured-perk"
import { MyRequests } from "@/features/perks/my-requests"
import { MySubmissions } from "@/features/perks/my-submissions"
import { PerkCard, PerkCardSkeleton } from "@/features/perks/perk-card"
import { myPerkRequestsQuery, myPerkSubmissionsQuery, perksQuery } from "@/features/perks/queries"
import { PerkRequestDialog } from "@/features/perks/request-dialog"
import { SubmitPerkDialog } from "@/features/perks/submit-dialog"

type Search = { view?: "mine" | "submissions"; category?: string; perk?: string; submit?: boolean }

// The toggle-group's values; a category's is prefixed so a category named "all" or "mine" is still its own.
const ALL = "view:all"
const MINE = "view:mine"
const SUBMISSIONS = "view:submissions"
const CATEGORY = "category:"

// The perks page: header, a toggle-group of categories ("Tất cả" first, then each category, then "Yêu cầu của tôi"
// when signed in) beside the search, as the feed's toolbar (feed-toolbar.tsx, from Quackback's feedback-toolbar.tsx),
// the featured perk, then the grid (docs/prototype.html:284-296). A guest who asks for a perk signs in first and comes
// back to its dialog (?perk=). "Đề xuất perk" opens the submit form, after signing in for a guest (?submit), and
// "Đề xuất của tôi" lists the member's submissions (issue #56).
export const Route = createFileRoute("/_portal/perks/")({
  validateSearch: (search: Record<string, unknown>): Search => ({
    view: search.view === "mine" || search.view === "submissions" ? search.view : undefined,
    category: typeof search.category === "string" && search.category ? search.category : undefined,
    perk: typeof search.perk === "string" && search.perk ? search.perk : undefined,
    submit: search.submit === true || search.submit === "true" ? true : undefined,
  }),
  component: PerksPage,
})

function PerksPage() {
  const search = Route.useSearch()
  const navigate = useNavigate({ from: Route.fullPath })
  const me = useMe()
  const signedIn = !!me.data
  const perks = useQuery(perksQuery)
  const mine = useQuery({ ...myPerkRequestsQuery, enabled: signedIn })
  const submissions = useQuery({ ...myPerkSubmissionsQuery, enabled: signedIn })
  const [text, setText] = useState("")
  const q = useDeferredValue(text.trim().toLocaleLowerCase("vi"))

  // The latest request of each perk decides its card's action.
  const latest = useMemo(() => {
    const byPerk = new Map<string, PerkRequestBody>()
    for (const r of mine.data ?? []) if (!byPerk.has(r.perk.id)) byPerk.set(r.perk.id, r)
    return byPerk
  }, [mine.data])

  const items = perks.data?.items ?? []
  const categories = perks.data?.categories ?? []
  const view =
    search.view === "mine" && signedIn
      ? MINE
      : search.view === "submissions" && signedIn
        ? SUBMISSIONS
        : search.category !== undefined
          ? CATEGORY + search.category
          : ALL
  const category = view.startsWith(CATEGORY) ? view.slice(CATEGORY.length) : undefined
  const featured = view === ALL && !q ? items.find((p) => p.featured) : undefined
  const shown = items.filter(
    (p) =>
      p !== featured &&
      (view === ALL || p.category === category) &&
      (!q || `${p.name} ${p.offer} ${p.description} ${p.category}`.toLocaleLowerCase("vi").includes(q)),
  )

  const open = items.find((p) => p.id === search.perk) ?? null
  const setOpen = (perk: PerkBody | null) =>
    void navigate({ search: (s) => ({ ...s, perk: perk?.id }), replace: true, resetScroll: false })
  const ask = (perk: PerkBody) => {
    if (signedIn) return setOpen(perk)
    void navigate({ to: "/sign-in", search: { redirect: `/perks?perk=${perk.id}`, reason: "perk" } })
  }
  const suggest = () => {
    if (signedIn) return void navigate({ search: (s) => ({ ...s, submit: true }), replace: true, resetScroll: false })
    void navigate({ to: "/sign-in", search: { redirect: "/perks?submit=true", reason: "submit" } })
  }
  const setView = (next: string) =>
    void navigate({
      search: (s) => ({
        ...s,
        view: next === MINE ? "mine" : next === SUBMISSIONS ? "submissions" : undefined,
        category: next.startsWith(CATEGORY) ? next.slice(CATEGORY.length) : undefined,
      }),
      replace: true,
    })

  return (
    <div className="flex flex-col gap-6">
      <header className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div className="flex flex-col gap-2">
          <h1 className="font-heading text-2xl font-semibold tracking-tight text-balance">Perk cho ý tưởng của bạn</h1>
          <p className="text-muted-foreground">Credit, công cụ, dữ liệu thử và giờ tư vấn để bạn làm thử nhanh hơn.</p>
        </div>
        <Button variant="outline" className="h-10 w-full sm:h-8 sm:w-auto" onClick={suggest}>
          <PlusIcon data-icon="inline-start" />
          Đề xuất perk
        </Button>
      </header>

      <div className="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
        <ToggleGroup
          aria-label="Lọc perk"
          value={[view]}
          onValueChange={(values) => values[0] && setView(values[0])}
          spacing={1}
          className="min-w-0 flex-wrap"
        >
          {[
            { value: ALL, label: "Tất cả" },
            ...categories.map((c) => ({ value: CATEGORY + c, label: c })),
            ...(signedIn
              ? [
                  { value: MINE, label: "Yêu cầu của tôi" },
                  { value: SUBMISSIONS, label: "Đề xuất của tôi" },
                ]
              : []),
          ].map((option) => (
            <ToggleGroupItem
              key={option.value}
              value={option.value}
              className="h-10 cursor-pointer rounded-full px-3 text-sm font-normal text-muted-foreground hover:bg-muted/50 hover:text-foreground aria-pressed:bg-muted aria-pressed:font-medium aria-pressed:text-foreground sm:h-8"
            >
              {option.label}
            </ToggleGroupItem>
          ))}
        </ToggleGroup>
        {view !== MINE && view !== SUBMISSIONS && (
          <InputGroup className="h-10 w-full sm:h-8 lg:w-64">
            <InputGroupAddon>
              <SearchIcon />
            </InputGroupAddon>
            <InputGroupInput
              type="search"
              placeholder="Tìm perk"
              aria-label="Tìm perk"
              value={text}
              onChange={(e) => setText(e.target.value)}
            />
            {text && (
              <InputGroupAddon align="inline-end">
                <InputGroupButton size="icon-xs" aria-label="Xoá tìm kiếm" onClick={() => setText("")}>
                  <XIcon />
                </InputGroupButton>
              </InputGroupAddon>
            )}
          </InputGroup>
        )}
      </div>

      {view === SUBMISSIONS ? (
        submissions.isPending ? (
          <GridSkeleton />
        ) : (submissions.data ?? []).length === 0 ? (
          <Empty className="border bg-card">
            <EmptyHeader>
              <EmptyMedia className="[&_svg:not([class*='size-'])]:size-4">
                <InboxIcon />
              </EmptyMedia>
              <EmptyTitle>Bạn chưa đề xuất perk nào.</EmptyTitle>
            </EmptyHeader>
            <EmptyContent>
              <Button onClick={suggest}>Đề xuất perk</Button>
            </EmptyContent>
          </Empty>
        ) : (
          <MySubmissions submissions={submissions.data ?? []} />
        )
      ) : view === MINE ? (
        mine.isPending ? (
          <GridSkeleton />
        ) : (mine.data ?? []).length === 0 ? (
          <Empty className="border bg-card">
            <EmptyHeader>
              <EmptyMedia className="[&_svg:not([class*='size-'])]:size-4">
                <InboxIcon />
              </EmptyMedia>
              <EmptyTitle>Bạn chưa xin perk nào.</EmptyTitle>
            </EmptyHeader>
            <EmptyContent>
              <Button onClick={() => setView(ALL)}>Xem các perk</Button>
            </EmptyContent>
          </Empty>
        ) : (
          <MyRequests requests={mine.data ?? []} />
        )
      ) : perks.isPending ? (
        <GridSkeleton />
      ) : items.length === 0 ? (
        <Empty className="border bg-card">
          <EmptyHeader>
            <EmptyMedia className="[&_svg:not([class*='size-'])]:size-4">
              <GiftIcon />
            </EmptyMedia>
            <EmptyTitle>Chưa có perk nào. Bạn quay lại sau nhé.</EmptyTitle>
          </EmptyHeader>
        </Empty>
      ) : (
        <>
          {featured && <FeaturedPerk perk={featured} request={latest.get(featured.id)} onOpen={ask} />}
          {shown.length === 0 && !featured ? (
            <Empty className="border bg-card">
              <EmptyHeader>
                <EmptyMedia className="[&_svg:not([class*='size-'])]:size-4">
                  <SearchIcon />
                </EmptyMedia>
                <EmptyTitle>Không tìm thấy perk nào khớp.</EmptyTitle>
              </EmptyHeader>
              <EmptyContent>
                <Button
                  variant="outline"
                  onClick={() => {
                    setText("")
                    setView(ALL)
                  }}
                >
                  Xem tất cả perk
                </Button>
              </EmptyContent>
            </Empty>
          ) : (
            <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
              {shown.map((p) => (
                <PerkCard key={p.id} perk={p} request={latest.get(p.id)} onOpen={ask} />
              ))}
            </div>
          )}
        </>
      )}

      <PerkRequestDialog
        perk={signedIn || (open?.status === "coming_soon" && !open.preregister) ? open : null}
        request={open ? latest.get(open.id) : undefined}
        onOpenChange={(isOpen) => !isOpen && setOpen(null)}
      />
      <SubmitPerkDialog
        open={!!search.submit && signedIn}
        onOpenChange={(isOpen) =>
          !isOpen && void navigate({ search: (s) => ({ ...s, submit: undefined }), replace: true, resetScroll: false })
        }
        onSent={() =>
          void navigate({
            search: (s) => ({ ...s, submit: undefined, view: "submissions", category: undefined }),
            replace: true,
          })
        }
      />
    </div>
  )
}

function GridSkeleton() {
  return (
    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
      {[0, 1, 2].map((i) => (
        <PerkCardSkeleton key={i} />
      ))}
    </div>
  )
}
