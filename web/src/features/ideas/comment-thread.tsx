// Copied from Quackback apps/web/src/components/public/comment-thread.tsx @6ca7a1f (AGPL-3.0), with its form from
// comment-form.tsx:357-420 (the bordered card with a footer that names who writes); changed: the idea API's comments
// (a top-level comment and its replies, as the server keeps them), a textarea in place of the rich text editor, the
// guest's animal nickname or "Đăng ẩn danh" in the footer, "Báo cáo" in the action row, lucide icons, Vietnamese; no
// reactions, pins, edits, deletes or moderation.
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { ChevronDownIcon, ChevronRightIcon, FlagIcon, ReplyIcon } from "lucide-react"
import { useEffect, useId, useRef, useState } from "react"

import { messageOf } from "@/api/client"
import { createComment, type CommentBody } from "@/api/generated"
import { getGuestOptions } from "@/api/generated/@tanstack/react-query.gen"
import { Button } from "@/components/ui/button"
import { Checkbox } from "@/components/ui/checkbox"
import { Textarea } from "@/components/ui/textarea"
import { useMe } from "@/features/auth/session"
import { cn } from "@/lib/utils"

import { AuthorAvatar, AuthorName } from "./author-avatar"
import { commentsQuery, ideaQuery } from "./queries"
import { ReportDialog } from "./report-dialog"
import { TimeAgo } from "./time-ago"

export function CommentThread({ ideaId, comments }: { ideaId: string; comments: CommentBody[] }) {
  return (
    <div className="space-y-6">
      <CommentForm ideaId={ideaId} />
      {comments.length > 0 && (
        <div className="space-y-4" data-testid="comments">
          {comments.map((comment) => (
            <CommentItem key={comment.id} ideaId={ideaId} comment={comment} depth={0} />
          ))}
        </div>
      )}
    </div>
  )
}

function CommentItem({ ideaId, comment, depth }: { ideaId: string; comment: CommentBody; depth: number }) {
  const [showReplyForm, setShowReplyForm] = useState(false)
  const [replyFormMounted, setReplyFormMounted] = useState(false)
  const [isCollapsed, setIsCollapsed] = useState(false)
  const [reportOpen, setReportOpen] = useState(false)
  const replies = comment.replies ?? []
  const hasReplies = replies.length > 0

  return (
    <div
      id={`comment-${comment.id}`}
      className="group/thread scroll-mt-20 transition-colors duration-500"
      data-testid="comment"
    >
      <div
        className={cn(
          "relative",
          depth > 0 &&
            "ms-4 ps-4 before:absolute before:start-0 before:top-0 before:bottom-0 before:w-px before:bg-border/50",
        )}
      >
        <div className="py-2">
          <div className="flex min-w-0 items-center gap-2">
            <AuthorAvatar author={comment.author} className="shrink-0" />
            <AuthorName author={comment.author} className="truncate text-sm font-medium" />
            <span className="text-xs text-muted-foreground">·</span>
            <TimeAgo date={comment.createdAt} className="shrink-0 text-xs text-muted-foreground" />
          </div>

          <p className="ms-10 mt-1.5 text-sm leading-relaxed break-words whitespace-pre-line text-foreground">
            {comment.body}
          </p>

          <div className="ms-10 mt-2 flex items-center gap-1">
            {hasReplies && (
              <Button
                variant="ghost"
                size="icon"
                className="size-6 text-muted-foreground hover:text-foreground"
                aria-label={isCollapsed ? "Mở các trả lời" : "Thu các trả lời"}
                onClick={() => setIsCollapsed(!isCollapsed)}
              >
                {isCollapsed ? <ChevronRightIcon className="size-4" /> : <ChevronDownIcon className="size-4" />}
              </Button>
            )}
            <Button
              variant="ghost"
              size="sm"
              className="h-6 px-2 text-xs text-muted-foreground hover:text-foreground"
              onClick={() => {
                setReplyFormMounted(true)
                setShowReplyForm(!showReplyForm)
              }}
            >
              <ReplyIcon className="me-1 size-3" />
              Trả lời
            </Button>
            <Button
              variant="ghost"
              size="sm"
              className="h-6 px-2 text-xs text-muted-foreground hover:text-foreground"
              onClick={() => setReportOpen(true)}
            >
              <FlagIcon className="me-1 size-3" />
              Báo cáo
            </Button>
            <ReportDialog target={{ type: "comment", id: comment.id }} open={reportOpen} onOpenChange={setReportOpen} />
          </div>

          <div
            className="grid transition-all duration-200 ease-out"
            style={{ gridTemplateRows: showReplyForm ? "1fr" : "0fr", opacity: showReplyForm ? 1 : 0 }}
          >
            <div className="overflow-hidden">
              {replyFormMounted && showReplyForm && (
                <div className="ms-10 mt-3 max-w-lg rounded-(--radius) border border-border/30 bg-muted/30 p-3">
                  <CommentForm
                    ideaId={ideaId}
                    parentId={comment.id}
                    focusOnMount
                    onSuccess={() => setShowReplyForm(false)}
                    onCancel={() => setShowReplyForm(false)}
                  />
                </div>
              )}
            </div>
          </div>
        </div>

        <div
          className="grid transition-all duration-200 ease-out"
          style={{
            gridTemplateRows: !isCollapsed && hasReplies ? "1fr" : "0fr",
            opacity: !isCollapsed && hasReplies ? 1 : 0,
          }}
        >
          <div className="overflow-hidden">
            <div className="space-y-3">
              {replies.map((reply) => (
                <CommentItem key={reply.id} ideaId={ideaId} comment={reply} depth={depth + 1} />
              ))}
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}

function CommentForm({
  ideaId,
  parentId,
  focusOnMount,
  onSuccess,
  onCancel,
}: {
  ideaId: string
  parentId?: string
  focusOnMount?: boolean
  onSuccess?: () => void
  onCancel?: () => void
}) {
  const queryClient = useQueryClient()
  const me = useMe()
  const account = me.data ?? null
  const guest = useQuery({ ...getGuestOptions(), enabled: !account && !me.isPending })
  const [body, setBody] = useState("")
  const [anonymous, setAnonymous] = useState(false)
  const [error, setError] = useState("")
  const fieldId = useId()
  const field = useRef<HTMLTextAreaElement>(null)
  useEffect(() => {
    if (focusOnMount) field.current?.focus()
  }, [focusOnMount])
  const anonymousId = useId()

  const send = useMutation({
    mutationFn: async () =>
      (
        await createComment({
          path: { ideaId },
          body: { body: body.trim(), parentId, anonymous: account ? anonymous : undefined },
        })
      ).data,
    onSuccess: () => {
      setBody("")
      setAnonymous(false)
      setError("")
      void queryClient.invalidateQueries({ queryKey: commentsQuery(ideaId).queryKey })
      void queryClient.invalidateQueries({ queryKey: ideaQuery(ideaId).queryKey })
      // A guest's first comment or a member's first anonymous comment gives them an anonymous nickname.
      if (!account || anonymous) void queryClient.invalidateQueries({ queryKey: getGuestOptions().queryKey })
      onSuccess?.()
    },
    onError: (err) => setError(messageOf(err)),
  })

  function submit() {
    if (!body.trim()) {
      setError("Bình luận không được để trống.")
      return
    }
    send.mutate()
  }

  const nickname = guest.data?.exists ? guest.data.nickname : ""

  return (
    <form
      onSubmit={(e) => {
        e.preventDefault()
        submit()
      }}
    >
      <div className="overflow-hidden rounded-lg border border-border/50 bg-background transition-colors focus-within:border-border focus-within:ring-1 focus-within:ring-ring/20">
        <label htmlFor={fieldId} className="sr-only">
          {parentId ? "Trả lời" : "Bình luận"}
        </label>
        <Textarea
          id={fieldId}
          value={body}
          ref={field}
          maxLength={2000}
          disabled={send.isPending}
          placeholder="Góp ý, hỏi thêm, hoặc nói bạn giúp được gì"
          onChange={(e) => setBody(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Enter" && (e.metaKey || e.ctrlKey)) {
              e.preventDefault()
              submit()
            } else if (e.key === "Escape" && onCancel) onCancel()
          }}
          className="min-h-18 resize-y rounded-none border-0 bg-transparent px-3 py-2 shadow-none focus-visible:ring-0 dark:bg-transparent"
        />
        {error && (
          <p role="alert" className="px-3 pb-1 text-sm text-destructive">
            {error}
          </p>
        )}
        <div className="flex flex-wrap items-center gap-2 border-t border-border/30 bg-muted/20 px-3 py-2">
          <div className="me-auto min-w-0 text-xs text-muted-foreground">
            {me.isPending ? null : account ? (
              <span className="flex items-center gap-2">
                <Checkbox
                  id={anonymousId}
                  checked={anonymous}
                  onCheckedChange={(checked) => setAnonymous(checked === true)}
                />
                <label htmlFor={anonymousId} className="cursor-pointer">
                  Đăng ẩn danh
                </label>
              </span>
            ) : nickname ? (
              <span className="truncate">
                Bạn đang là <span className="font-medium text-foreground">{nickname}</span>
              </span>
            ) : (
              <span>Bạn chưa đăng nhập: bình luận hiện dưới tên khách.</span>
            )}
          </div>
          {onCancel && (
            <Button
              type="button"
              variant="ghost"
              size="sm"
              onClick={onCancel}
              disabled={send.isPending}
              className="h-7 text-xs"
            >
              Huỷ
            </Button>
          )}
          <Button type="submit" size="sm" disabled={send.isPending} className="h-7 text-xs">
            Gửi
          </Button>
        </div>
      </div>
    </form>
  )
}
