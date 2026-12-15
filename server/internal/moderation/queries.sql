-- name: InsertReport :exec
-- A second report of the same target from the same browser changes nothing.
INSERT INTO moderation_reports (target_type, target_id, reason, note, reporter_account_id, reporter_guest_id)
VALUES (@target_type, @target_id, @reason, @note, @reporter_account_id, @reporter_guest_id)
ON CONFLICT (target_type, target_id, reporter_guest_id) DO NOTHING;

-- name: ListReports :many
SELECT id, target_type, target_id, reason, note, reporter_account_id, created_at,
       (count(*) OVER (PARTITION BY target_type, target_id))::integer AS target_reports
FROM moderation_reports
WHERE dismissed_at IS NULL
  AND (sqlc.narg(target_type)::text IS NULL OR target_type = sqlc.narg(target_type)::text)
ORDER BY created_at DESC, id DESC
LIMIT @page_size OFFSET @skip_rows;

-- name: DismissReports :execrows
UPDATE moderation_reports SET dismissed_at = now(), dismissed_by = @admin_id
WHERE target_type = @target_type AND target_id = @target_id AND dismissed_at IS NULL;
