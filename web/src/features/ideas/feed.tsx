// The feed under the toolbar: Quackback's portal feed (apps/web/src/components/public/feedback/feedback-container.tsx
// @6ca7a1f, AGPL-3.0) lists post cards 12px apart, loads the next page as the list's end nears (lib/client/hooks/
// use-infinite-scroll.ts: an IntersectionObserver on a sentinel) and shows skeleton
// cards while it loads. Changed: Upvora's separate cards with a gap (public/pages/Home/components/PostsContainer.scss
// :111-145 @cf85aef, AGPL-3.0), shadcn's empty state with one icon and one action.
import { useInfiniteQuery } from "@tanstack/react-query"
import { LightbulbIcon, SearchXIcon } from "lucide-react"
import { useEffect, useRef } from "react"

import { messageOf } from "@/api/client"
import { Button } from "@/components/ui/button"
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/ui/empty"

import { IdeaCard, IdeaCardSkeleton } from "./idea-card"
import { feedQuery, type FeedQuery } from "./queries"

type FeedProps = {
  feed: FeedQuery
  /** False while a filter waits on what it names, such as the challenge list. */
  enabled: boolean
  filtered: boolean
  onClearFilters: () => void
  onPost: () => void
}

export function Feed({ feed, enabled, filtered, onClearFilters, onPost }: FeedProps) {
  const query = useInfiniteQuery({ ...feedQuery(feed), enabled })
  const sentinel = useRef<HTMLDivElement>(null)
  const { hasNextPage, isFetchingNextPage, fetchNextPage } = query

  useEffect(() => {
    const element = sentinel.current
    if (!element || !hasNextPage) return
    const observer = new IntersectionObserver(
      (entries) => {
        if (entries[0]?.isIntersecting && !isFetchingNextPage) void fetchNextPage()
      },
      { rootMargin: "100px" },
    )
    observer.observe(element)
    return () => observer.disconnect()
  }, [hasNextPage, isFetchingNextPage, fetchNextPage])

  if (query.isPending) {
    return (
      <div className="flex flex-col gap-3" aria-busy="true" aria-label="Đang tải ý tưởng">
        {[0, 1, 2, 3].map((i) => (
          <IdeaCardSkeleton key={i} />
        ))}
      </div>
    )
  }

  if (query.isError) {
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

  if (ideas.length === 0) {
    return filtered ? (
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
    ) : (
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

  return (
    <div className="flex flex-col gap-3" data-testid="feed">
      {ideas.map((idea) => (
        <IdeaCard key={idea.id} idea={idea} />
      ))}
      {isFetchingNextPage && <IdeaCardSkeleton />}
      <div ref={sentinel} aria-hidden />
    </div>
  )
}
