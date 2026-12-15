import { createFileRoute } from "@tanstack/react-router"

import { Placeholder } from "@/features/shell/placeholder"

export const Route = createFileRoute("/_portal/challenges/$id")({
  component: () => (
    <Placeholder title="Chi tiết thử thách" description="Ai đặt ra, hạn chót, hỗ trợ và các ý tưởng trả lời." />
  ),
})
