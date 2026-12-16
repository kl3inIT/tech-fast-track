// The head of the home page, ported from Upvora public/pages/Home/Home.page.scss:62-100 @cf85aef (AGPL-3.0): the
// eyebrow (11px, bold, 0.16em, uppercase, brand; no bar before it, owner 2026-12-15), the welcome title (30px, 40px from
// lg, extra bold, 1.1 leading, -0.9px tracking) and the body (1.6 leading). The headline numbers sit in one of
// Upvora's rail panels (:137-150: 14px radius, 16px 18px padding) and count up once with magicui's number-ticker.
import { useQuery } from "@tanstack/react-query"

import { NumberTicker } from "@/components/ui/number-ticker"
import { Skeleton } from "@/components/ui/skeleton"
import { useReducedMotion } from "framer-motion"

import { siteSettingsQuery, statsQuery } from "./queries"

const defaults = {
  heroEyebrow: "Technology Fast Track",
  heroTitle: "Có ý tưởng công nghệ? Đưa nó đi nhanh hơn.",
  heroSubtitle: "Đăng ý tưởng, ghi rõ cần gì để làm, tìm người cùng làm và nhận hỗ trợ để làm thử.",
}

export function Hero() {
  const settings = useQuery(siteSettingsQuery)
  const text = settings.data ?? (settings.isError ? defaults : null)

  return (
    <section className="flex flex-col gap-6 lg:flex-row lg:items-end lg:justify-between">
      <div className="max-w-2xl">
        {text ? (
          <>
            {text.heroEyebrow && (
              <p className="mb-3 text-[11px] font-bold tracking-[0.16em] text-brand-ink uppercase">
                {text.heroEyebrow}
              </p>
            )}
            <h1 className="mb-3 font-heading text-[30px] leading-[1.1] font-extrabold tracking-[-0.9px] lg:text-[40px]">
              {text.heroTitle}
            </h1>
            {text.heroSubtitle && <p className="leading-[1.6] text-muted-foreground">{text.heroSubtitle}</p>}
          </>
        ) : (
          <div className="flex flex-col gap-3">
            <Skeleton className="h-3 w-40" />
            <Skeleton className="h-9 w-full max-w-lg" />
            <Skeleton className="h-4 w-full max-w-md" />
          </div>
        )}
      </div>
      <HeadlineNumbers />
    </section>
  )
}

function HeadlineNumbers() {
  const stats = useQuery(statsQuery)
  const items = [
    { label: "ý tưởng", value: stats.data?.ideas },
    { label: "lượt upvote", value: stats.data?.upvotes },
    { label: "người tham gia", value: stats.data?.participants },
  ]
  return (
    <dl
      className="grid shrink-0 grid-cols-3 divide-x rounded-[14px] border bg-card shadow-raise lg:min-w-96"
      data-testid="headline-numbers"
    >
      {items.map((item) => (
        <div key={item.label} className="flex flex-col gap-0.5 px-[18px] py-4">
          <dt className="order-last text-xs text-muted-foreground">{item.label}</dt>
          <dd className="font-heading text-2xl font-semibold tabular-nums">
            {item.value === undefined ? <Skeleton className="my-1 h-6 w-10" /> : <Count value={item.value} />}
          </dd>
        </div>
      ))}
    </dl>
  )
}

function Count({ value }: { value: number }) {
  const reduced = useReducedMotion()
  if (reduced || value === 0) return <span>{value.toLocaleString("vi-VN")}</span>
  return <NumberTicker value={value} className="tracking-normal text-foreground dark:text-foreground" />
}
