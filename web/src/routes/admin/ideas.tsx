import { createFileRoute } from "@tanstack/react-router"

import { AdminPlaceholder } from "@/features/admin/admin-placeholder"

export const Route = createFileRoute("/admin/ideas")({
  component: () => <AdminPlaceholder url="/admin/ideas" />,
})
