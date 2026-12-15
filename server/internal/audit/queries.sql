-- name: InsertEvent :exec
INSERT INTO audit_events (action, actor_id, actor_label, resource_type, resource_id, resource_label, details, request_id)
VALUES (@action, @actor_id, sqlc.narg(actor_label), @resource_type, @resource_id, sqlc.narg(resource_label), @details, sqlc.narg(request_id));
