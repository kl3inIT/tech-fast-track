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
  return initialsFor(displayNameOf(account))
}

export function initialsFor(name: string): string {
  const words = name.split(/[\s@.]+/).filter(Boolean)
  const first = words[0]?.[0] ?? "?"
  const last = words.length > 1 ? (words[words.length - 1]?.[0] ?? "") : ""
  return (first + last).toUpperCase()
}

const avatarTones = [
  "bg-avatar-clay text-avatar-foreground",
  "bg-avatar-rose text-avatar-foreground",
  "bg-avatar-indigo text-avatar-foreground",
  "bg-avatar-olive text-avatar-foreground",
] as const

// The colour of a person's initials, chosen from their id so it never changes (second-bite DESIGN.md:350).
export function avatarToneOf(account: AccountBody): string {
  return avatarToneFor(account.id)
}

export function avatarToneFor(key: string): string {
  let sum = 0
  for (const char of key) sum = (sum * 31 + char.charCodeAt(0)) >>> 0
  return avatarTones[sum % avatarTones.length]!
}

// The profile step after sign-in is offered once per person in this browser, as Quackback keeps an onboarding flag per
// user in localStorage (apps/web/src/components/onboarding/left-home.ts:11-25 @6ca7a1f, AGPL-3.0).
const profileAskedKey = (account: AccountBody) => `fasttrack:profile-asked:${account.id}`

export function profileStepDue(account: AccountBody): boolean {
  if (account.displayName) return false
  try {
    return localStorage.getItem(profileAskedKey(account)) !== "1"
  } catch {
    return true
  }
}

export function markProfileAsked(account: AccountBody) {
  try {
    localStorage.setItem(profileAskedKey(account), "1")
  } catch {
    // Without storage the step is offered again next time, which is still skippable.
  }
}
