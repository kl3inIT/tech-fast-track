import type { IdeaBody } from "@/api/generated"

export type IdeaStatus = IdeaBody["status"]

// The five statuses in the owner's words, coloured as Quackback's defaults (packages/db/src/schema/statuses.ts:48-87).
export const ideaStatuses: { value: IdeaStatus; label: string; color: string }[] = [
  { value: "new", label: "Mới", color: "var(--status-new)" },
  { value: "under_review", label: "Đang xem xét", color: "var(--status-reviewing)" },
  { value: "planned", label: "Đã lên kế hoạch", color: "var(--status-planned)" },
  { value: "in_progress", label: "Đang làm", color: "var(--status-in-progress)" },
  { value: "done", label: "Đã xong", color: "var(--status-done)" },
]

export function ideaStatusOf(value: IdeaStatus) {
  return ideaStatuses.find((s) => s.value === value) ?? ideaStatuses[0]!
}
