import { infiniteQueryOptions, queryOptions } from "@tanstack/react-query"

import { getIdea, getSiteSettings, listChallenges, listComments, listIdeas, type ListIdeasData } from "@/api/generated"
import { getIdeaStatsOptions } from "@/api/generated/@tanstack/react-query.gen"

import type { IdeaStatus, Sort } from "./meta"

export type FeedQuery = { sort: Sort; q?: string; challengeId?: string; free?: boolean; status?: IdeaStatus }

// One page of the feed after another, as the list scrolls (Quackback apps/web/src/lib/client/hooks/
// use-portal-posts-query.ts:177-196 @6ca7a1f, AGPL-3.0, pages by cursor and keeps previous data on filter changes).
export const feedQuery = (feed: FeedQuery) =>
  infiniteQueryOptions({
    queryKey: ["ideas", "feed", feed],
    queryFn: async ({ pageParam, signal }) => {
      const query: ListIdeasData["query"] = { ...feed, limit: 20, ...(pageParam ? { cursor: pageParam } : {}) }
      return (await listIdeas({ query, signal })).data
    },
    initialPageParam: "",
    getNextPageParam: (page) => page.nextCursor || undefined,
    placeholderData: (previousData) => previousData,
  })

export const challengesQuery = queryOptions({
  queryKey: ["challenges"],
  queryFn: async () => (await listChallenges()).data.items ?? [],
  staleTime: 60_000,
})

export const statsQuery = getIdeaStatsOptions()

export const siteSettingsQuery = queryOptions({
  queryKey: ["site-settings"],
  queryFn: async () => (await getSiteSettings()).data,
  staleTime: 5 * 60_000,
})

export const ideaQuery = (ideaId: string) =>
  queryOptions({
    queryKey: ["ideas", "detail", ideaId],
    queryFn: async () => (await getIdea({ path: { ideaId } })).data,
  })

export const commentsQuery = (ideaId: string) =>
  queryOptions({
    queryKey: ["ideas", "comments", ideaId],
    queryFn: async () => (await listComments({ path: { ideaId } })).data.items ?? [],
  })
