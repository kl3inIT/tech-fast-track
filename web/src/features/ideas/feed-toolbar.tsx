// Copied from Quackback apps/web/src/components/public/feedback/feedback-toolbar.tsx @6ca7a1f (AGPL-3.0); changed:
// shadcn's toggle-group for the sort pills and input-group for the search, lucide's Flame, TrendingUp and Clock for
// heroicons' (owner, 2026-12-15), the owner's words, no "Best match" sort and no hand-off between feeds.
import { ClockIcon, FlameIcon, SearchIcon, TrendingUpIcon, XIcon } from "lucide-react"
import { useEffect, useRef, useState, type ReactNode } from "react"

import { InputGroup, InputGroupAddon, InputGroupButton, InputGroupInput } from "@/components/ui/input-group"
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group"

import type { Sort } from "./meta"

const SORT_OPTIONS = [
  { value: "trending", label: "Nổi bật", icon: FlameIcon },
  { value: "top", label: "Nhiều upvote", icon: TrendingUpIcon },
  { value: "new", label: "Mới nhất", icon: ClockIcon },
] as const

type FeedToolbarProps = {
  sort: Sort
  onSortChange: (sort: Sort) => void
  search: string
  onSearchChange: (search: string) => void
  /** Rendered after the search (the Filter button on a phone). */
  filterButton?: ReactNode
}

export function FeedToolbar({ sort, onSortChange, search, onSearchChange, filterButton }: FeedToolbarProps) {
  const [searchValue, setSearchValue] = useState(search)
  // The last query this field applied: when the URL catches up to it the field keeps what was typed meanwhile; any
  // other change (Back, a cleared filter) replaces the field.
  const appliedRef = useRef(search.trim())
  const onSearchChangeRef = useRef(onSearchChange)
  useEffect(() => {
    onSearchChangeRef.current = onSearchChange
  })
  useEffect(() => {
    if (search.trim() === appliedRef.current) return
    appliedRef.current = search.trim()
    setSearchValue(search)
  }, [search])
  useEffect(() => {
    const query = searchValue.trim()
    if (query === appliedRef.current) return
    const timeoutId = setTimeout(() => {
      appliedRef.current = query
      onSearchChangeRef.current(query)
    }, 300)
    return () => clearTimeout(timeoutId)
  }, [searchValue])

  function handleClearSearch() {
    setSearchValue("")
    appliedRef.current = ""
    onSearchChange("")
  }

  return (
    <div className="flex flex-wrap items-center gap-x-3 gap-y-2 sm:gap-x-4">
      <ToggleGroup
        aria-label="Sắp xếp"
        value={[sort]}
        onValueChange={(values) => {
          const next = values[0] as Sort | undefined
          if (next) onSortChange(next)
        }}
        spacing={1}
        className="min-w-0"
      >
        {SORT_OPTIONS.map((option) => (
          <ToggleGroupItem
            key={option.value}
            value={option.value}
            className="h-9 cursor-pointer gap-1.5 rounded-full px-2.5 text-sm font-normal text-muted-foreground hover:bg-muted/50 hover:text-foreground aria-pressed:bg-muted aria-pressed:font-medium aria-pressed:text-foreground sm:h-8 sm:px-3 [&[aria-pressed=true]_svg]:text-brand-ink"
          >
            <option.icon className="size-3.5" />
            {option.label}
          </ToggleGroupItem>
        ))}
      </ToggleGroup>

      <div className="flex min-w-0 flex-1 basis-44 items-center gap-2 sm:ms-auto sm:max-w-xs">
        <InputGroup className="h-11 rounded-full bg-card lg:h-8">
          <InputGroupAddon>
            <SearchIcon />
          </InputGroupAddon>
          <InputGroupInput
            type="search"
            aria-label="Tìm ý tưởng"
            placeholder="Tìm ý tưởng"
            value={searchValue}
            onChange={(e) => setSearchValue(e.target.value)}
            className="[&::-webkit-search-cancel-button]:hidden"
          />
          {searchValue && (
            <InputGroupAddon align="inline-end">
              <InputGroupButton
                size="icon-xs"
                className="rounded-full"
                aria-label="Xoá tìm kiếm"
                onClick={handleClearSearch}
              >
                <XIcon />
              </InputGroupButton>
            </InputGroupAddon>
          )}
        </InputGroup>
        {filterButton}
      </div>
    </div>
  )
}
