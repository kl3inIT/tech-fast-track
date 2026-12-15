import { queryOptions, useQuery } from "@tanstack/react-query"

import { problemOf } from "@/api/client"
import { getMyAccount, type AccountBody } from "@/api/generated"

// The signed-in account, or null for a guest: a 401 is an answer here, not a failure.
export const meQuery = queryOptions({
  queryKey: ["me"],
  queryFn: async (): Promise<AccountBody | null> => {
    try {
      const { data } = await getMyAccount()
      return data
    } catch (error) {
      if (problemOf(error).status === 401) return null
      throw error
    }
  },
  staleTime: 60_000,
  retry: false,
})

export function useMe() {
  return useQuery(meQuery)
}

export function displayNameOf(account: AccountBody): string {
  return account.displayName || account.email
}

export function initialsOf(account: AccountBody): string {
  const words = displayNameOf(account)
    .split(/[\s@.]+/)
    .filter(Boolean)
  const first = words[0]?.[0] ?? "?"
  const last = words.length > 1 ? (words[words.length - 1]?.[0] ?? "") : ""
  return (first + last).toUpperCase()
}
