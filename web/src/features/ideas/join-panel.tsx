// "Người tham gia": laid out as a row of Quackback's post metadata sidebar, a muted label with its icon and the value
// at the end (apps/web/src/components/public/post-detail/metadata-sidebar.tsx:498-510 @6ca7a1f, AGPL-3.0), then the
// people as Quackback's comment authors show (comment-thread.tsx:676-690: an avatar and the name). Changed: the join
// button the owner asked for, which only a signed-in person can press (issue #1, 2026-12-15).
import { useMutation, useQueryClient } from "@tanstack/react-query"
import { Link, useRouterState } from "@tanstack/react-router"
import { CheckIcon, UsersIcon } from "lucide-react"
import { useState } from "react"
import { toast } from "sonner"

import { messageOf } from "@/api/client"
import { joinIdea, leaveIdea, type IdeaDetailBody } from "@/api/generated"
import { Button } from "@/components/ui/button"
import { useMe } from "@/features/auth/session"

import { AuthorAvatar } from "./author-avatar"
import { ideaQuery } from "./queries"

export function JoinPanel({ idea }: { idea: IdeaDetailBody }) {
  const me = useMe()
  const queryClient = useQueryClient()
  const here = useRouterState({ select: (s) => s.location.href })
  const [askSignIn, setAskSignIn] = useState(false)
  const members = idea.members ?? []

  const change = useMutation({
    mutationFn: async (join: boolean) => {
      const options = { path: { ideaId: idea.id } }
      return (join ? await joinIdea(options) : await leaveIdea(options)).data
    },
    onSuccess: (result) => {
      queryClient.setQueryData<IdeaDetailBody>(ideaQuery(idea.id).queryKey, (old) =>
        old ? { ...old, members: result.members, joined: result.joined, joinCount: result.members?.length ?? 0 } : old,
      )
      void queryClient.invalidateQueries({ queryKey: ["ideas", "feed"] })
    },
    onError: (err) => toast.error(messageOf(err)),
  })

  return (
    <section aria-labelledby="join-heading" className="space-y-3" data-testid="join-panel">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h2 id="join-heading" className="flex items-center gap-2 text-sm text-muted-foreground">
          <UsersIcon className="size-4" />
          Người tham gia
          <span className="font-semibold text-foreground tabular-nums">{members.length}</span>
        </h2>
        {idea.joined ? (
          <Button
            variant="outline"
            size="sm"
            className="group/join hover:border-destructive-border hover:bg-destructive-muted hover:text-destructive-foreground"
            disabled={change.isPending}
            onClick={() => change.mutate(false)}
            aria-label="Đã tham gia. Bấm để rời"
          >
            {/* Both labels share one cell, so the button keeps its width when "Rời" shows on hover. */}
            <span className="grid">
              <span className="col-start-1 row-start-1 flex items-center gap-1.5 group-hover/join:invisible group-focus-visible/join:invisible">
                <CheckIcon />
                Đã tham gia
              </span>
              <span className="invisible col-start-1 row-start-1 text-center group-hover/join:visible group-focus-visible/join:visible">
                Rời
              </span>
            </span>
          </Button>
        ) : (
          <Button
            size="sm"
            disabled={change.isPending || me.isPending}
            onClick={() => (me.data ? change.mutate(true) : setAskSignIn(true))}
          >
            Tôi muốn tham gia
          </Button>
        )}
      </div>
      {askSignIn && !me.data && (
        <output className="flex flex-wrap items-center justify-between gap-2 rounded-md bg-muted/60 px-3 py-2 text-sm">
          <span>Đăng nhập để tham gia, để người đăng biết liên hệ ai.</span>
          <Button
            size="sm"
            variant="outline"
            render={<Link to="/sign-in" search={{ redirect: here }} />}
            nativeButton={false}
          >
            Đăng nhập
          </Button>
        </output>
      )}
      {members.length > 0 && (
        <ul className="flex flex-wrap gap-x-4 gap-y-2">
          {members.map((member) => (
            <li key={member.accountId} className="flex min-w-0 items-center gap-2 text-sm">
              <AuthorAvatar
                author={{ kind: "member", name: member.name || "Thành viên", team: member.team, guest: false }}
                size="sm"
              />
              <span className="truncate font-medium">{member.name || "Thành viên"}</span>
              {member.team && <span className="truncate text-xs text-muted-foreground">{member.team}</span>}
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}
