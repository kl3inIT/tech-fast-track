import { createFileRoute } from "@tanstack/react-router"

import { AdminIdeasPage } from "@/features/admin/ideas-page"

export const Route = createFileRoute("/admin/ideas")({
  component: AdminIdeasPage,
})
