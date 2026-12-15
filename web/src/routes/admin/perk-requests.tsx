import { createFileRoute } from "@tanstack/react-router"

import { AdminPerkRequestsPage, type StatusFilter } from "@/features/admin/perk-requests-page"

type Search = { status?: Exclude<StatusFilter, "all"> }

export const Route = createFileRoute("/admin/perk-requests")({
  validateSearch: (search: Record<string, unknown>): Search => ({
    status:
      search.status === "pending" || search.status === "approved" || search.status === "declined"
        ? search.status
        : undefined,
  }),
  component: PerkRequestsRoute,
})

function PerkRequestsRoute() {
  const { status } = Route.useSearch()
  const navigate = Route.useNavigate()
  return (
    <AdminPerkRequestsPage
      status={status ?? "all"}
      onStatusChange={(next) => void navigate({ search: { status: next === "all" ? undefined : next }, replace: true })}
    />
  )
}
