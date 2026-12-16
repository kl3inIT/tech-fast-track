import { useInfiniteQuery, useQuery } from "@tanstack/react-query"
import { createFileRoute, useLocation, useNavigate } from "@tanstack/react-router"
import { SlidersHorizontalIcon } from "lucide-react"
import { useState } from "react"

import { Button } from "@/components/ui/button"
import { Sheet, SheetContent, SheetHeader, SheetTitle, SheetTrigger } from "@/components/ui/sheet"
import { Composer } from "@/features/ideas/composer"
import { Feed } from "@/features/ideas/feed"
import { FeedToolbar } from "@/features/ideas/feed-toolbar"
import { FilterPanel, type FeedFilters } from "@/features/ideas/filter-panel"
import { Hero } from "@/features/ideas/hero"
import { sorts, statuses, type IdeaStatus, type Sort } from "@/features/ideas/meta"
import { challengesQuery, feedQuery, type FeedQuery } from "@/features/ideas/queries"
import { ChallengeRail, CtaPanel } from "@/features/ideas/rail"

type Search = { sort?: Sort; q?: string; challenge?: string; status?: IdeaStatus }

export const Route = createFileRoute("/_portal/")({
  validateSearch: (search: Record<string, unknown>): Search => ({
    sort: sorts.includes(search.sort as Sort) && search.sort !== "trending" ? (search.sort as Sort) : undefined,
    q: typeof search.q === "string" && search.q.trim() ? search.q.slice(0, 200) : undefined,
    challenge: typeof search.challenge === "string" && search.challenge ? search.challenge : undefined,
    status: statuses.some((s) => s.value === search.status) ? (search.status as IdeaStatus) : undefined,
  }),
  component: HomePage,
})

// The home page, laid out as Upvora's (public/pages/Home/Home.page.scss:3-60 @cf85aef, AGPL-3.0): the head across the
// top, then from lg the feed beside a 300px rail; on a phone the rail's challenges come
// before the feed. The filters sit in the rail as Quackback's feedback-sidebar.tsx:88-99 @6ca7a1f (AGPL-3.0) puts them,
// and in a bottom sheet on a phone.
function HomePage() {
  const search = Route.useSearch()
  const navigate = useNavigate({ from: Route.fullPath })
  const challenges = useQuery(challengesQuery)
  const [openSignal, setOpenSignal] = useState(0)
  const [draft, setDraft] = useState<{ title: string; key: number }>()
  const [sheetOpen, setSheetOpen] = useState(false)
  const hash = useLocation({ select: (l) => l.hash })
  // A challenge page links to "/?challenge=<slug>#composer" to open the composer on that challenge.
  const [seenHash, setSeenHash] = useState("")
  if (seenHash !== hash) {
    setSeenHash(hash)
    if (hash === "composer") setOpenSignal((n) => n + 1)
  }

  const sort = search.sort ?? "trending"
  const filters: FeedFilters = { challenge: search.challenge, status: search.status }
  const named =
    search.challenge && search.challenge !== "free"
      ? challenges.data?.find((c) => c.slug === search.challenge)
      : undefined
  const waiting = !!search.challenge && search.challenge !== "free" && challenges.isPending
  const filterCount = (search.challenge ? 1 : 0) + (search.status ? 1 : 0)
  const feedSpec: FeedQuery = {
    sort,
    q: search.q,
    status: search.status,
    free: search.challenge === "free" ? true : undefined,
    challengeId: named?.id,
  }
  const feedData = useInfiniteQuery({ ...feedQuery(feedSpec), enabled: !waiting })
  const statusCounts = feedData.data?.pages[0]?.facets?.statuses

  const setFilters = (updates: FeedFilters) => {
    void navigate({ search: (prev) => ({ ...prev, ...updates }), replace: true })
    setSheetOpen(false)
  }
  const post = () => setOpenSignal((n) => n + 1)

  return (
    <div className="flex flex-col gap-6 pt-2 pb-12 lg:grid lg:grid-cols-[minmax(0,1fr)_300px] lg:gap-x-8 lg:gap-y-8 lg:pt-4">
      <div className="lg:col-span-2">
        <Hero />
      </div>

      <div className="order-3 flex min-w-0 flex-col gap-5 lg:order-none">
        <Composer
          challenges={challenges.data ?? []}
          defaultChallengeId={named?.id}
          openSignal={openSignal}
          draft={draft}
        />
        <FeedToolbar
          sort={sort}
          onSortChange={(next) =>
            void navigate({
              search: (prev) => ({ ...prev, sort: next === "trending" ? undefined : next }),
              replace: true,
            })
          }
          search={search.q ?? ""}
          onSearchChange={(q) => void navigate({ search: (prev) => ({ ...prev, q: q || undefined }), replace: true })}
          filterButton={
            <Sheet open={sheetOpen} onOpenChange={setSheetOpen}>
              <SheetTrigger
                render={
                  <Button variant="outline" className="h-11 shrink-0 rounded-full lg:hidden" aria-label="Lọc ý tưởng" />
                }
              >
                <SlidersHorizontalIcon />
                Lọc
                {filterCount > 0 && <span className="tabular-nums text-brand-ink">{filterCount}</span>}
              </SheetTrigger>
              <SheetContent side="bottom" className="max-h-[85svh] overflow-y-auto rounded-t-xl pb-6">
                <SheetHeader>
                  <SheetTitle>Lọc ý tưởng</SheetTitle>
                </SheetHeader>
                <div className="px-4">
                  <FilterPanel
                    filters={filters}
                    setFilters={setFilters}
                    challenges={challenges.data ?? []}
                    statusCounts={statusCounts}
                    layout="sheet"
                  />
                </div>
              </SheetContent>
            </Sheet>
          }
        />
        <Feed
          feed={feedSpec}
          enabled={!waiting}
          filtered={!!(search.q || search.challenge || search.status)}
          onClearFilters={() => void navigate({ search: { sort: search.sort }, replace: true })}
          onPost={post}
          onPostFromSearch={(title) => setDraft({ title, key: Date.now() })}
        />
      </div>

      <aside className="order-2 flex flex-col gap-4 lg:order-none">
        <CtaPanel onPost={post} />
        <div className="hidden lg:block">
          <FilterPanel
            filters={filters}
            setFilters={setFilters}
            challenges={challenges.data ?? []}
            statusCounts={statusCounts}
          />
        </div>
        <ChallengeRail challenges={challenges.data ?? []} loading={challenges.isPending} />
      </aside>
    </div>
  )
}
