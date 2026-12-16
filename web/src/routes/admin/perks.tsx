import { createFileRoute } from "@tanstack/react-router"

import { AdminPerksPage } from "@/features/admin/perks-page"
import type { SubmissionFilter } from "@/features/admin/perk-submissions-queue"

type Search = {
  tab?: "submissions"
  status?: Exclude<SubmissionFilter, "all">
  edit?: string
}

export const Route = createFileRoute("/admin/perks")({
  validateSearch: (search: Record<string, unknown>): Search => ({
    tab: search.tab === "submissions" ? "submissions" : undefined,
    status:
      search.status === "pending" || search.status === "approved" || search.status === "declined"
        ? search.status
        : undefined,
    edit: typeof search.edit === "string" && search.edit ? search.edit : undefined,
  }),
  component: PerksRoute,
})

function PerksRoute() {
  const { tab, status, edit } = Route.useSearch()
  const navigate = Route.useNavigate()
  return (
    <AdminPerksPage
      tab={tab ?? "perks"}
      submissionStatus={status ?? "all"}
      editId={edit}
      onTabChange={(next) =>
        void navigate({ search: (s) => ({ ...s, tab: next === "submissions" ? next : undefined }), replace: true })
      }
      onSubmissionStatusChange={(next) =>
        void navigate({
          search: (s) => ({ ...s, status: next === "all" ? undefined : next }),
          replace: true,
        })
      }
      onEdit={(perkId) => void navigate({ search: (s) => ({ ...s, edit: perkId }), replace: true })}
    />
  )
}
