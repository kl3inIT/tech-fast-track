import { createFileRoute, Link } from "@tanstack/react-router"
import { ArrowLeftIcon, TargetIcon } from "lucide-react"

import { Placeholder } from "@/features/shell/placeholder"

export const Route = createFileRoute("/_portal/challenges/$id")({
  component: () => (
    <div className="flex flex-col gap-4">
      <Link
        to="/challenges"
        className="inline-flex w-fit items-center gap-1 text-sm text-muted-foreground hover:text-foreground"
      >
        <ArrowLeftIcon className="size-4" />
        Tất cả đề bài
      </Link>
      <Placeholder icon={<TargetIcon />} title="Không tìm thấy đề bài này" />
    </div>
  ),
})
