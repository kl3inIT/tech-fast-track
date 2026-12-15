import { cn } from "cn"
import { ZapIcon } from "lucide-react"

// The product's mark on Upvora's brand gradient (public/assets/styles/index.scss:31 @cf85aef, AGPL-3.0) with the glow
// Upvora drops under its brand (public/components/Header.scss:19).
export function BrandMark({ className }: { className?: string }) {
  return (
    <span
      className={cn(
        "flex size-8 shrink-0 items-center justify-center rounded-lg bg-(image:--brand-grad) text-brand-foreground drop-shadow-[0_3px_9px_var(--brand-glow)]",
        className,
      )}
    >
      <ZapIcon className="size-1/2" />
    </span>
  )
}
