import { useInfiniteQuery } from "@tanstack/react-query"
import { createColumnHelper } from "@tanstack/react-table"
import { useMemo } from "react"

import type { ListAuditEventsResponse } from "@/api/generated"
import { listAuditEventsInfiniteOptions } from "@/api/generated/@tanstack/react-query.gen"
import { DataTable } from "@/components/data-table/data-table"
import type { DataTableFeatures } from "@/components/data-table/data-table-features"
import { Button } from "@/components/ui/button"
import { statuses } from "@/features/ideas/meta"

import { AdminPageHeader } from "./admin-page"
import { TableSkeleton } from "./ideas-page"
import { fields as settingFields } from "./settings-page"

type Event = NonNullable<ListAuditEventsResponse["items"]>[number]

const actionLabels: Record<string, string> = {
  "email_settings.change": "Đổi cài đặt email",
  "admin.grant": "Cấp quyền quản trị",
  "admin.revoke": "Bỏ quyền quản trị",
  "sign_in_code.issue": "Cấp mã đăng nhập",
  "challenge.create": "Thêm đề bài",
  "challenge.change": "Sửa đề bài",
  "challenge.delete": "Xoá đề bài",
  "challenge.change_cover": "Đổi ảnh bìa đề bài",
  "idea.change_status": "Đổi trạng thái ý tưởng",
  "content.hide": "Ẩn nội dung",
  "content.show": "Hiện lại nội dung",
  "author.reveal": "Xem người đăng",
  "report.dismiss": "Bỏ qua báo cáo",
  "site_settings.change": "Đổi cài đặt trang",
  "perk.create": "Thêm perk",
  "perk.change": "Sửa perk",
  "perk.delete": "Xoá perk",
  "perk.change_logo": "Đổi logo perk",
  "perk_request.decide": "Xử lý yêu cầu perk",
  "perk.export_requests": "Tải yêu cầu perk",
  "idea.export_ideas": "Xuất danh sách ý tưởng",
  "perk.submission_approved": "Duyệt đề xuất perk",
  "perk.submission_declined": "Từ chối đề xuất perk",
}

const settingLabels: Record<string, string> = Object.fromEntries(settingFields.map((f) => [f.name, f.label]))

const statusLabel = (v: unknown) => statuses.find((s) => s.value === v)?.label ?? String(v)

function detailOf(e: Event): string {
  const d = e.details ?? {}
  switch (e.action) {
    case "author.reveal":
      return `Lý do: ${String(d.reason ?? "")}`
    case "idea.change_status":
      return `${statusLabel(d.from)} → ${statusLabel(d.to)}`
    case "report.dismiss":
      return `${String(d.reports ?? "")} báo cáo`
    case "perk_request.decide":
      return `${d.status === "approved" ? "Đã duyệt" : "Bị từ chối"}${d.note ? ` · ${String(d.note)}` : ""}`
    case "perk.submission_declined":
      return `Lý do: ${String(d.note ?? "")}`
    case "perk.change":
      return d.status === "archived"
        ? "Lưu trữ"
        : d.status === "coming_soon"
          ? "Sắp có"
          : d.featured
            ? "Nổi bật"
            : "Đang mở"
    case "challenge.change":
      return d.status === "closed" ? "Đã đóng" : "Đang nhận ý tưởng"
    case "site_settings.change":
      return Array.isArray(d.changes)
        ? d.changes.map((c: { field?: string }) => settingLabels[c.field ?? ""] ?? c.field).join(", ")
        : ""
    default:
      return Array.isArray(d.changes) ? d.changes.map((c: { field?: string }) => c.field).join(", ") : ""
  }
}

const column = createColumnHelper<DataTableFeatures, Event>()

const columns = column.columns([
  column.accessor("occurredAt", {
    header: "Lúc",
    cell: ({ getValue }) => (
      <span className="text-muted-foreground tabular-nums">
        {new Date(getValue()).toLocaleString("vi-VN", { dateStyle: "short", timeStyle: "short" })}
      </span>
    ),
  }),
  column.accessor("actorLabel", {
    header: "Người làm",
    cell: ({ getValue }) => getValue() || "Dòng lệnh",
  }),
  column.accessor("action", {
    header: "Việc",
    cell: ({ getValue }) => <span className="font-medium">{actionLabels[getValue()] ?? getValue()}</span>,
  }),
  column.accessor("resourceLabel", {
    header: "Đối tượng",
    cell: ({ getValue }) => <span className="line-clamp-2 max-w-72 whitespace-normal">{getValue()}</span>,
  }),
  column.display({
    id: "detail",
    header: "Chi tiết",
    cell: ({ row }) => (
      <span className="line-clamp-2 max-w-80 whitespace-normal text-muted-foreground">{detailOf(row.original)}</span>
    ),
  }),
])

// "Nhật ký": what admins did, the latest first, as Quackback's audit log page lists its feed
// (apps/web/src/components/admin/settings/security/audit-log-page.tsx): when, who, what, on what, and the details.
export function AdminAuditPage() {
  const events = useInfiniteQuery({
    ...listAuditEventsInfiniteOptions({ query: { limit: 100 } }),
    // Every admin page writes audit rows, so the trail refetches each time it opens rather than after 30 s.
    staleTime: 0,
    initialPageParam: undefined as unknown as string,
    getNextPageParam: (last) => last.nextCursor || undefined,
  })
  const rows = useMemo(() => events.data?.pages.flatMap((p) => p.items ?? []) ?? [], [events.data])

  return (
    <div className="flex flex-col gap-4">
      <AdminPageHeader title="Nhật ký" description="Mọi việc quản trị viên đã làm, kể cả mỗi lần xem người đăng." />
      {events.isPending ? (
        <TableSkeleton />
      ) : (
        <DataTable columns={columns} data={rows} getRowId={(e) => e.id} emptyText="Chưa có việc nào." />
      )}
      {events.hasNextPage && (
        <Button
          variant="outline"
          className="self-center"
          disabled={events.isFetchingNextPage}
          onClick={() => void events.fetchNextPage()}
        >
          Tải thêm
        </Button>
      )}
    </div>
  )
}
