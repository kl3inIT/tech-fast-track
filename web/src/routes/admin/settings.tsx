import { createFileRoute } from "@tanstack/react-router"

import { AdminPlaceholder } from "@/features/admin/admin-placeholder"

export const Route = createFileRoute("/admin/settings")({
  component: () => <AdminPlaceholder url="/admin/settings" />,
})
