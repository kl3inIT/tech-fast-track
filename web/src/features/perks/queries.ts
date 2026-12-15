import { queryOptions } from "@tanstack/react-query"

import { listMyPerkRequests, listPerks } from "@/api/generated"

export const perksQuery = queryOptions({
  queryKey: ["perks"],
  queryFn: async () => (await listPerks()).data,
  staleTime: 60_000,
})

export const myPerkRequestsQuery = queryOptions({
  queryKey: ["perks", "mine"],
  queryFn: async () => (await listMyPerkRequests()).data.items ?? [],
})
