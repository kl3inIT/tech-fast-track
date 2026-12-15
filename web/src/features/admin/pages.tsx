import { FlagIcon, LightbulbIcon, MessageSquareWarningIcon, Settings2Icon } from "lucide-react"
import type { ReactNode } from "react"

// The admin menu in the owner's words. "Perk" and "Yêu cầu perk" join it when perks are built.
export const adminPages: { title: string; url: string; icon: ReactNode }[] = [
  { title: "Ý tưởng", url: "/admin/ideas", icon: <LightbulbIcon /> },
  { title: "Báo cáo", url: "/admin/reports", icon: <MessageSquareWarningIcon /> },
  { title: "Đề bài", url: "/admin/challenges", icon: <FlagIcon /> },
  { title: "Cài đặt trang", url: "/admin/settings", icon: <Settings2Icon /> },
]
