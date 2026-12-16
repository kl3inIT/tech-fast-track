import { queryOptions } from "@tanstack/react-query"

import { listMyPerkRequests, listMyPerkSubmissions, listPerks } from "@/api/generated"

export const perksQuery = queryOptions({
  queryKey: ["perks"],
  queryFn: async () => (await listPerks()).data,
  staleTime: 60_000,
})

export const myPerkRequestsQuery = queryOptions({
  queryKey: ["perks", "mine"],
  queryFn: async () => (await listMyPerkRequests()).data.items ?? [],
})

export const myPerkSubmissionsQuery = queryOptions({
  queryKey: ["perks", "submissions", "mine"],
  queryFn: async () => (await listMyPerkSubmissions()).data.items ?? [],
})
