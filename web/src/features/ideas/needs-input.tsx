// The needs of a new idea as chips: shadcn's input-group with a select at its start (registry example
// input-group-dropdown, base-nova) to pick the kind, and the chips Quackback's composer shows for its tags
// (apps/web/src/components/public/post-card.tsx:507-508 @6ca7a1f, AGPL-3.0), each with a remove button.
import { PlusIcon, XIcon } from "lucide-react"
import { useId, useState } from "react"

import type { NeedBody } from "@/api/generated"
import { InputGroup, InputGroupAddon, InputGroupButton, InputGroupInput } from "@/components/ui/input-group"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"

import { needKindOf, needKinds, type NeedKind } from "./meta"

const MAX_NEEDS = 10

export function NeedsInput({ value, onChange }: { value: NeedBody[]; onChange: (needs: NeedBody[]) => void }) {
  const id = useId()
  const [kind, setKind] = useState<NeedKind>("data")
  const [text, setText] = useState("")

  function add() {
    const trimmed = text.trim()
    if (!trimmed || value.length >= MAX_NEEDS) return
    onChange([...value, { kind, text: trimmed.slice(0, 200) }])
    setText("")
  }

  return (
    <div className="flex flex-col gap-2">
      <label htmlFor={id} className="text-xs font-medium text-muted-foreground">
        Cần gì để làm
      </label>
      <InputGroup className="h-10 sm:h-9">
        <InputGroupAddon className="ps-1">
          <Select
            items={needKinds.map((k) => ({ value: k.value, label: k.label }))}
            value={kind}
            onValueChange={(next) => next && setKind(next as NeedKind)}
          >
            <SelectTrigger size="sm" aria-label="Loại" className="border-0 bg-muted/60 shadow-none dark:bg-muted/60">
              <SelectValue />
            </SelectTrigger>
            <SelectContent alignItemWithTrigger={false} align="start">
              {needKinds.map((k) => (
                <SelectItem key={k.value} value={k.value}>
                  <k.icon className="text-muted-foreground" />
                  {k.label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </InputGroupAddon>
        <InputGroupInput
          id={id}
          value={text}
          maxLength={200}
          disabled={value.length >= MAX_NEEDS}
          placeholder="Ví dụ: dữ liệu, API, người, ngân sách, công cụ"
          onChange={(e) => setText(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Enter" && !e.nativeEvent.isComposing) {
              e.preventDefault()
              add()
            }
          }}
        />
        <InputGroupAddon align="inline-end">
          <InputGroupButton size="icon-xs" aria-label="Thêm thứ cần" onClick={add}>
            <PlusIcon />
          </InputGroupButton>
        </InputGroupAddon>
      </InputGroup>
      {value.length > 0 && (
        <ul className="flex flex-wrap gap-1.5" aria-label="Những thứ cần">
          {value.map((need, index) => {
            const k = needKindOf(need.kind)
            return (
              <li
                key={index}
                className="inline-flex max-w-full items-center gap-1 rounded bg-muted py-0.5 ps-1.5 pe-0.5 text-xs font-medium text-foreground/80"
              >
                <k.icon className="size-3 shrink-0 text-muted-foreground" aria-label={k.label} />
                <span className="truncate">{need.text}</span>
                <button
                  type="button"
                  aria-label={`Bỏ "${need.text}"`}
                  onClick={() => onChange(value.filter((_, i) => i !== index))}
                  className="ms-0.5 flex size-5 cursor-pointer items-center justify-center rounded text-muted-foreground hover:bg-foreground/10 hover:text-foreground"
                >
                  <XIcon className="size-3" />
                </button>
              </li>
            )
          })}
        </ul>
      )}
    </div>
  )
}
