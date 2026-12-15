-- name: ListChallenges :many
-- Open challenges first, the nearest deadline first, then the newest.
SELECT c.id, c.slug, c.title, c.description, c.set_by, c.offered, c.deadline, c.status, c.created_at,
       cv.updated_at AS cover_updated_at
FROM challenge_challenges c LEFT JOIN challenge_covers cv ON cv.challenge_id = c.id
ORDER BY c.status = 'closed', c.deadline NULLS LAST, c.created_at DESC;

-- name: GetChallenge :one
SELECT c.id, c.slug, c.title, c.description, c.set_by, c.offered, c.deadline, c.status, c.created_at,
       cv.updated_at AS cover_updated_at
FROM challenge_challenges c LEFT JOIN challenge_covers cv ON cv.challenge_id = c.id
WHERE c.id = @id;

-- name: GetChallengeBySlug :one
SELECT c.id, c.slug, c.title, c.description, c.set_by, c.offered, c.deadline, c.status, c.created_at,
       cv.updated_at AS cover_updated_at
FROM challenge_challenges c LEFT JOIN challenge_covers cv ON cv.challenge_id = c.id
WHERE c.slug = @slug;

-- name: GetChallengesByIDs :many
SELECT id, slug, title, status, deadline FROM challenge_challenges WHERE id = ANY(@ids::uuid[]);

-- name: InsertChallenge :one
INSERT INTO challenge_challenges (slug, title, description, set_by, offered, deadline, status)
VALUES (@slug, @title, @description, @set_by, @offered, @deadline, @status)
RETURNING id;

-- name: UpdateChallenge :execrows
UPDATE challenge_challenges
SET slug = @slug, title = @title, description = @description, set_by = @set_by, offered = @offered,
    deadline = @deadline, status = @status, updated_at = now()
WHERE id = @id;

-- name: DeleteChallenge :execrows
DELETE FROM challenge_challenges WHERE id = @id;

-- name: UpsertCover :execrows
INSERT INTO challenge_covers (challenge_id, content_type, data)
SELECT id, @content_type, @data FROM challenge_challenges WHERE id = @challenge_id
ON CONFLICT (challenge_id) DO UPDATE SET content_type = EXCLUDED.content_type, data = EXCLUDED.data, updated_at = now();

-- name: GetCover :one
SELECT content_type, data, updated_at FROM challenge_covers WHERE challenge_id = @challenge_id;
