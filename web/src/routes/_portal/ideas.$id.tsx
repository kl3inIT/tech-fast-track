import { createFileRoute, Link } from "@tanstack/react-router"
import { ArrowLeftIcon, LightbulbIcon } from "lucide-react"

import { Placeholder } from "@/features/shell/placeholder"

export const Route = createFileRoute("/_portal/ideas/$id")({
  component: () => (
    <div className="flex flex-col gap-4">
      <Link to="/" className="inline-flex w-fit items-center gap-1 text-sm text-muted-foreground hover:text-foreground">
        <ArrowLeftIcon className="size-4" />
        Tất cả ý tưởng
      </Link>
      <Placeholder icon={<LightbulbIcon />} title="Không tìm thấy ý tưởng này" />
    </div>
  ),
})
