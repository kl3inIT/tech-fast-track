// Copied from Quackback apps/web/src/components/ui/time-ago.tsx:62-77 and :124-145 @6ca7a1f (AGPL-3.0); changed:
// Vietnamese only, no server render to reconcile.
import { useEffect, useState } from "react"

const SECOND = 1000
const MINUTE = 60 * SECOND
const HOUR = 60 * MINUTE
const DAY = 24 * HOUR
const YEAR = 365.25 * DAY
const MONTH = YEAR / 12

const formatter = new Intl.RelativeTimeFormat("vi", { numeric: "always" })

function relativeParts(ms: number): [number, Intl.RelativeTimeFormatUnit] | null {
  const abs = Math.abs(ms)
  const count = (unit: number) => Math.sign(ms) * Math.max(1, Math.round(abs / unit))
  if (abs < 45 * SECOND) return null
  if (abs < 45 * MINUTE) return [count(MINUTE), "minute"]
  if (abs < 22 * HOUR) return [count(HOUR), "hour"]
  if (abs < 26 * DAY) return [count(DAY), "day"]
  if (abs < 320 * DAY) return [count(MONTH), "month"]
  return [count(YEAR), "year"]
}

export function timeAgo(date: string): string {
  const parts = relativeParts(new Date(date).getTime() - Date.now())
  return parts ? formatter.format(...parts) : "vừa xong"
}

export function TimeAgo({ date, className }: { date: string; className?: string }) {
  const [, setTick] = useState(0)
  useEffect(() => {
    const interval = setInterval(() => setTick((n) => n + 1), 60_000)
    return () => clearInterval(interval)
  }, [])
  const label = timeAgo(date)
  return (
    <time dateTime={date} title={new Date(date).toLocaleString("vi-VN")} className={className}>
      {label}
    </time>
  )
}
