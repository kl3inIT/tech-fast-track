import { createFileRoute } from "@tanstack/react-router"

import { AdminChallengesPage } from "@/features/admin/challenges-page"

export const Route = createFileRoute("/admin/challenges")({
  component: AdminChallengesPage,
})
