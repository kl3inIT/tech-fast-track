import { Placeholder } from "@/features/shell/placeholder"

import { adminPages } from "./pages"

// An admin page that is not built yet.
export function AdminPlaceholder({ url }: { url: string }) {
  const page = adminPages.find((p) => p.url === url)!
  return <Placeholder icon={page.icon} title={page.title} description="Trang này đang được làm." />
}
