import { createFileRoute } from "@tanstack/react-router"
import { LightbulbIcon } from "lucide-react"

import { Placeholder } from "@/features/shell/placeholder"

// The hero's words are the owner's defaults; they move to the admin's "Cài đặt trang" when that page is built.
export const Route = createFileRoute("/_portal/")({
  component: () => (
    <div className="flex flex-col gap-8">
      <section className="flex flex-col gap-2">
        <p className="flex w-fit items-center gap-2 rounded-full bg-accent px-3 py-1 text-sm font-medium text-accent-foreground">
          <span className="size-2 rounded-full bg-(image:--brand-grad)" />
          Technology Fast Track
        </p>
        <h1 className="font-heading text-2xl font-semibold tracking-tight sm:text-3xl">
          Có ý tưởng công nghệ? Đưa nó đi nhanh hơn.
        </h1>
        <p className="max-w-2xl text-muted-foreground">
          Đăng ý tưởng, ghi rõ cần gì để làm, tìm người cùng làm và nhận hỗ trợ để làm thử.
        </p>
      </section>
      <Placeholder icon={<LightbulbIcon />} title="Chưa có ý tưởng nào. Bạn đăng ý tưởng đầu tiên nhé." />
    </div>
  ),
})
