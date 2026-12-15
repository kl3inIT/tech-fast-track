-- name: InsertGuest :one
INSERT INTO guest_guests (nickname) VALUES (@nickname) RETURNING id, nickname;

-- name: GetGuest :one
SELECT id, nickname FROM guest_guests WHERE id = @id;

-- name: SetNickname :one
UPDATE guest_guests SET nickname = @nickname, updated_at = now() WHERE id = @id RETURNING id, nickname;
