import { createFileRoute } from "@tanstack/react-router"

import { Placeholder } from "@/features/shell/placeholder"

export const Route = createFileRoute("/_portal/challenges/")({
  component: () => (
    <Placeholder title="Thử thách" description="Các bài toán đang mở, hạn chót và những gì được hỗ trợ." />
  ),
})
