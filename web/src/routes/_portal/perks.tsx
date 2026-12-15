import { createFileRoute } from "@tanstack/react-router"
import { GiftIcon } from "lucide-react"

import { Placeholder } from "@/features/shell/placeholder"

export const Route = createFileRoute("/_portal/perks")({
  component: () => (
    <div className="flex flex-col gap-6">
      <h1 className="font-heading text-2xl font-semibold tracking-tight">Perk</h1>
      <Placeholder icon={<GiftIcon />} title="Chưa có perk nào" />
    </div>
  ),
})
