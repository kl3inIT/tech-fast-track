import {
  CloudIcon,
  DatabaseIcon,
  GiftIcon,
  MessageCircleIcon,
  PaletteIcon,
  WrenchIcon,
  type LucideIcon,
} from "lucide-react"

import type { PerkRequestBody } from "@/api/generated"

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

export type RequestStatus = PerkRequestBody["status"]

// The card's action and the request's state, in the owner's words (issue #1 item 6).
export const requestStatusLabels: Record<RequestStatus, string> = {
  pending: "Đang xử lý",
  approved: "Đã duyệt",
  declined: "Bị từ chối",
}
