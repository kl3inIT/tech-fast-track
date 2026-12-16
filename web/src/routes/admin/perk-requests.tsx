import { createFileRoute } from "@tanstack/react-router"

import { AdminPerkRequestsPage, type KindFilter, type StatusFilter } from "@/features/admin/perk-requests-page"

type Search = {
  status?: Exclude<StatusFilter, "all">
  kind?: Exclude<KindFilter, "all">
}

export const Route = createFileRoute("/admin/perk-requests")({
  validateSearch: (search: Record<string, unknown>): Search => ({
    status:
      search.status === "pending" || search.status === "approved" || search.status === "declined"
        ? search.status
        : undefined,
    kind: search.kind === "request" || search.kind === "preregister" ? search.kind : undefined,
  }),
  component: PerkRequestsRoute,
})

function PerkRequestsRoute() {
  const { status, kind } = Route.useSearch()
  const navigate = Route.useNavigate()
  return (
    <AdminPerkRequestsPage
      status={status ?? "all"}
      kind={kind ?? "all"}
      onStatusChange={(next) =>
        void navigate({ search: (s) => ({ ...s, status: next === "all" ? undefined : next }), replace: true })
      }
      onKindChange={(next) =>
        void navigate({ search: (s) => ({ ...s, kind: next === "all" ? undefined : next }), replace: true })
      }
    />
  )
}
