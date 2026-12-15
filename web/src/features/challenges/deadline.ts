import type { ChallengeBody } from "@/api/generated"

const day = 24 * 60 * 60 * 1000

// How a challenge stands against its deadline: the words, whether it still takes ideas, and how much of its time has
// passed, from its creation to its deadline, for the progress bar.
export function deadlineOf(c: ChallengeBody, now = Date.now()) {
  const end = c.deadline ? Date.parse(c.deadline) : undefined
  const closed = c.status === "closed" || (end !== undefined && end <= now)
  if (closed) return { closed, label: "Đã đóng nhận ý tưởng", progress: 100 }
  if (end === undefined) return { closed, label: "Không có hạn", progress: undefined }

  const start = Date.parse(c.createdAt)
  const progress = end > start ? Math.min(100, Math.max(0, ((now - start) / (end - start)) * 100)) : 100
  const days = Math.ceil((end - now) / day)
  return { closed, label: days <= 1 ? "Còn hôm nay" : `Còn ${days} ngày`, progress }
}

export function formatDate(iso: string) {
  return new Date(iso).toLocaleDateString("vi-VN", { day: "numeric", month: "numeric", year: "numeric" })
}
