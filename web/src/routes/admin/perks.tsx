import { createFileRoute } from "@tanstack/react-router"

import { AdminPerksPage } from "@/features/admin/perks-page"

export const Route = createFileRoute("/admin/perks")({
  component: AdminPerksPage,
})
