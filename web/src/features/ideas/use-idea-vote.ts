// Learned from Quackback apps/web/src/lib/client/hooks/use-post-vote.ts:62-120 @6ca7a1f (AGPL-3.0): the query cache
// holds each idea's vote, seeded by the first card that shows it, so the feed and the idea page agree; a vote moves
// the count at once and rolls back when the server refuses it.
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { toast } from "sonner"

import { messageOf } from "@/api/client"
import { unvoteIdea, voteIdea } from "@/api/generated"

type Vote = { voted: boolean; voteCount: number }

export const voteKey = (ideaId: string) => ["idea-vote", ideaId] as const

export function useIdeaVote(idea: { id: string } & Vote, onVoteConfirmed?: () => void) {
  const queryClient = useQueryClient()
  const key = voteKey(idea.id)
  const { data } = useQuery({
    queryKey: key,
    queryFn: (): Vote => ({ voted: idea.voted, voteCount: idea.voteCount }),
    initialData: { voted: idea.voted, voteCount: idea.voteCount },
    staleTime: Infinity,
  })

  const mutation = useMutation({
    mutationFn: async (vote: boolean) => {
      const options = { path: { ideaId: idea.id } }
      const { data } = vote ? await voteIdea(options) : await unvoteIdea(options)
      return data
    },
    onMutate: (vote) => {
      const before = queryClient.getQueryData<Vote>(key) ?? data
      queryClient.setQueryData<Vote>(key, { voted: vote, voteCount: before.voteCount + (vote ? 1 : -1) })
      return { before }
    },
    onError: (error, _vote, context) => {
      if (context) queryClient.setQueryData<Vote>(key, context.before)
      toast.error(messageOf(error))
    },
    onSuccess: (result) => {
      queryClient.setQueryData<Vote>(key, { voted: result.voted, voteCount: result.voteCount })
      if (result.voted) onVoteConfirmed?.()
    },
  })

  return {
    voted: data.voted,
    voteCount: data.voteCount,
    isPending: mutation.isPending,
    toggle: () => {
      if (!mutation.isPending) mutation.mutate(!data.voted)
    },
  }
}
