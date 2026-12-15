import { createFileRoute } from "@tanstack/react-router"

import { AdminPlaceholder } from "@/features/admin/admin-placeholder"

export const Route = createFileRoute("/admin/challenges")({
  component: () => <AdminPlaceholder url="/admin/challenges" />,
})
