import { createFileRoute } from "@tanstack/react-router"

import { AdminReportsPage } from "@/features/admin/reports-page"

export const Route = createFileRoute("/admin/reports")({
  component: AdminReportsPage,
})
