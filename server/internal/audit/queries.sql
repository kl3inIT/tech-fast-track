-- name: InsertEvent :exec
INSERT INTO audit_events (action, actor_id, actor_label, resource_type, resource_id, resource_label, details, request_id)
VALUES (@action, @actor_id, sqlc.narg(actor_label), @resource_type, @resource_id, sqlc.narg(resource_label), @details, sqlc.narg(request_id));

-- name: ListEvents :many
SELECT id, occurred_at, action, actor_label, resource_type, resource_id, resource_label, details
FROM audit_events
ORDER BY occurred_at DESC, id DESC
LIMIT @page_size OFFSET @skip_rows;
