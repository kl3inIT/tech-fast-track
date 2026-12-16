// Learned from the owner's earlier perk module, web/src/features/perk/perk-answers.ts; changed: this site fills only the
// account's email (no application or organization profile), so the fills, the option matching and the words of codes
// are left out; the limits and formats are as the server's questions.go checks them.

import type { Question } from "@/api/generated"

export type QuestionType = Question["type"]

/** What the backend takes, as `keptAnswer` checks it. */
export const answerLimits = {
  short: 200,
  long: 2000,
  url: 2048,
  number: 15,
} as const

export const formats = {
  email: /^[^\s@]+@[^\s@]+\.[^\s@]+$/,
  url: /^https?:\/\/\S+$/,
  phone: /^\+?[0-9 ().-]{6,40}$/,
  number: /^[0-9]{1,15}$/,
} as const

/** The value of a choice that stands for an answer of the person's own. */
export const OTHER = "__other__"

/**
 * What the form holds for one question: `text` for a question of one value (a choice holds its option, or
 * {@link OTHER}), `chosen` and `otherChosen` for a choices question, `other` for the typed answer of either, and
 * `ticked` for a consent.
 */
export type Held = {
  text: string
  chosen: string[]
  other: string
  otherChosen: boolean
  ticked: boolean
}

export const empty: Held = { text: "", chosen: [], other: "", otherChosen: false, ticked: false }

/** Whether a question's answer is one of its options, or several. */
export const chosen = (type: QuestionType) => type === "choice" || type === "choices"

/** What a question starts with: the account's email for the email fill, nothing else. */
export function startingHeld(question: Question, accountEmail: string | null): Held {
  const fill = question.fill ?? (question.accountEmail ? "email" : null)
  if (fill === "email" && accountEmail && question.type !== "paragraph") return { ...empty, text: accountEmail }
  return empty
}

/** The answer sent for a question, as the backend keeps it; empty text is no answer. */
export function answerOf(question: Question, held: Held): string {
  const options = question.options ?? []
  switch (question.type) {
    case "choice":
      return held.text === OTHER ? held.other.trim() : held.text
    case "choices":
      return [
        ...options.filter((option) => held.chosen.includes(option)),
        ...(held.otherChosen && held.other.trim() ? [held.other.trim()] : []),
      ].join("\n")
    case "consent":
      return held.ticked ? "yes" : ""
    case "paragraph":
      return held.text.trim()
    default:
      return held.text.trim().replace(/\s+/g, " ")
  }
}

/** The longest answer a question of this type takes. */
export function limitOf(type: QuestionType): number {
  return type === "paragraph"
    ? answerLimits.long
    : type === "url"
      ? answerLimits.url
      : type === "number"
        ? answerLimits.number
        : answerLimits.short
}

/**
 * What is wrong with one question's answer, in the words of the form; empty when nothing is. From the source's
 * `heldSchema` (perk-claim-panel.tsx:146-204).
 */
export function answerProblem(question: Question, held: Held): string {
  const required = "Bạn trả lời câu này."
  if (question.type === "consent") return question.required && !held.ticked ? "Bạn đánh dấu để đồng ý." : ""
  const ownAnswer = question.type === "choice" ? held.text === OTHER : question.type === "choices" && held.otherChosen
  if (ownAnswer && held.other.trim() === "") return "Bạn ghi câu trả lời của mình."
  if (ownAnswer && held.other.trim().length > answerLimits.short) return `Tối đa ${answerLimits.short} ký tự.`
  if (question.type === "choices")
    return question.required && held.chosen.length === 0 && !held.otherChosen ? required : ""
  if (question.type === "choice") return question.required && held.text === "" ? required : ""
  const answer = answerOf(question, held)
  if (answer === "") return question.required ? required : ""
  const max = limitOf(question.type)
  if (answer.length > max) return `Tối đa ${max} ký tự.`
  if (question.type === "email" && !formats.email.test(answer)) return "Email chưa đúng dạng."
  if (question.type === "url" && !formats.url.test(answer)) return "Link phải bắt đầu bằng http:// hoặc https://."
  if (question.type === "phone" && !formats.phone.test(answer)) return "Số điện thoại chưa đúng dạng."
  if (question.type === "number" && !formats.number.test(answer)) return "Chỉ ghi số, không dấu chấm phẩy."
  return ""
}
