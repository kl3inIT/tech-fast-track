-- name: ListPerks :many
-- The featured perk first, then active perks before coming-soon ones, then by
-- the admins' order and name.
SELECT p.id, p.name, p.description, p.offer, p.category, p.steps, p.featured, p.status, p.preregister, p.sort_order, p.created_at,
       p.about, p.terms, p.terms_url, p.questions, p.submitted_by,
       l.updated_at AS logo_updated_at,
       (SELECT count(*) FROM perk_requests r WHERE r.perk_id = p.id AND r.status = 'pending')::integer AS pending_requests
FROM perk_perks p LEFT JOIN perk_logos l ON l.perk_id = p.id
WHERE (NOT @public_only::boolean OR p.status IN ('active', 'coming_soon'))
ORDER BY p.featured DESC,
         CASE p.status WHEN 'active' THEN 0 WHEN 'coming_soon' THEN 1 ELSE 2 END,
         p.sort_order, p.name, p.id;

-- name: GetPerk :one
SELECT p.id, p.name, p.description, p.offer, p.category, p.steps, p.featured, p.status, p.preregister, p.sort_order, p.created_at,
       p.about, p.terms, p.terms_url, p.questions, p.submitted_by,
       l.updated_at AS logo_updated_at,
       (SELECT count(*) FROM perk_requests r WHERE r.perk_id = p.id AND r.status = 'pending')::integer AS pending_requests
FROM perk_perks p LEFT JOIN perk_logos l ON l.perk_id = p.id
WHERE p.id = @id;

-- name: GetPerksByIDs :many
SELECT p.id, p.name, p.offer, p.category, l.updated_at AS logo_updated_at, p.questions
FROM perk_perks p LEFT JOIN perk_logos l ON l.perk_id = p.id
WHERE p.id = ANY(@ids::uuid[]);

-- name: LockFeatured :exec
-- Serializes featuring until the transaction ends, so two admins featuring
-- at once end with the later one featured, not a unique violation.
SELECT pg_advisory_xact_lock(hashtextextended('perk:featured', 0));

-- name: UnfeatureOthers :exec
UPDATE perk_perks SET featured = false, updated_at = now() WHERE featured AND id <> @id;

-- name: InsertPerk :one
INSERT INTO perk_perks (name, description, offer, category, steps, featured, status, preregister, sort_order, about, terms, terms_url)
VALUES (@name, @description, @offer, @category, @steps, @featured, @status, @preregister, @sort_order, @about, @terms, @terms_url)
RETURNING id;

-- name: UpdatePerk :execrows
-- An about, terms or terms address left out keeps its value, so a caller that
-- does not know them does not clear them.
UPDATE perk_perks
SET name = @name, description = @description, offer = @offer, category = @category, steps = @steps,
    featured = @featured, status = @status, preregister = @preregister, sort_order = @sort_order,
    about = coalesce(sqlc.narg(about)::text, about), terms = coalesce(sqlc.narg(terms)::text, terms),
    terms_url = coalesce(sqlc.narg(terms_url)::text, terms_url), updated_at = now()
WHERE id = @id;

-- name: LockPerk :one
-- Holds the perk until the transaction ends, so it is not archived or
-- deleted while a request for it is kept.
SELECT name, status, preregister, questions FROM perk_perks WHERE id = @id FOR SHARE;

-- name: LockPerkForDelete :one
SELECT name FROM perk_perks WHERE id = @id FOR UPDATE;

-- name: DeletePerk :execrows
DELETE FROM perk_perks p WHERE p.id = @id AND NOT EXISTS (SELECT 1 FROM perk_requests r WHERE r.perk_id = p.id);

-- name: CountRequestsOfPerk :one
SELECT count(*)::integer FROM perk_requests WHERE perk_id = @perk_id;

-- name: UpsertLogo :execrows
INSERT INTO perk_logos (perk_id, content_type, data)
SELECT id, @content_type, @data FROM perk_perks WHERE id = @perk_id
ON CONFLICT (perk_id) DO UPDATE SET content_type = EXCLUDED.content_type, data = EXCLUDED.data, updated_at = now();

-- name: GetLogo :one
SELECT content_type, data FROM perk_logos WHERE perk_id = @perk_id;

-- name: InsertRequest :one
INSERT INTO perk_requests (perk_id, account_id, idea_id, purpose, kind, answers)
VALUES (@perk_id, @account_id, @idea_id, @purpose, @kind, @answers)
RETURNING id;

-- name: HasApprovedRequest :one
SELECT EXISTS (
    SELECT 1 FROM perk_requests WHERE perk_id = @perk_id AND account_id = @account_id AND status = 'approved'
);

-- name: GetRequest :one
SELECT id, perk_id, account_id, idea_id, purpose, status, admin_note, decided_by, decided_at, created_at, kind, answers
FROM perk_requests WHERE id = @id;

-- name: ListRequestsOfAccount :many
SELECT id, perk_id, account_id, idea_id, purpose, status, admin_note, decided_by, decided_at, created_at, kind, answers
FROM perk_requests WHERE account_id = @account_id
ORDER BY created_at DESC, id DESC
LIMIT 200;

-- name: ListRequests :many
-- The pending first, then the latest.
SELECT id, perk_id, account_id, idea_id, purpose, status, admin_note, decided_by, decided_at, created_at, kind, answers
FROM perk_requests
WHERE (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status)::text)
  AND (sqlc.narg(perk_id)::uuid IS NULL OR perk_id = sqlc.narg(perk_id)::uuid)
  AND (sqlc.narg(kind)::text IS NULL OR kind = sqlc.narg(kind)::text)
ORDER BY status <> 'pending', created_at DESC, id DESC
LIMIT 500;

-- name: DecideRequest :execrows
UPDATE perk_requests
SET status = @status, admin_note = @admin_note, decided_by = @decided_by, decided_at = now()
WHERE id = @id AND status = 'pending';

-- name: ListRequestsOfPerk :many
-- Every request of a perk, the latest first, for a download; one more than a
-- download holds, so a longer list is told apart.
SELECT id, perk_id, account_id, idea_id, purpose, status, admin_note, decided_by, decided_at, created_at, kind, answers
FROM perk_requests WHERE perk_id = @perk_id
ORDER BY created_at DESC, id DESC
LIMIT 10001;

-- name: InsertSubmission :one
INSERT INTO perk_submissions (account_id, name, offer, description, category, terms_url, submitter_note)
VALUES (@account_id, @name, @offer, @description, @category, @terms_url, @submitter_note)
RETURNING id;

-- name: ListLiveURLs :many
-- The links of the perks people read and of the submissions waiting, which a
-- new submission may not repeat.
SELECT terms_url FROM perk_perks WHERE status IN ('active', 'coming_soon') AND terms_url <> ''
UNION ALL
SELECT terms_url FROM perk_submissions WHERE status = 'pending';

-- name: GetSubmission :one
SELECT id, account_id, name, offer, description, category, terms_url, submitter_note, status, admin_note, perk_id,
       decided_by, decided_at, created_at
FROM perk_submissions WHERE id = @id;

-- name: ListSubmissionsOfAccount :many
SELECT id, account_id, name, offer, description, category, terms_url, submitter_note, status, admin_note, perk_id,
       decided_by, decided_at, created_at
FROM perk_submissions WHERE account_id = @account_id
ORDER BY created_at DESC, id DESC
LIMIT 200;

-- name: ListSubmissions :many
-- The pending first, then the latest.
SELECT id, account_id, name, offer, description, category, terms_url, submitter_note, status, admin_note, perk_id,
       decided_by, decided_at, created_at
FROM perk_submissions
WHERE (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status)::text)
ORDER BY status <> 'pending', created_at DESC, id DESC
LIMIT 500;

-- name: DecideSubmission :execrows
UPDATE perk_submissions
SET status = @status, admin_note = @admin_note, perk_id = @perk_id, decided_by = @decided_by, decided_at = now()
WHERE id = @id AND status = 'pending';

-- name: LockPendingSubmission :one
-- Holds the submission until the transaction ends, so two admins deciding it
-- at once make one decision.
SELECT id, account_id, name, offer, description, category, terms_url, submitter_note, status, admin_note, perk_id,
       decided_by, decided_at, created_at
FROM perk_submissions WHERE id = @id FOR UPDATE;

-- name: InsertSubmittedPerk :one
INSERT INTO perk_perks (name, description, offer, category, status, terms_url, submitted_by)
VALUES (@name, @description, @offer, @category, 'coming_soon', @terms_url, @submitted_by)
RETURNING id;
