import { createFileRoute } from "@tanstack/react-router"
import { TargetIcon } from "lucide-react"

import { Placeholder } from "@/features/shell/placeholder"

export const Route = createFileRoute("/_portal/challenges/")({
  component: () => (
    <div className="flex flex-col gap-6">
      <h1 className="font-heading text-2xl font-semibold tracking-tight">Đề bài</h1>
      <Placeholder icon={<TargetIcon />} title="Chưa có đề bài nào" />
    </div>
  ),
})
