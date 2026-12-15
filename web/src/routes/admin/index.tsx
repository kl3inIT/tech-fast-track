import { createFileRoute } from "@tanstack/react-router"

export const Route = createFileRoute("/admin/")({
  component: () => (
    <>
      <div className="grid auto-rows-min gap-4 md:grid-cols-3">
        <div className="aspect-video rounded-xl bg-muted/50" />
        <div className="aspect-video rounded-xl bg-muted/50" />
        <div className="aspect-video rounded-xl bg-muted/50" />
      </div>
      <div className="flex min-h-[60vh] flex-1 items-center justify-center rounded-xl bg-muted/50 text-sm text-muted-foreground md:min-h-min">
        Trạng thái ý tưởng, báo cáo, nội dung bị ẩn và thử thách sẽ được quản lý ở đây.
      </div>
    </>
  ),
})
