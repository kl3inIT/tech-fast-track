import { createFileRoute } from "@tanstack/react-router"

import { Placeholder } from "@/features/shell/placeholder"

export const Route = createFileRoute("/_portal/")({
  component: () => (
    <Placeholder
      title="Ý tưởng"
      description="Đăng ý tưởng, nói bạn cần gì để làm nó, bình chọn và bình luận ý tưởng của đồng nghiệp."
    />
  ),
})
