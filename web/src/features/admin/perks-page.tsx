import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { Link } from "@tanstack/react-router"
import { createColumnHelper } from "@tanstack/react-table"
import { PlusIcon } from "lucide-react"
import { useState } from "react"
import { toast } from "sonner"

import { messageOf } from "@/api/client"
import { deletePerk, updatePerk, type AdminPerkBody } from "@/api/generated"
import { listAdminPerksOptions, listPerkSubmissionsOptions } from "@/api/generated/@tanstack/react-query.gen"
import { DataTable } from "@/components/data-table/data-table"
import type { DataTableFeatures } from "@/components/data-table/data-table-features"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from "@/components/ui/sheet"
import { Switch } from "@/components/ui/switch"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { perkStatuses, perkStatusLabels, type PerkStatus } from "@/features/perks/meta"
import { PerkLogo } from "@/features/perks/perk-logo"

import { AdminPageHeader } from "./admin-page"
import { TableSkeleton } from "./ideas-page"
import { PerkForm } from "./perk-form"
import { PerkSubmissionsQueue, type SubmissionFilter } from "./perk-submissions-queue"
import { ConfirmButton } from "./reports-page"

const column = createColumnHelper<DataTableFeatures, AdminPerkBody>()

// "Perk" in admin, as "Đề bài" is (challenges-page.tsx): every perk in the shared data table, a side sheet with the
// form to add or change one, and archiving or deleting behind an alert-dialog. Every change refreshes the admin list
// and the public one, so no screen shows a stale perk (the cache fixes of PR #9). A second tab holds members'
// submissions waiting for review, its count beside its name as Fider's moderation indicator shows one
// (public/components/ModerationIndicator.tsx:50-60 @db16d31); an approved one's "Sửa perk" opens the perk's form here
// (?edit=).
export function AdminPerksPage({
  tab,
  submissionStatus,
  editId,
  onTabChange,
  onSubmissionStatusChange,
  onEdit,
}: {
  tab: "perks" | "submissions"
  submissionStatus: SubmissionFilter
  editId?: string
  onTabChange: (tab: "perks" | "submissions") => void
  onSubmissionStatusChange: (status: SubmissionFilter) => void
  onEdit: (perkId: string | undefined) => void
}) {
  const perks = useQuery(listAdminPerksOptions())
  const waiting = useQuery(listPerkSubmissionsOptions({ query: { status: "pending" } }))
  const waitingCount = waiting.data?.items?.length ?? 0
  const [chosen, setChosen] = useState<AdminPerkBody | "new" | null>(null)
  const linked = editId ? (perks.data?.items ?? []).find((p) => p.id === editId) : undefined
  const editing = chosen ?? linked ?? null
  const setEditing = (next: AdminPerkBody | "new" | null) => {
    setChosen(next)
    if (next === null && editId) onEdit(undefined)
  }
  const queryClient = useQueryClient()
  const refresh = () => {
    for (const _id of ["listAdminPerks", "listPerkRequests", "listPerkSubmissions", "getPerk"])
      void queryClient.invalidateQueries({ queryKey: [{ _id }] })
    void queryClient.invalidateQueries({ queryKey: ["perks"] })
  }

  const setStatus = useMutation({
    mutationFn: async ({ p, status }: { p: AdminPerkBody; status: AdminPerkBody["status"] }) =>
      (
        await updatePerk({
          path: { perkId: p.id },
          body: {
            name: p.name,
            offer: p.offer,
            category: p.category,
            description: p.description,
            steps: p.steps,
            about: p.about,
            terms: p.terms,
            termsUrl: p.termsUrl,
            sortOrder: p.sortOrder,
            featured: status === "active" && p.featured,
            status,
            preregister: p.preregister,
          },
        })
      ).data,
    onSuccess: (p) => {
      toast.success(`Đã chuyển perk sang ${perkStatusLabels[p.status]}`)
      refresh()
    },
    onError: (error) => toast.error(messageOf(error)),
  })
  const setPreregister = useMutation({
    mutationFn: async ({ p, preregister }: { p: AdminPerkBody; preregister: boolean }) =>
      (
        await updatePerk({
          path: { perkId: p.id },
          body: {
            name: p.name,
            offer: p.offer,
            category: p.category,
            description: p.description,
            steps: p.steps,
            about: p.about,
            terms: p.terms,
            termsUrl: p.termsUrl,
            sortOrder: p.sortOrder,
            featured: p.featured,
            status: p.status,
            preregister,
          },
        })
      ).data,
    onSuccess: (p) => {
      toast.success(p.preregister ? "Đã bật đăng ký trước" : "Đã tắt đăng ký trước")
      refresh()
    },
    onError: (error) => toast.error(messageOf(error)),
  })
  const remove = useMutation({
    mutationFn: async (p: AdminPerkBody) => {
      await deletePerk({ path: { perkId: p.id } })
    },
    onSuccess: () => {
      toast.success("Đã xoá perk")
      refresh()
    },
    onError: (error) => toast.error(messageOf(error)),
  })

  const columns = column.columns([
    column.accessor("name", {
      header: "Perk",
      cell: ({ row }) => {
        const p = row.original
        return (
          <div className="flex min-w-56 items-center gap-3 whitespace-normal">
            <PerkLogo perk={p} />
            <div className="flex min-w-0 flex-col gap-0.5">
              <span className="line-clamp-2 font-medium">{p.name}</span>
              {p.offer && <span className="text-xs text-muted-foreground">{p.offer}</span>}
            </div>
          </div>
        )
      },
    }),
    column.accessor("category", {
      header: "Nhóm",
      cell: ({ getValue }) => getValue() || <span className="text-muted-foreground">Chưa có</span>,
    }),
    column.display({
      id: "status",
      header: "Trạng thái",
      cell: ({ row }) => {
        const p = row.original
        return (
          <div className="flex flex-wrap items-center gap-2">
            <Select
              items={perkStatuses}
              value={p.status}
              disabled={setStatus.isPending}
              onValueChange={(v) => v && v !== p.status && setStatus.mutate({ p, status: v as PerkStatus })}
            >
              <SelectTrigger className="h-10 w-36 sm:h-8" aria-label={`Trạng thái của "${p.name}"`}>
                <SelectValue>{(value: PerkStatus) => <PerkStatusBadge status={value} />}</SelectValue>
              </SelectTrigger>
              <SelectContent>
                {perkStatuses.map((s) => (
                  <SelectItem key={s.value} value={s.value}>
                    <PerkStatusBadge status={s.value} />
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            {p.featured && <Badge>Nổi bật</Badge>}
            {p.status === "coming_soon" && (
              <div className="inline-flex items-center gap-2">
                <Switch
                  id={`preregister-${p.id}`}
                  size="sm"
                  checked={p.preregister}
                  disabled={setPreregister.isPending}
                  onCheckedChange={(checked) => setPreregister.mutate({ p, preregister: checked })}
                />
                <label htmlFor={`preregister-${p.id}`} className="cursor-pointer text-xs text-muted-foreground">
                  Cho đăng ký trước
                </label>
              </div>
            )}
          </div>
        )
      },
    }),
    column.accessor("pendingRequests", {
      header: "Chờ duyệt",
      cell: ({ row }) =>
        row.original.pendingRequests > 0 ? (
          <Link
            to="/admin/perk-requests"
            search={{ status: "pending" }}
            className="tabular-nums underline-offset-4 hover:underline"
          >
            {row.original.pendingRequests}
          </Link>
        ) : (
          <span className="text-muted-foreground tabular-nums">0</span>
        ),
    }),
    column.display({
      id: "actions",
      header: () => <span className="sr-only">Thao tác</span>,
      cell: ({ row }) => {
        const p = row.original
        return (
          <div className="flex justify-end gap-2">
            <Button variant="outline" size="sm" onClick={() => setEditing(p)}>
              Sửa
            </Button>
            <ConfirmButton
              label="Xoá"
              variant="destructive"
              title="Xoá perk này?"
              description="Chỉ xoá được perk chưa ai xin. Perk đã có yêu cầu thì bạn lưu trữ."
              pending={remove.isPending}
              onConfirm={() => remove.mutateAsync(p)}
            />
          </div>
        )
      },
    }),
  ])

  const current = editing === "new" ? undefined : (editing ?? undefined)
  return (
    <div className="flex flex-col gap-4">
      <AdminPageHeader
        title="Perk"
        description="Perk hiện ở trang Perk. Người đã đăng nhập xin perk, bạn duyệt ở mục Yêu cầu perk."
        action={
          <Button onClick={() => setEditing("new")}>
            <PlusIcon data-icon="inline-start" />
            Thêm perk
          </Button>
        }
      />
      <Tabs value={tab} onValueChange={(v) => onTabChange(v === "submissions" ? "submissions" : "perks")}>
        <TabsList>
          <TabsTrigger value="perks" className="px-3">
            Perk
          </TabsTrigger>
          <TabsTrigger value="submissions" className="px-3">
            Đề xuất chờ duyệt
            {waitingCount > 0 && (
              <Badge variant="secondary" className="tabular-nums" data-testid="pending-submissions">
                {waitingCount}
              </Badge>
            )}
          </TabsTrigger>
        </TabsList>
        <TabsContent value="perks">
          {perks.isPending ? (
            <TableSkeleton />
          ) : (
            <DataTable
              columns={columns}
              data={perks.data?.items ?? []}
              getRowId={(p) => p.id}
              emptyText="Chưa có perk nào. Bạn thêm perk đầu tiên nhé."
            />
          )}
        </TabsContent>
        <TabsContent value="submissions">
          <PerkSubmissionsQueue
            status={submissionStatus}
            onStatusChange={onSubmissionStatusChange}
            onEditPerk={(perkId) => {
              setChosen(null)
              onEdit(perkId)
            }}
          />
        </TabsContent>
      </Tabs>
      <Sheet open={editing !== null} onOpenChange={(open) => !open && setEditing(null)}>
        <SheetContent className="overflow-y-auto data-[side=right]:w-full data-[side=right]:sm:max-w-lg">
          <SheetHeader>
            <SheetTitle>{current ? "Sửa perk" : "Thêm perk"}</SheetTitle>
            <SheetDescription>Mọi người thấy perk ngay khi bạn lưu.</SheetDescription>
          </SheetHeader>
          <div className="px-4 pb-6">
            {editing !== null && (
              <PerkForm key={current?.id ?? "new"} perk={current} onSaved={() => setEditing(null)} />
            )}
          </div>
        </SheetContent>
      </Sheet>
    </div>
  )
}

function PerkStatusBadge({ status }: { status: PerkStatus }) {
  return <Badge variant={status === "archived" ? "secondary" : "outline"}>{perkStatusLabels[status]}</Badge>
}
