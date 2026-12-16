// The questions of a perk, each drawn by its type. Learned from the owner's earlier perk module,
// web/src/features/perk/perk-claim-panel.tsx:80-113 (inputOf), :250-398 (ownAnswer,
// questionField); changed: shadcn fields of this site instead of the source's form kit, held in React state.

import type { Question } from "@/api/generated"
import { Checkbox } from "@/components/ui/checkbox"
import {
  Combobox,
  ComboboxContent,
  ComboboxEmpty,
  ComboboxInput,
  ComboboxItem,
  ComboboxList,
} from "@/components/ui/combobox"
import { Field, FieldDescription, FieldError, FieldLabel, FieldSet, FieldLegend } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Textarea } from "@/components/ui/textarea"

import { countryOptions } from "./countries"
import { answerLimits, type Held, OTHER } from "./perk-answers"

type Option = { value: string; label: string }

/** The input of a question of one line: its keyboard, what the browser may fill it with, its limit. */
function inputOf(question: Question): React.ComponentProps<"input"> {
  switch (question.type) {
    case "email":
      return { type: "email", inputMode: "email", autoComplete: "email", maxLength: answerLimits.short }
    case "url":
      return { type: "url", inputMode: "url", autoComplete: "url", maxLength: answerLimits.url }
    case "phone":
      return { type: "tel", inputMode: "tel", autoComplete: "tel", maxLength: 40 }
    case "number":
      return { inputMode: "numeric", maxLength: answerLimits.number }
    default:
      return { maxLength: answerLimits.short }
  }
}

function Label({ id, question }: { id: string; question: Question }) {
  return (
    <FieldLabel htmlFor={id}>
      {question.label}
      {question.required && (
        <span aria-hidden className="text-destructive">
          *
        </span>
      )}
    </FieldLabel>
  )
}

function OptionCombobox({
  id,
  options,
  value,
  placeholder,
  invalid,
  onChange,
}: {
  id: string
  options: Option[]
  value: string
  placeholder: string
  invalid: boolean
  onChange: (value: string) => void
}) {
  const selected = options.find((o) => o.value === value) ?? null
  return (
    <Combobox
      items={options}
      value={selected}
      onValueChange={(next: Option | null) => onChange(next?.value ?? "")}
      itemToStringLabel={(item: Option) => item.label}
      isItemEqualToValue={(item: Option, v: Option) => item.value === v.value}
    >
      <ComboboxInput
        id={id}
        placeholder={placeholder}
        className="h-10 w-full sm:h-8"
        aria-invalid={invalid || undefined}
      />
      <ComboboxContent>
        <ComboboxEmpty>Không tìm thấy.</ComboboxEmpty>
        <ComboboxList>
          {(item: Option) => (
            <ComboboxItem key={item.value} value={item}>
              {item.label}
            </ComboboxItem>
          )}
        </ComboboxList>
      </ComboboxContent>
    </Combobox>
  )
}

/** One question with its answer and, once shown, what is wrong with it. */
export function QuestionField({
  question,
  held,
  problem,
  onChange,
}: {
  question: Question
  held: Held
  problem: string
  onChange: (held: Held) => void
}) {
  const id = `perk-q-${question.id}`
  const invalid = problem !== ""
  const help = question.help ? <FieldDescription>{question.help}</FieldDescription> : null
  const error = <FieldError>{problem}</FieldError>
  const options = question.options ?? []
  const set = (patch: Partial<Held>) => onChange({ ...held, ...patch })

  const ownAnswer = (
    <Field data-invalid={invalid || undefined}>
      <FieldLabel htmlFor={`${id}-other`}>Câu trả lời khác cho “{question.label}”</FieldLabel>
      <Input
        id={`${id}-other`}
        className="h-10 sm:h-8"
        maxLength={answerLimits.short}
        value={held.other}
        onChange={(e) => set({ other: e.target.value })}
        aria-invalid={invalid || undefined}
      />
    </Field>
  )

  switch (question.type) {
    case "paragraph":
      return (
        <Field data-invalid={invalid || undefined}>
          <Label id={id} question={question} />
          <Textarea
            id={id}
            rows={3}
            maxLength={answerLimits.long}
            value={held.text}
            onChange={(e) => set({ text: e.target.value })}
            aria-invalid={invalid || undefined}
          />
          {help}
          {error}
        </Field>
      )
    case "country":
      return (
        <Field data-invalid={invalid || undefined}>
          <Label id={id} question={question} />
          <OptionCombobox
            id={id}
            options={countryOptions}
            value={held.text}
            placeholder="Chọn quốc gia"
            invalid={invalid}
            onChange={(text) => set({ text })}
          />
          {help}
          {error}
        </Field>
      )
    case "choice": {
      const items: Option[] = [
        ...options.map((o) => ({ value: o, label: o })),
        ...(question.other ? [{ value: OTHER, label: "Khác" }] : []),
      ]
      return (
        <div className="flex flex-col gap-3">
          <Field data-invalid={invalid || undefined}>
            <Label id={id} question={question} />
            {/* A list too long to read whole is searched as it is typed. */}
            {items.length > 12 ? (
              <OptionCombobox
                id={id}
                options={items}
                value={held.text}
                placeholder="Chọn một"
                invalid={invalid}
                onChange={(text) => set({ text })}
              />
            ) : (
              <Select items={items} value={held.text || null} onValueChange={(v) => set({ text: (v as string) ?? "" })}>
                <SelectTrigger id={id} className="h-10 w-full sm:h-8" aria-invalid={invalid || undefined}>
                  <SelectValue placeholder="Chọn một" />
                </SelectTrigger>
                <SelectContent>
                  {items.map((o) => (
                    <SelectItem key={o.value} value={o.value}>
                      {o.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            )}
            {help}
            {held.text !== OTHER && error}
          </Field>
          {held.text === OTHER && (
            <>
              {ownAnswer}
              {error}
            </>
          )}
        </div>
      )
    }
    case "choices":
      return (
        <FieldSet data-invalid={invalid || undefined} className="gap-3">
          <FieldLegend variant="label">
            {question.label}
            {question.required && (
              <span aria-hidden className="text-destructive">
                {" "}
                *
              </span>
            )}
          </FieldLegend>
          {help}
          <div className="flex flex-col gap-2">
            {options.map((option, i) => (
              <Field key={option} orientation="horizontal">
                <Checkbox
                  id={`${id}-${i}`}
                  checked={held.chosen.includes(option)}
                  onCheckedChange={(checked) =>
                    set({ chosen: checked ? [...held.chosen, option] : held.chosen.filter((c) => c !== option) })
                  }
                />
                <FieldLabel htmlFor={`${id}-${i}`} className="font-normal">
                  {option}
                </FieldLabel>
              </Field>
            ))}
            {question.other && (
              <Field orientation="horizontal">
                <Checkbox
                  id={`${id}-other-chosen`}
                  checked={held.otherChosen}
                  onCheckedChange={(checked) => set({ otherChosen: checked === true })}
                />
                <FieldLabel htmlFor={`${id}-other-chosen`} className="font-normal">
                  Khác
                </FieldLabel>
              </Field>
            )}
          </div>
          {held.otherChosen && ownAnswer}
          {error}
        </FieldSet>
      )
    case "consent":
      return (
        <Field data-invalid={invalid || undefined} className="gap-1.5">
          <Field orientation="horizontal">
            <Checkbox
              id={id}
              checked={held.ticked}
              onCheckedChange={(checked) => set({ ticked: checked === true })}
              aria-invalid={invalid || undefined}
            />
            <Label id={id} question={question} />
          </Field>
          {help}
          {error}
        </Field>
      )
    default:
      return (
        <Field data-invalid={invalid || undefined}>
          <Label id={id} question={question} />
          <Input
            id={id}
            className="h-10 sm:h-8"
            value={held.text}
            onChange={(e) => set({ text: e.target.value })}
            aria-invalid={invalid || undefined}
            {...inputOf(question)}
          />
          {help}
          {error}
        </Field>
      )
  }
}
