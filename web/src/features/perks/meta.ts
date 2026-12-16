import {
  CloudIcon,
  DatabaseIcon,
  GiftIcon,
  MessageCircleIcon,
  PaletteIcon,
  WrenchIcon,
  type LucideIcon,
} from "lucide-react"

import type { PerkBody, PerkRequestBody, PerkSubmissionBody } from "@/api/generated"

// Categories are free text in admin; the owner picked one lucide icon for each known name (2026-12-16), Gift for the
// rest.
const categoryIcons: Record<string, LucideIcon> = {
  "cloud & ai": CloudIcon,
  "công cụ": WrenchIcon,
  "dữ liệu": DatabaseIcon,
  "tư vấn": MessageCircleIcon,
  "thiết kế": PaletteIcon,
  khác: GiftIcon,
}

export function categoryIcon(category: string): LucideIcon {
  return categoryIcons[category.trim().toLocaleLowerCase("vi")] ?? GiftIcon
}

export type PerkStatus = PerkBody["status"]

export const perkStatuses: { value: PerkStatus; label: string }[] = [
  { value: "active", label: "Đang mở" },
  { value: "coming_soon", label: "Sắp có" },
  { value: "archived", label: "Lưu trữ" },
]

export const perkStatusLabels: Record<PerkStatus, string> = {
  active: "Đang mở",
  coming_soon: "Sắp có",
  archived: "Lưu trữ",
}

export type RequestStatus = PerkRequestBody["status"]

// The card's action and the request's state, in the owner's words (issue #1 item 6).
export const requestStatusLabels: Record<RequestStatus, string> = {
  pending: "Đang xử lý",
  approved: "Đã duyệt",
  declined: "Bị từ chối",
}

export type RequestKind = PerkRequestBody["kind"]

export const requestKindLabels: Record<RequestKind, string> = {
  request: "Xin perk",
  preregister: "Đăng ký trước",
}

export function requestStatusLabel(request: Pick<PerkRequestBody, "status" | "kind">): string {
  if (request.status === "pending" && request.kind === "preregister") return "Đã đăng ký trước"
  return requestStatusLabels[request.status]
}

export type SubmissionStatus = PerkSubmissionBody["status"]

// A member's submission's state, in the words of issue #56's approved design.
export const submissionStatusLabels: Record<SubmissionStatus, string> = {
  pending: "Chờ duyệt",
  approved: "Đã duyệt",
  declined: "Từ chối",
}
