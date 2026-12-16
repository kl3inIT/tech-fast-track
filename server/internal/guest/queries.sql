-- name: InsertGuest :one
INSERT INTO guest_guests (nickname) VALUES (@nickname) RETURNING id, nickname;

-- name: GetGuest :one
SELECT id, nickname FROM guest_guests WHERE id = @id;

-- name: SetNickname :one
UPDATE guest_guests SET nickname = @nickname, updated_at = now() WHERE id = @id RETURNING id, nickname;

-- name: GetAccountNickname :one
SELECT nickname FROM guest_account_nicknames WHERE account_id = @account_id;

-- name: EnsureAccountNickname :one
INSERT INTO guest_account_nicknames (account_id, nickname)
VALUES (@account_id, @nickname)
ON CONFLICT (account_id) DO UPDATE SET account_id = EXCLUDED.account_id
RETURNING nickname;

-- name: SetAccountNickname :one
INSERT INTO guest_account_nicknames (account_id, nickname)
VALUES (@account_id, @nickname)
ON CONFLICT (account_id) DO UPDATE SET nickname = EXCLUDED.nickname, updated_at = now()
RETURNING nickname;
