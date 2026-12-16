import { createFileRoute } from "@tanstack/react-router"

import { AdminPerkRequestsPage, type KindFilter, type StatusFilter } from "@/features/admin/perk-requests-page"

type Search = {
  status?: Exclude<StatusFilter, "all">
  kind?: Exclude<KindFilter, "all">
  perk?: string
}

export const Route = createFileRoute("/admin/perk-requests")({
  validateSearch: (search: Record<string, unknown>): Search => ({
    status:
      search.status === "pending" || search.status === "approved" || search.status === "declined"
        ? search.status
        : undefined,
    kind: search.kind === "request" || search.kind === "preregister" ? search.kind : undefined,
    perk: typeof search.perk === "string" && search.perk ? search.perk : undefined,
  }),
  component: PerkRequestsRoute,
})

function PerkRequestsRoute() {
  const { status, kind, perk } = Route.useSearch()
  const navigate = Route.useNavigate()
  return (
    <AdminPerkRequestsPage
      status={status ?? "all"}
      kind={kind ?? "all"}
      perkId={perk ?? "all"}
      onStatusChange={(next) =>
        void navigate({ search: (s) => ({ ...s, status: next === "all" ? undefined : next }), replace: true })
      }
      onKindChange={(next) =>
        void navigate({ search: (s) => ({ ...s, kind: next === "all" ? undefined : next }), replace: true })
      }
      onPerkChange={(next) =>
        void navigate({ search: (s) => ({ ...s, perk: next === "all" ? undefined : next }), replace: true })
      }
    />
  )
}
