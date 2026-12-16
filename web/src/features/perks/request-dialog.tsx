import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { useDeferredValue, useState } from "react"
import { toast } from "sonner"

import { messageOf, problemOf } from "@/api/client"
import { listIdeas, requestPerk, type PerkBody, type PerkRequestBody, type Question } from "@/api/generated"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Combobox,
  ComboboxContent,
  ComboboxEmpty,
  ComboboxInput,
  ComboboxItem,
  ComboboxList,
} from "@/components/ui/combobox"
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { Field, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Textarea } from "@/components/ui/textarea"
import { useMe } from "@/features/auth/session"
import { cn } from "@/lib/utils"

import { requestStatusLabel } from "./meta"
import { answerOf, answerProblem, empty, type Held, OTHER, startingHeld } from "./perk-answers"
import { statusText } from "./perk-card"
import { PerkLogo } from "./perk-logo"
import { QuestionField } from "./perk-questions"
import { PerkSteps } from "./perk-steps"
import { myPerkRequestsQuery, perksQuery } from "./queries"

type IdeaOption = { value: string; label: string }

// The offer detail of issue #1's "Perks" row, laid out as the prototype's dialog (docs/prototype.html:298-318): logo
// and name, the offer large, "Cách nhận", then the form, which asks the perk's questions after the idea and the purpose
// (perk-questions.tsx). Once the caller has a request for the perk, its state and the
// admin's note take the form's place; after a decline the form follows them, to ask again.
export function PerkRequestDialog({
  perk,
  request,
  onOpenChange,
}: {
  perk: PerkBody | null
  request?: PerkRequestBody
  onOpenChange: (open: boolean) => void
}) {
  return (
    <Dialog open={perk !== null} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[calc(100svh-2rem)] gap-5 overflow-y-auto p-6 sm:max-w-lg">
        {perk && (
          <>
            <DialogHeader className="flex-row items-center gap-3 text-left">
              <PerkLogo perk={perk} />
              <div className="flex min-w-0 flex-col gap-0.5">
                <div className="flex flex-wrap items-center gap-2">
                  <DialogTitle>{perk.name}</DialogTitle>
                  {perk.status === "coming_soon" && <Badge variant="outline">Sắp có</Badge>}
                </div>
                {perk.category && <DialogDescription>{perk.category}</DialogDescription>}
              </div>
            </DialogHeader>
            {(perk.offer || perk.description) && (
              <div className="flex flex-col gap-1">
                {perk.offer && (
                  <p className="font-heading text-2xl leading-tight font-semibold tracking-tight">{perk.offer}</p>
                )}
                {perk.description && <p className="text-muted-foreground">{perk.description}</p>}
              </div>
            )}
            {(perk.steps ?? []).length > 0 && (
              <section className="flex flex-col gap-2">
                <h3 className="font-medium">Cách nhận</h3>
                <PerkSteps steps={perk.steps ?? []} />
              </section>
            )}
            {perk.status === "coming_soon" && !perk.preregister ? (
              <>
                {request && <RequestState request={request} />}
                <Button variant="outline" size="lg" className="h-10 w-full" disabled>
                  Sắp mở
                </Button>
              </>
            ) : (
              <>
                {request && <RequestState request={request} />}
                {(!request || request.status === "declined") && (
                  <RequestForm
                    key={perk.id}
                    perk={perk}
                    again={request?.status === "declined"}
                    onSent={() => onOpenChange(false)}
                  />
                )}
              </>
            )}
          </>
        )}
      </DialogContent>
    </Dialog>
  )
}

function RequestState({ request }: { request: PerkRequestBody }) {
  return (
    <output className="flex flex-col gap-1 rounded-lg bg-muted/60 px-3 py-2.5">
      <span className={cn("font-medium", statusText[request.status])}>{requestStatusLabel(request)}</span>
      {request.idea && <span className="text-muted-foreground">Cho ý tưởng: {request.idea.title}</span>}
      {request.adminNote && <span>Ghi chú: {request.adminNote}</span>}
    </output>
  )
}

function RequestForm({ perk, again, onSent }: { perk: PerkBody; again: boolean; onSent: () => void }) {
  const queryClient = useQueryClient()
  const [idea, setIdea] = useState<IdeaOption | null>(null)
  const [search, setSearch] = useState("")
  const q = useDeferredValue(search.trim())
  const [purpose, setPurpose] = useState("")
  const [error, setError] = useState("")
  const me = useMe()
  const questions = (perk.questions ?? []).filter((q) => q.id)
  const [held, setHeld] = useState<Record<string, Held>>(() =>
    Object.fromEntries(questions.map((q) => [q.id, startingHeld(q, me.data?.email ?? null)])),
  )
  const [checked, setChecked] = useState(false)
  const [answersError, setAnswersError] = useState("")
  const problems = Object.fromEntries(questions.map((q) => [q.id, answerProblem(q, held[q.id] ?? empty)]))

  // The server searches every visible idea, as the feed's search does; the list shows the top 20 that match.
  const ideas = useQuery({
    queryKey: ["perks", "idea-options", q],
    queryFn: async () => (await listIdeas({ query: { sort: "top", limit: 20, ...(q && { q }) } })).data.items ?? [],
    staleTime: 30_000,
  })
  const options: IdeaOption[] = (ideas.data ?? []).map((i) => ({ value: i.id, label: i.title }))
  if (idea && !options.some((o) => o.value === idea.value)) options.unshift(idea)

  const send = useMutation({
    mutationFn: async () =>
      (
        await requestPerk({
          path: { perkId: perk.id },
          body: {
            purpose: purpose.trim(),
            ...(idea && { ideaId: idea.value }),
            ...(questions.length > 0 && {
              answers: Object.fromEntries(
                questions.map((q) => [q.id, answerOf(q, held[q.id] ?? empty)] as const).filter(([, a]) => a !== ""),
              ),
            }),
          },
        })
      ).data,
    onSuccess: (created) => {
      queryClient.setQueryData<PerkRequestBody[]>(myPerkRequestsQuery.queryKey, (old) => [created, ...(old ?? [])])
      void queryClient.invalidateQueries({ queryKey: myPerkRequestsQuery.queryKey })
      void queryClient.invalidateQueries({ queryKey: perksQuery.queryKey })
      const preregister = perk.status === "coming_soon"
      toast.success(
        preregister
          ? "Đã đăng ký trước. Bạn sẽ nhận email khi có kết quả."
          : "Đã gửi yêu cầu. Bạn sẽ nhận email khi có kết quả.",
      )
      onSent()
    },
    onError: (err) =>
      problemOf(err).code === "PERK_ANSWERS_NOT_VALID" ? setAnswersError(messageOf(err)) : setError(messageOf(err)),
  })

  return (
    <form
      noValidate
      className="flex flex-col gap-4"
      onSubmit={(event) => {
        event.preventDefault()
        setChecked(true)
        setAnswersError("")
        const purposeMissing = !purpose.trim()
        setError(purposeMissing ? "Bạn ghi ngắn bạn sẽ dùng perk để làm gì." : "")
        const firstWrong = questions.find((q) => problems[q.id])
        if (purposeMissing || firstWrong) {
          const target = purposeMissing ? "perk-purpose" : focusTargetId(firstWrong!, held[firstWrong!.id] ?? empty)
          document.getElementById(target)?.focus()
          return
        }
        send.mutate()
      }}
    >
      <FieldGroup className="gap-4">
        <Field>
          <FieldLabel htmlFor="perk-idea">Dùng cho ý tưởng nào</FieldLabel>
          <Combobox
            items={options}
            value={idea}
            onValueChange={(next) => setIdea(next)}
            onInputValueChange={(value) => setSearch(value)}
            filter={null}
            itemToStringLabel={(item) => item.label}
            isItemEqualToValue={(item, value) => item.value === value.value}
          >
            <ComboboxInput
              id="perk-idea"
              placeholder="Không bắt buộc. Gõ để tìm ý tưởng"
              className="h-10 w-full sm:h-8"
              showClear={idea !== null}
            />
            <ComboboxContent>
              <ComboboxEmpty>Không tìm thấy ý tưởng nào khớp.</ComboboxEmpty>
              <ComboboxList>
                {(item: IdeaOption) => (
                  <ComboboxItem key={item.value} value={item}>
                    <span className="line-clamp-2">{item.label}</span>
                  </ComboboxItem>
                )}
              </ComboboxList>
            </ComboboxContent>
          </Combobox>
        </Field>
        <Field data-invalid={error ? true : undefined}>
          <FieldLabel htmlFor="perk-purpose">Bạn sẽ dùng để làm gì</FieldLabel>
          <Textarea
            id="perk-purpose"
            rows={3}
            maxLength={1000}
            placeholder="Ví dụ: chạy thử 2 tuần với 50 người dùng nội bộ"
            value={purpose}
            onChange={(e) => setPurpose(e.target.value)}
            aria-invalid={error ? true : undefined}
          />
          <FieldError>{error}</FieldError>
        </Field>
        {questions.map((q) => (
          <QuestionField
            key={q.id}
            question={q}
            held={held[q.id] ?? empty}
            problem={checked ? problems[q.id]! : ""}
            onChange={(next) => setHeld((h) => ({ ...h, [q.id]: next }))}
          />
        ))}
      </FieldGroup>
      {answersError && <FieldError>{answersError}</FieldError>}
      <Button type="submit" size="lg" className="h-10 w-full" disabled={send.isPending}>
        {again ? "Xin lại" : perk.status === "coming_soon" ? "Đăng ký trước" : "Xin perk"}
      </Button>
    </form>
  )
}

function focusTargetId(question: Question, held: Held): string {
  const id = `perk-q-${question.id}`
  if (question.type === "choice" && held.text === OTHER) return `${id}-other`
  if (question.type === "choices") {
    if (held.otherChosen) return `${id}-other`
    return (question.options ?? []).length > 0 ? `${id}-0` : `${id}-other-chosen`
  }
  return id
}
