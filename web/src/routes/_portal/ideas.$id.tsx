import { createFileRoute } from "@tanstack/react-router"

import { Placeholder } from "@/features/shell/placeholder"

export const Route = createFileRoute("/_portal/ideas/$id")({
  component: () => (
    <Placeholder title="Chi tiết ý tưởng" description="Nội dung, bình luận và những người muốn tham gia." />
  ),
})
