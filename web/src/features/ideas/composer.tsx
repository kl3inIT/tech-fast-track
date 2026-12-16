// Copied from Quackback apps/web/src/components/public/feedback/feedback-header-animated.tsx @6ca7a1f (AGPL-3.0);
// changed: the idea API, a plain textarea for the details, shadcn's combobox for the challenge ("Đề tự do" first) where
// Quackback's posting-to-board.tsx has a board select, the needs as chips, the guest's animal nickname with a reroll
// and the "Đăng ẩn danh" checkbox in the footer, the server's own refusal shown in the error box, lucide's Pencil,
// Vietnamese; no rich text, attachments or custom fields.
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { useNavigate } from "@tanstack/react-router"
import { AnimatePresence, motion } from "framer-motion"
import { PencilIcon, RefreshCwIcon } from "lucide-react"
import { useEffect, useId, useRef, useState } from "react"
import { toast } from "sonner"

import { messageOf } from "@/api/client"
import {
  createIdea,
  ensureGuest,
  listSimilarIdeas,
  rerollGuest,
  setGuestNickname,
  type ChallengeBody,
  type NeedBody,
} from "@/api/generated"
import { getGuestOptions, getIdeaStatsQueryKey } from "@/api/generated/@tanstack/react-query.gen"
import { Button } from "@/components/ui/button"
import { Checkbox } from "@/components/ui/checkbox"
import {
  Combobox,
  ComboboxContent,
  ComboboxEmpty,
  ComboboxInput,
  ComboboxItem,
  ComboboxList,
} from "@/components/ui/combobox"
import { Input } from "@/components/ui/input"
import { Textarea } from "@/components/ui/textarea"
import { useMe } from "@/features/auth/session"
import { cn } from "@/lib/utils"

import { splitNickname } from "./meta"
import { NeedsInput } from "./needs-input"
import { SimilarIdeasCard } from "./similar-ideas-card"

const TITLE_MAX_LENGTH = 200
const DETAILS_MAX_LENGTH = 5000

type ChallengeOption = { value: string; label: string }
const FREE: ChallengeOption = { value: "", label: "Đề tự do" }

type ComposerProps = {
  challenges: ChallengeBody[]
  /** The challenge a new idea answers unless changed, such as the one the feed is filtered by. */
  defaultChallengeId?: string
  /** A new value opens the composer and brings it into view. */
  openSignal?: number
  /** Opens the composer with this title, for example from a search that found nothing. A new `key` opens it again. */
  draft?: { title: string; key: number }
}

export function Composer({ challenges, defaultChallengeId, openSignal, draft }: ComposerProps) {
  const queryClient = useQueryClient()
  const navigate = useNavigate()
  const me = useMe()
  const account = me.data ?? null
  const [expanded, setExpanded] = useState(false)
  const [error, setError] = useState("")
  const [title, setTitle] = useState("")
  const [details, setDetails] = useState("")
  const [needs, setNeeds] = useState<NeedBody[]>([])
  const [anonymous, setAnonymous] = useState(false)
  const [editingName, setEditingName] = useState(false)
  const [nameDraft, setNameDraft] = useState("")
  const [nameError, setNameError] = useState("")
  const titleInputRef = useRef<HTMLInputElement>(null)
  const nameInputRef = useRef<HTMLInputElement>(null)
  const anonymousId = useId()

  // Only open challenges take ideas; "Đề tự do" is always there, and alone it is already chosen.
  const options: ChallengeOption[] = [
    FREE,
    ...challenges.filter((c) => c.status === "open").map((c) => ({ value: c.id, label: c.title })),
  ]
  const [challengeId, setChallengeId] = useState(defaultChallengeId ?? "")
  const [seenDefault, setSeenDefault] = useState(defaultChallengeId)
  if (seenDefault !== defaultChallengeId) {
    setSeenDefault(defaultChallengeId)
    setChallengeId(defaultChallengeId ?? "")
  }
  const challenge = options.find((o) => o.value === challengeId) ?? FREE

  const [seenSignal, setSeenSignal] = useState(openSignal)
  if (seenSignal !== openSignal) {
    setSeenSignal(openSignal)
    setExpanded(true)
  }
  useEffect(() => {
    if (!openSignal) return
    titleInputRef.current?.scrollIntoView({ behavior: "smooth", block: "center" })
    titleInputRef.current?.focus({ preventScroll: true })
  }, [openSignal])

  // From Quackback feedback-header-animated.tsx:189-195 @6ca7a1f (AGPL-3.0): a draft from an empty search opens the
  // composer with that title in view.
  const [seenDraftKey, setSeenDraftKey] = useState(draft?.key)
  if (draft && seenDraftKey !== draft.key) {
    setSeenDraftKey(draft.key)
    setTitle(draft.title.slice(0, TITLE_MAX_LENGTH))
    setExpanded(true)
  }
  useEffect(() => {
    if (!draft) return
    titleInputRef.current?.scrollIntoView({ behavior: "smooth", block: "center" })
    titleInputRef.current?.focus({ preventScroll: true })
  }, [draft])

  useEffect(() => {
    if (expanded) requestAnimationFrame(() => titleInputRef.current?.focus())
  }, [expanded])

  // Guests and signed-in members posting anonymously write under a nickname: the composer ensures one as soon as
  // those controls open, so it can show which name will be used before anything is posted.
  const needsNickname = expanded && !me.isPending && (!account || anonymous)
  const guest = useQuery({ ...getGuestOptions(), enabled: needsNickname })
  const giveNickname = useMutation({
    mutationFn: async () => (await ensureGuest()).data,
    onSuccess: (data) => queryClient.setQueryData(getGuestOptions().queryKey, data),
  })
  const reroll = useMutation({
    mutationFn: async () => (await rerollGuest()).data,
    onSuccess: (data) => {
      queryClient.setQueryData(getGuestOptions().queryKey, data)
      setEditingName(false)
      setNameError("")
    },
    onError: (err) => toast.error(messageOf(err)),
  })
  const saveNickname = useMutation({
    mutationFn: async () => (await setGuestNickname({ body: { nickname: nameDraft } })).data,
    onSuccess: (data) => {
      queryClient.setQueryData(getGuestOptions().queryKey, data)
      setEditingName(false)
      setNameError("")
    },
    onError: (err) => setNameError(messageOf(err)),
  })
  const giveNicknameMutate = giveNickname.mutate
  useEffect(() => {
    if (needsNickname && guest.data && !guest.data.exists && !giveNickname.isPending && !giveNickname.isSuccess)
      giveNicknameMutate()
  }, [needsNickname, guest.data, giveNickname.isPending, giveNickname.isSuccess, giveNicknameMutate])

  const post = useMutation({
    mutationFn: async () =>
      (
        await createIdea({
          body: {
            title: title.trim(),
            description: details.trim(),
            challengeId: challenge.value || undefined,
            needs,
            anonymous: account ? anonymous : undefined,
          },
        })
      ).data,
    onSuccess: (idea) => {
      resetForm()
      setExpanded(false)
      void queryClient.invalidateQueries({ queryKey: ["ideas"] })
      void queryClient.invalidateQueries({ queryKey: getIdeaStatsQueryKey() })
      void queryClient.invalidateQueries({ queryKey: ["challenges"] })
      toast.success("Đã đăng ý tưởng", {
        action: { label: "Xem", onClick: () => void navigate({ to: "/ideas/$id", params: { id: idea.id } }) },
      })
    },
    // The server words its refusals for the reader (a blocked word, a phone number, an email address, an ID number,
    // too many posts from one network), so they show as they are.
    onError: (err) => setError(messageOf(err)),
  })

  function handleSubmit() {
    setError("")
    if (!title.trim()) {
      setError("Ý tưởng cần có tên.")
      return
    }
    if (details.length > DETAILS_MAX_LENGTH) {
      setError(`Phần mô tả dài tối đa ${DETAILS_MAX_LENGTH.toLocaleString("vi-VN")} ký tự.`)
      return
    }
    post.mutate()
  }

  function resetForm() {
    setTitle("")
    setDetails("")
    setNeeds([])
    setAnonymous(false)
    setChallengeId(defaultChallengeId ?? "")
    setError("")
    setEditingName(false)
    setNameDraft("")
    setNameError("")
  }

  function startEditName() {
    setNameDraft(nickname && !splitNickname(nickname).emoji ? nickname : "")
    setNameError("")
    setEditingName(true)
    requestAnimationFrame(() => nameInputRef.current?.focus())
  }

  function cancelEditName() {
    setEditingName(false)
    setNameError("")
  }

  function handleCancel() {
    resetForm()
    setExpanded(false)
  }

  // From Quackback apps/web/src/lib/client/hooks/use-keyboard-submit.ts: Cmd/Ctrl+Enter posts, Escape closes.
  function handleKeyDown(e: React.KeyboardEvent) {
    if (e.key === "Enter" && (e.metaKey || e.ctrlKey)) {
      e.preventDefault()
      handleSubmit()
    } else if (e.key === "Escape" && (e.target === titleInputRef.current || e.target instanceof HTMLTextAreaElement)) {
      handleCancel()
    }
  }

  const nickname = guest.data?.nickname

  const nicknameControls = (
    <NicknameControls
      nickname={nickname}
      rerolling={reroll.isPending}
      saving={saveNickname.isPending}
      editing={editingName}
      draft={nameDraft}
      error={nameError}
      inputRef={nameInputRef}
      onReroll={() => reroll.mutate()}
      onStartEdit={startEditName}
      onDraftChange={setNameDraft}
      onSave={() => saveNickname.mutate()}
      onCancelEdit={cancelEditName}
    />
  )

  return (
    <motion.div
      className={cn(
        "overflow-hidden rounded-lg border bg-card shadow-[0_1px_2px_0_rgb(0_0_0/0.05)] transition-shadow duration-200",
        expanded && "portal-card--lifted",
      )}
      initial={false}
      transition={{ duration: 0.2 }}
      onKeyDown={handleKeyDown}
      data-testid="composer"
    >
      <AnimatePresence>
        {expanded && (
          <motion.div
            initial={{ height: 0, opacity: 0 }}
            animate={{ height: "auto", opacity: 1 }}
            exit={{ height: 0, opacity: 0 }}
            transition={{ duration: 0.2 }}
            className="overflow-hidden"
          >
            <div className="flex flex-wrap items-center gap-x-2 gap-y-1 px-4 pt-3 pb-1 sm:px-5">
              <span className="text-xs text-muted-foreground">Thuộc đề bài nào</span>
              <Combobox
                items={options}
                value={challenge}
                onValueChange={(next) => next && setChallengeId(next.value)}
                itemToStringLabel={(item) => item.label}
                isItemEqualToValue={(item, value) => item.value === value.value}
              >
                <ComboboxInput
                  aria-label="Thuộc đề bài nào"
                  className="h-9 w-full max-w-xs text-sm sm:h-8 sm:w-72"
                  disabled={options.length === 1}
                />
                <ComboboxContent>
                  <ComboboxEmpty>Không có đề bài nào khớp.</ComboboxEmpty>
                  <ComboboxList>
                    {(item: ChallengeOption) => (
                      <ComboboxItem key={item.value || "free"} value={item}>
                        {item.label}
                      </ComboboxItem>
                    )}
                  </ComboboxList>
                </ComboboxContent>
              </Combobox>
            </div>
          </motion.div>
        )}
      </AnimatePresence>

      <div className="flex items-center gap-3 px-4 py-3.5">
        <AnimatePresence>
          {!expanded && (
            <motion.div
              initial={false}
              animate={{ opacity: 1, scale: 1 }}
              exit={{ opacity: 0, scale: 0.8, width: 0, marginRight: -12 }}
              transition={{ duration: 0.2 }}
              className="flex size-9 shrink-0 items-center justify-center rounded-full bg-primary/10"
            >
              <PencilIcon className="size-4 text-brand-ink" />
            </motion.div>
          )}
        </AnimatePresence>

        <motion.input
          ref={titleInputRef}
          type="text"
          maxLength={TITLE_MAX_LENGTH}
          placeholder={expanded ? "Tên ý tưởng, ngắn gọn" : "Bạn có ý tưởng gì?"}
          aria-label="Tên ý tưởng, ngắn gọn"
          value={title}
          onChange={(e) => {
            setTitle(e.target.value)
            if (!expanded) setExpanded(true)
          }}
          onFocus={() => !expanded && setExpanded(true)}
          className="min-w-0 flex-1 border-0 bg-transparent font-semibold text-foreground caret-brand-ink outline-none placeholder:font-normal placeholder:text-muted-foreground focus-visible:outline-none"
          initial={false}
          animate={{ fontSize: expanded ? "1.25rem" : "1rem", lineHeight: expanded ? "1.75rem" : "1.5rem" }}
          transition={{ duration: 0.2 }}
        />
      </div>

      <AnimatePresence>
        {expanded && (
          <motion.div
            initial={{ height: 0, opacity: 0 }}
            animate={{ height: "auto", opacity: 1 }}
            exit={{ height: 0, opacity: 0 }}
            transition={{ duration: 0.3, ease: [0.4, 0, 0.2, 1] }}
            className="overflow-hidden"
          >
            <AnimatePresence>
              {error && (
                <motion.div
                  initial={{ opacity: 0, height: 0 }}
                  animate={{ opacity: 1, height: "auto" }}
                  exit={{ opacity: 0, height: 0 }}
                  className="overflow-hidden px-4 sm:px-5"
                >
                  <div role="alert" className="mb-2 rounded-md bg-destructive/10 px-3 py-2 text-sm text-destructive">
                    {error}
                  </div>
                </motion.div>
              )}
            </AnimatePresence>

            <motion.div
              initial={{ opacity: 0 }}
              animate={{ opacity: 1 }}
              transition={{ duration: 0.2, delay: 0.15 }}
              className="flex flex-col gap-4 px-4 pb-4 sm:px-5"
            >
              <Textarea
                aria-label="Mô tả ý tưởng"
                placeholder="Ý tưởng giải quyết chuyện gì, cho ai? Làm xong thì đo bằng gì?"
                value={details}
                maxLength={DETAILS_MAX_LENGTH}
                onChange={(e) => setDetails(e.target.value)}
                className="min-h-28 resize-y border-0 bg-transparent px-0 shadow-none focus-visible:ring-0 dark:bg-transparent"
              />
              <NeedsInput value={needs} onChange={setNeeds} />
            </motion.div>

            <SimilarIdeasPrompt title={title} enabled={expanded} />

            <motion.div
              initial={{ opacity: 0, y: 10 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ duration: 0.2, delay: 0.2 }}
              className="flex flex-wrap items-center justify-between gap-3 border-t bg-muted/30 px-4 py-3 sm:px-5"
            >
              {me.isPending ? (
                <span />
              ) : account ? (
                <div className="flex min-w-0 items-start gap-2">
                  <Checkbox
                    id={anonymousId}
                    checked={anonymous}
                    onCheckedChange={(checked) => {
                      const next = checked === true
                      setAnonymous(next)
                      if (!next) {
                        setEditingName(false)
                        setNameError("")
                      }
                    }}
                    className="mt-0.5"
                  />
                  <div className="grid min-w-0 gap-1">
                    <label htmlFor={anonymousId} className="cursor-pointer text-sm font-medium text-foreground">
                      Đăng ẩn danh
                    </label>
                    {anonymous ? (
                      nicknameControls
                    ) : (
                      <p className="text-xs text-muted-foreground">Mọi người sẽ thấy tên con vật thay cho tên bạn.</p>
                    )}
                  </div>
                </div>
              ) : (
                nicknameControls
              )}
              <div className="ms-auto flex items-center gap-2">
                <Button type="button" variant="ghost" size="sm" onClick={handleCancel} disabled={post.isPending}>
                  Huỷ
                </Button>
                <Button size="sm" onClick={handleSubmit} disabled={post.isPending}>
                  {post.isPending ? "Đang đăng…" : "Đăng"}
                </Button>
              </div>
            </motion.div>
          </motion.div>
        )}
      </AnimatePresence>
    </motion.div>
  )
}

function NicknameControls({
  nickname,
  rerolling,
  saving,
  editing,
  draft,
  error,
  inputRef,
  onReroll,
  onStartEdit,
  onDraftChange,
  onSave,
  onCancelEdit,
}: {
  nickname?: string
  rerolling: boolean
  saving: boolean
  editing: boolean
  draft: string
  error: string
  inputRef: React.RefObject<HTMLInputElement | null>
  onReroll: () => void
  onStartEdit: () => void
  onDraftChange: (value: string) => void
  onSave: () => void
  onCancelEdit: () => void
}) {
  return (
    <div className="grid min-w-0 gap-1">
      <p className="flex flex-wrap items-center gap-x-2 gap-y-1 text-sm text-muted-foreground">
        <span>
          Bạn đang là <span className="font-medium text-foreground">{nickname || "…"}</span>
        </span>
        <button
          type="button"
          onClick={onReroll}
          disabled={!nickname || rerolling}
          className="inline-flex cursor-pointer items-center gap-1 rounded text-sm font-medium text-brand-ink hover:underline disabled:cursor-wait disabled:opacity-60"
        >
          <RefreshCwIcon className={cn("size-3.5", rerolling && "animate-spin")} />
          Đổi tên khác
        </button>
        {!editing && (
          <button
            type="button"
            onClick={onStartEdit}
            disabled={!nickname || rerolling}
            className="inline-flex cursor-pointer items-center gap-1 rounded text-sm font-medium text-brand-ink hover:underline disabled:cursor-wait disabled:opacity-60"
          >
            <PencilIcon className="size-3.5" />
            Tự đặt tên
          </button>
        )}
      </p>
      {editing && (
        <div className="grid gap-1">
          <div className="flex flex-wrap items-center gap-1.5">
            <Input
              ref={inputRef}
              type="text"
              aria-label="Tên hiển thị của bạn"
              placeholder="Nhập tên của bạn"
              maxLength={60}
              value={draft}
              disabled={saving}
              onChange={(e) => onDraftChange(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === "Enter") {
                  e.preventDefault()
                  e.stopPropagation()
                  onSave()
                } else if (e.key === "Escape") {
                  e.preventDefault()
                  e.stopPropagation()
                  onCancelEdit()
                }
              }}
              className="h-8 w-44 text-sm sm:w-52"
            />
            <Button type="button" variant="secondary" size="sm" className="h-8" disabled={saving} onClick={onSave}>
              {saving ? "Đang lưu…" : "Lưu"}
            </Button>
            <Button type="button" variant="ghost" size="sm" className="h-8" disabled={saving} onClick={onCancelEdit}>
              Huỷ
            </Button>
          </div>
          {error && (
            <p role="alert" className="text-xs text-destructive">
              {error}
            </p>
          )}
        </div>
      )}
      <p className="text-xs text-muted-foreground">Bài sẽ hiện dưới tên này.</p>
    </div>
  )
}

// Learned from Quackback apps/web/src/lib/client/hooks/use-similar-posts.ts:55-70 @6ca7a1f (AGPL-3.0): the title is
// searched 400 ms after typing stops, from five characters on.
function useDebouncedValue<T>(value: T, delay: number): T {
  const [debounced, setDebounced] = useState(value)
  useEffect(() => {
    const timeoutId = setTimeout(() => setDebounced(value), delay)
    return () => clearTimeout(timeoutId)
  }, [value, delay])
  return debounced
}

function SimilarIdeasPrompt({ title, enabled }: { title: string; enabled: boolean }) {
  const debounced = useDebouncedValue(title.trim(), 400)
  const similar = useQuery({
    queryKey: ["ideas", "similar", debounced],
    queryFn: async () => (await listSimilarIdeas({ query: { title: debounced } })).data.items ?? [],
    enabled: enabled && debounced.length >= 5,
    staleTime: 60_000,
  })
  return <SimilarIdeasCard ideas={similar.data ?? []} show={title.trim().length >= 5} className="px-4 pb-3 sm:px-5" />
}
