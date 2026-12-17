-- name: ListIdeas :many
-- One page of the feed. Trending is Quackback's: upvotes over the idea's age
-- in days, at least one (apps/web/src/lib/server/domains/posts/post.public.ts).
SELECT i.id, i.title, i.description, i.challenge_id, i.needs, i.status, i.author_account_id, i.anonymous,
       i.author_nickname, i.vote_count, i.hidden_at, i.created_at,
       (SELECT count(*) FROM idea_comments c WHERE c.idea_id = i.id AND c.hidden_at IS NULL)::integer AS comment_count,
       (SELECT count(*) FROM idea_joins j WHERE j.idea_id = i.id)::integer AS join_count
FROM idea_ideas i
WHERE (@include_hidden::boolean OR i.hidden_at IS NULL)
  AND (NOT @hidden_only::boolean OR i.hidden_at IS NOT NULL)
  AND (sqlc.narg(challenge_id)::uuid IS NULL OR i.challenge_id = sqlc.narg(challenge_id)::uuid)
  AND (NOT @free_only::boolean OR i.challenge_id IS NULL)
  AND (sqlc.narg(status)::text IS NULL OR i.status = sqlc.narg(status)::text)
  -- Full text over title and description, or the words as they are written
  -- inside the title, which idea_ideas_title_trgm serves.
  AND (sqlc.narg(query)::text IS NULL
       OR i.search_vector @@ websearch_to_tsquery('simple', sqlc.narg(query)::text)
       OR i.title ILIKE '%' || sqlc.narg(like_pattern)::text || '%')
ORDER BY
  CASE WHEN @sort::text = 'trending'
       THEN i.vote_count / GREATEST(1, EXTRACT(EPOCH FROM (now() - i.created_at)) / 86400) END DESC NULLS LAST,
  CASE WHEN @sort::text = 'top' THEN i.vote_count END DESC NULLS LAST,
  i.created_at DESC, i.id DESC
LIMIT @page_size OFFSET @skip_rows;

-- name: CountIdeasByStatus :many
-- Per-status counts for the feed's filter panel, leaving out the status filter
-- so picking one status still shows the counts of the others
-- (Quackback apps/web/src/lib/server/domains/posts/post.public.facets.ts:41-46).
SELECT i.status, count(*)::integer AS count
FROM idea_ideas i
WHERE (@include_hidden::boolean OR i.hidden_at IS NULL)
  AND (NOT @hidden_only::boolean OR i.hidden_at IS NOT NULL)
  AND (sqlc.narg(challenge_id)::uuid IS NULL OR i.challenge_id = sqlc.narg(challenge_id)::uuid)
  AND (NOT @free_only::boolean OR i.challenge_id IS NULL)
  AND (sqlc.narg(query)::text IS NULL
       OR i.search_vector @@ websearch_to_tsquery('simple', sqlc.narg(query)::text)
       OR i.title ILIKE '%' || sqlc.narg(like_pattern)::text || '%')
GROUP BY i.status;

-- name: GetIdea :one
SELECT i.id, i.title, i.description, i.challenge_id, i.needs, i.status, i.author_account_id, i.anonymous,
       i.author_nickname, i.vote_count, i.hidden_at, i.created_at,
       (SELECT count(*) FROM idea_comments c WHERE c.idea_id = i.id AND c.hidden_at IS NULL)::integer AS comment_count,
       (SELECT count(*) FROM idea_joins j WHERE j.idea_id = i.id)::integer AS join_count
FROM idea_ideas i
WHERE i.id = @id;

-- name: Stats :one
SELECT
    (SELECT count(*) FROM idea_ideas WHERE hidden_at IS NULL)::integer AS ideas,
    (SELECT coalesce(sum(vote_count), 0) FROM idea_ideas WHERE hidden_at IS NULL)::integer AS upvotes,
    -- People who posted a visible idea (Kaggle's "Participants": entered and
    -- submitted). Guest ideas from a browser that later posted signed in belong
    -- to that account, so a guest who signs in is counted once; if several
    -- accounts posted from one browser, to the first of them.
    (SELECT count(DISTINCT coalesce(i.author_account_id, (
         SELECT s.author_account_id FROM idea_ideas s
         WHERE s.author_guest_id = i.author_guest_id AND s.author_account_id IS NOT NULL
         ORDER BY s.created_at, s.id
         LIMIT 1), i.author_guest_id))
     FROM idea_ideas i WHERE i.hidden_at IS NULL)::integer AS participants;

-- name: SimilarIdeas :many
-- Visible ideas whose title is close to a draft's, by pg_trgm, as Quackback
-- finds similar posts (post.search.ts, word_similarity on the title).
SELECT id, title, status, vote_count
FROM idea_ideas
WHERE hidden_at IS NULL AND (title % @title::text OR @title::text <% title)
ORDER BY greatest(similarity(title, @title::text), word_similarity(@title::text, title)) DESC, vote_count DESC
LIMIT 5;

-- name: CountByChallenge :many
SELECT challenge_id::uuid AS challenge_id, count(*)::integer AS ideas
FROM idea_ideas
WHERE hidden_at IS NULL AND challenge_id = ANY(@ids::uuid[])
GROUP BY challenge_id;

-- name: InsertIdea :one
INSERT INTO idea_ideas (title, description, challenge_id, needs, author_account_id, author_guest_id, anonymous, author_nickname)
VALUES (@title, @description, @challenge_id, @needs, @author_account_id, @author_guest_id, @anonymous, @author_nickname)
RETURNING id;

-- name: VotedIdeas :many
-- Which of ids the viewer upvoted: by account when signed in, else by guest.
SELECT idea_id FROM idea_votes
WHERE idea_id = ANY(@ids::uuid[])
  AND ((sqlc.narg(account_id)::uuid IS NOT NULL AND account_id = sqlc.narg(account_id)::uuid)
    OR (sqlc.narg(account_id)::uuid IS NULL AND guest_id = sqlc.narg(guest_id)::uuid));

-- name: InsertVote :execrows
INSERT INTO idea_votes (idea_id, account_id, guest_id) VALUES (@idea_id, @account_id, @guest_id)
ON CONFLICT DO NOTHING;

-- name: DeleteVote :execrows
DELETE FROM idea_votes
WHERE idea_id = @idea_id
  AND ((sqlc.narg(account_id)::uuid IS NOT NULL AND account_id = sqlc.narg(account_id)::uuid)
    OR (sqlc.narg(account_id)::uuid IS NULL AND guest_id = sqlc.narg(guest_id)::uuid));

-- name: LockGuestVotes :exec
-- Serializes one guest's upvotes and their merge into an account until the
-- transaction ends, as second-bite's LockEmail serializes one address
-- (server/internal/identity/queries.sql:3).
SELECT pg_advisory_xact_lock(hashtextextended('idea:guest_votes:' || (@guest_id::uuid)::text, 0));

-- name: LockGuestVotedIdeas :exec
-- In id order, as a merge of other guests may lock the same ideas.
SELECT id FROM idea_ideas
WHERE id IN (SELECT idea_id FROM idea_votes WHERE guest_id = @guest_id)
ORDER BY id
FOR UPDATE;

-- name: DropCollidingGuestVotes :exec
-- Quackback's merge of an anonymous voter into an account: where both voted,
-- the account's vote is kept and the idea loses the guest's
-- (domains/principals/principal-repoint.ts collisionRepoint, withdrawCollidingVotes).
WITH dropped AS (
    DELETE FROM idea_votes g
    WHERE g.guest_id = @guest_id
      AND EXISTS (SELECT 1 FROM idea_votes a WHERE a.idea_id = g.idea_id AND a.account_id = @account_id)
    RETURNING g.idea_id
)
UPDATE idea_ideas SET vote_count = GREATEST(0, vote_count - 1)
WHERE id IN (SELECT idea_id FROM dropped);

-- name: MoveGuestVotes :exec
UPDATE idea_votes SET account_id = @account_id, guest_id = NULL WHERE guest_id = @guest_id;

-- name: AddVotes :one
UPDATE idea_ideas SET vote_count = vote_count + @delta::integer WHERE id = @id RETURNING vote_count;

-- name: LockVisibleIdea :one
SELECT id FROM idea_ideas WHERE id = @id AND hidden_at IS NULL FOR UPDATE;

-- name: InsertJoin :exec
INSERT INTO idea_joins (idea_id, account_id) VALUES (@idea_id, @account_id) ON CONFLICT DO NOTHING;

-- name: DeleteJoin :exec
DELETE FROM idea_joins WHERE idea_id = @idea_id AND account_id = @account_id;

-- name: ListJoins :many
SELECT account_id, created_at FROM idea_joins WHERE idea_id = @idea_id ORDER BY created_at;

-- name: ListComments :many
SELECT id, parent_id, body, author_account_id, anonymous, author_nickname, hidden_at, created_at
FROM idea_comments WHERE idea_id = @idea_id ORDER BY created_at, id;

-- name: GetComment :one
SELECT id, idea_id, parent_id, hidden_at FROM idea_comments WHERE id = @id;

-- name: InsertComment :one
INSERT INTO idea_comments (idea_id, parent_id, body, author_account_id, author_guest_id, anonymous, author_nickname)
VALUES (@idea_id, @parent_id, @body, @author_account_id, @author_guest_id, @anonymous, @author_nickname)
RETURNING id, created_at;

-- name: SetIdeaStatus :one
UPDATE idea_ideas i SET status = @status
FROM (SELECT o.id, o.status FROM idea_ideas o WHERE o.id = @id FOR UPDATE) old
WHERE i.id = old.id
RETURNING old.status AS previous, i.title;

-- name: SetIdeaHidden :one
UPDATE idea_ideas
SET hidden_at = CASE WHEN @hidden::boolean THEN coalesce(hidden_at, now()) END,
    hidden_by = CASE WHEN @hidden::boolean THEN coalesce(hidden_by, sqlc.narg(admin_id)::uuid) END
WHERE id = @id
RETURNING title;

-- name: SetCommentHidden :one
UPDATE idea_comments
SET hidden_at = CASE WHEN @hidden::boolean THEN coalesce(hidden_at, now()) END,
    hidden_by = CASE WHEN @hidden::boolean THEN coalesce(hidden_by, sqlc.narg(admin_id)::uuid) END
WHERE id = @id
RETURNING left(body, 80)::text AS excerpt;

-- name: IdeaAuthor :one
SELECT author_account_id, anonymous, title AS label FROM idea_ideas WHERE id = @id;

-- name: CommentAuthor :one
SELECT author_account_id, anonymous, left(body, 80)::text AS label FROM idea_comments WHERE id = @id;

-- name: IdeaTargets :many
SELECT id, title, hidden_at FROM idea_ideas WHERE id = ANY(@ids::uuid[]);

-- name: CommentTargets :many
SELECT c.id, c.idea_id, c.body, (c.hidden_at IS NOT NULL OR i.hidden_at IS NOT NULL)::boolean AS hidden
FROM idea_comments c JOIN idea_ideas i ON i.id = c.idea_id
WHERE c.id = ANY(@ids::uuid[]);

-- name: ExportIdeas :many
-- Every visible idea for an admin's download, the most upvoted first, then the
-- oldest; one row more than the bound tells a download is too large.
SELECT i.id, i.title, i.description, i.challenge_id, i.needs, i.status, i.author_account_id, i.anonymous,
       i.author_nickname, i.vote_count, i.hidden_at, i.created_at,
       (SELECT count(*) FROM idea_comments c WHERE c.idea_id = i.id AND c.hidden_at IS NULL)::integer AS comment_count,
       (SELECT count(*) FROM idea_joins j WHERE j.idea_id = i.id)::integer AS join_count
FROM idea_ideas i
WHERE i.hidden_at IS NULL
ORDER BY i.vote_count DESC, i.created_at, i.id
LIMIT @row_limit;
