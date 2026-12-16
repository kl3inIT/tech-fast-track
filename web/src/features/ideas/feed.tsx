// The feed under the toolbar: Quackback's portal feed (apps/web/src/components/public/feedback/feedback-container.tsx
// :317, :545-602 @6ca7a1f, AGPL-3.0) lists post cards 12px apart, keeps the old list dimmed with a thin loading bar
// while filters change, announces the total in a status line, gives an empty search its own create-from-search state,
// and auto-loads on scroll (use-infinite-scroll.ts). Fider's PostsContainer.tsx:161-170, :208-213 (@db16d31) adds a
// visible keyboard-reachable "Xem thêm" button under the list. Changed: Upvora's separate cards with a gap, shadcn's
// empty state, and a next-page retry block when a later page fails.
import { useInfiniteQuery } from "@tanstack/react-query"
import { LightbulbIcon, SearchXIcon } from "lucide-react"
import { useEffect, useRef } from "react"

import { messageOf } from "@/api/client"
import { Button } from "@/components/ui/button"
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/ui/empty"
import { cn } from "@/lib/utils"

import { IdeaCard, IdeaCardSkeleton } from "./idea-card"
import { feedQuery, type FeedQuery } from "./queries"

type FeedProps = {
  feed: FeedQuery
  /** False while a filter waits on what it names, such as the challenge list. */
  enabled: boolean
  filtered: boolean
  onClearFilters: () => void
  onPost: () => void
  onPostFromSearch: (query: string) => void
}

export function Feed({ feed, enabled, filtered, onClearFilters, onPost, onPostFromSearch }: FeedProps) {
  const query = useInfiniteQuery({ ...feedQuery(feed), enabled })
  const sentinel = useRef<HTMLDivElement>(null)
  const { hasNextPage, isFetchingNextPage, isFetchNextPageError, fetchNextPage } = query

  useEffect(() => {
    const element = sentinel.current
    if (!element || !hasNextPage || isFetchNextPageError) return
    const observer = new IntersectionObserver(
      (entries) => {
        if (entries[0]?.isIntersecting && !isFetchingNextPage && !isFetchNextPageError) void fetchNextPage()
      },
      { rootMargin: "100px" },
    )
    observer.observe(element)
    return () => observer.disconnect()
  }, [hasNextPage, isFetchingNextPage, isFetchNextPageError, fetchNextPage])

  if (query.isPending) {
    return (
      <div className="flex flex-col gap-3" aria-busy="true" aria-label="Đang tải ý tưởng">
        {[0, 1, 2, 3].map((i) => (
          <IdeaCardSkeleton key={i} />
        ))}
      </div>
    )
  }

  if (query.isError && !query.data) {
    return (
      <Empty className="border bg-card">
        <EmptyHeader>
          <EmptyTitle>Chưa tải được danh sách ý tưởng.</EmptyTitle>
          <EmptyDescription>{messageOf(query.error)}</EmptyDescription>
        </EmptyHeader>
        <EmptyContent>
          <Button variant="outline" size="sm" onClick={() => void query.refetch()}>
            Thử lại
          </Button>
        </EmptyContent>
      </Empty>
    )
  }

  const ideas = query.data.pages.flatMap((page) => page.items ?? [])
  // Previous query had no items: show skeletons instead of reusing an empty state (and its CTA) for a new query.
  if (ideas.length === 0 && query.isPlaceholderData) {
    return (
      <div className="flex flex-col gap-3" aria-busy="true" aria-label="Đang tải ý tưởng">
        {[0, 1, 2, 3].map((i) => (
          <IdeaCardSkeleton key={i} />
        ))}
      </div>
    )
  }
  const total = query.data.pages[0]?.facets?.total
  const isLoading = query.isFetching && query.isPlaceholderData && !isFetchingNextPage

  let body: React.ReactNode
  if (ideas.length === 0) {
    if (feed.q) {
      body = (
        <Empty className="border bg-card" data-testid="feed-empty">
          <EmptyHeader>
            <EmptyMedia className="text-muted-foreground [&_svg:not([class*='size-'])]:size-8">
              <SearchXIcon />
            </EmptyMedia>
            <EmptyTitle>Không có ý tưởng nào khớp “{feed.q}”.</EmptyTitle>
          </EmptyHeader>
          <EmptyContent>
            <Button variant="outline" size="sm" onClick={() => onPostFromSearch(feed.q!)}>
              Đăng ý tưởng này
            </Button>
          </EmptyContent>
        </Empty>
      )
    } else if (filtered) {
      body = (
        <Empty className="border bg-card" data-testid="feed-empty">
          <EmptyHeader>
            <EmptyMedia className="text-muted-foreground [&_svg:not([class*='size-'])]:size-8">
              <SearchXIcon />
            </EmptyMedia>
            <EmptyTitle>Không tìm thấy ý tưởng nào khớp.</EmptyTitle>
          </EmptyHeader>
          <EmptyContent>
            <Button variant="outline" size="sm" onClick={onClearFilters}>
              Xoá bộ lọc
            </Button>
          </EmptyContent>
        </Empty>
      )
    } else {
      body = (
        <Empty className="border bg-card" data-testid="feed-empty">
          <EmptyHeader>
            <EmptyMedia className="text-muted-foreground [&_svg:not([class*='size-'])]:size-8">
              <LightbulbIcon />
            </EmptyMedia>
            <EmptyTitle>Chưa có ý tưởng nào. Bạn đăng ý tưởng đầu tiên nhé.</EmptyTitle>
          </EmptyHeader>
          <EmptyContent>
            <Button size="sm" onClick={onPost}>
              Đăng ý tưởng
            </Button>
          </EmptyContent>
        </Empty>
      )
    }
  } else {
    body = (
      <div className="flex flex-col gap-3" data-testid="feed">
        {ideas.map((idea) => (
          <IdeaCard key={idea.id} idea={idea} />
        ))}
        {isFetchingNextPage && <IdeaCardSkeleton />}
        {isFetchNextPageError && (
          <div
            role="alert"
            data-testid="feed-next-page-error"
            className="flex flex-wrap items-center justify-between gap-3 rounded-lg border bg-card px-4 py-3 text-sm"
          >
            <p className="text-muted-foreground">Chưa tải thêm được ý tưởng. {messageOf(query.error)}</p>
            <Button type="button" variant="outline" size="sm" onClick={() => void fetchNextPage()}>
              Thử lại
            </Button>
          </div>
        )}
        {hasNextPage && !isFetchNextPageError && (
          <div className="py-1 text-center">
            <Button
              type="button"
              variant="outline"
              size="sm"
              disabled={isFetchingNextPage}
              onClick={() => void fetchNextPage()}
            >
              {isFetchingNextPage ? "Đang tải…" : "Xem thêm"}
            </Button>
          </div>
        )}
        <div ref={sentinel} aria-hidden />
      </div>
    )
  }

  return (
    <>
      {total !== undefined && (
        <output className="sr-only" data-testid="feed-result-count">
          {total.toLocaleString("vi-VN")} ý tưởng
        </output>
      )}
      <div
        aria-busy={isLoading}
        data-testid="feed-region"
        className={cn("relative transition-opacity duration-150", isLoading && "opacity-60")}
      >
        <div
          aria-hidden
          className={cn(
            "pointer-events-none absolute inset-x-0 -top-3 h-0.5 overflow-hidden rounded-full bg-border opacity-0 transition-opacity",
            isLoading && "opacity-100 delay-150",
          )}
        >
          <div
            data-testid="feed-loading-bar"
            className="feed-loading-bar h-full w-1/3 rounded-full bg-muted-foreground"
          />
        </div>
        {body}
      </div>
    </>
  )
}
