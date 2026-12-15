import { DatabaseIcon, PlugIcon, UsersIcon, WalletIcon, WrenchIcon, EllipsisIcon, type LucideIcon } from "lucide-react"

import type { AuthorBody, IdeaBody, NeedBody } from "@/api/generated"

export type IdeaStatus = IdeaBody["status"]
export type NeedKind = NeedBody["kind"]
export type Sort = "trending" | "top" | "new"

// The owner's words for the five statuses, coloured by Quackback's defaults (index.css --status-*).
export const statuses: { value: IdeaStatus; label: string; color: string }[] = [
  { value: "new", label: "Mới", color: "var(--status-new)" },
  { value: "under_review", label: "Đang xem xét", color: "var(--status-reviewing)" },
  { value: "planned", label: "Đã lên kế hoạch", color: "var(--status-planned)" },
  { value: "in_progress", label: "Đang làm", color: "var(--status-in-progress)" },
  { value: "done", label: "Đã xong", color: "var(--status-done)" },
]

export function statusOf(value: IdeaStatus) {
  return statuses.find((s) => s.value === value) ?? statuses[0]!
}

// One lucide icon per kind of need (owner, 2026-12-15).
export const needKinds: { value: NeedKind; label: string; icon: LucideIcon }[] = [
  { value: "data", label: "Dữ liệu", icon: DatabaseIcon },
  { value: "api", label: "API", icon: PlugIcon },
  { value: "people", label: "Người", icon: UsersIcon },
  { value: "budget", label: "Ngân sách", icon: WalletIcon },
  { value: "tools", label: "Công cụ", icon: WrenchIcon },
  { value: "other", label: "Khác", icon: EllipsisIcon },
]

export function needKindOf(value: NeedKind) {
  return needKinds.find((k) => k.value === value) ?? needKinds[needKinds.length - 1]!
}

export const sorts: Sort[] = ["trending", "top", "new"]

// An animal nickname is its emoji and its name ("🦊 Cáo Xám").
export function splitNickname(name: string): { emoji: string; rest: string } {
  const match = /^(\p{Extended_Pictographic}️?)\s*(.*)$/u.exec(name)
  return match ? { emoji: match[1]!, rest: match[2]! } : { emoji: "", rest: name }
}

export function authorLabel(author: AuthorBody): string {
  return author.name || "Ẩn danh"
}
