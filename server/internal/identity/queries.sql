-- name: LockEmail :exec
-- Serializes the requests for one address until the transaction ends.
SELECT pg_advisory_xact_lock(hashtextextended('identity:' || @email::text, 0));

-- name: ChallengeUsage :one
-- What the codes of a purpose sent to an address in the last day have used,
-- for its limits.
SELECT
    (count(*) FILTER (WHERE created_at > now() - interval '1 hour'))::integer AS sent_last_hour,
    coalesce(max(created_at), 'epoch')::timestamptz AS newest_sent_at,
    coalesce(min(created_at) FILTER (WHERE created_at > now() - interval '1 hour'), 'epoch')::timestamptz AS oldest_sent_last_hour,
    (coalesce(sum(failed_attempts) FILTER (WHERE created_at > now() - interval '1 hour'), 0))::integer AS wrong_last_hour,
    (coalesce(sum(failed_attempts), 0))::integer AS wrong_last_day,
    coalesce(min(created_at) FILTER (WHERE failed_attempts > 0 AND created_at > now() - interval '1 hour'), 'epoch')::timestamptz AS oldest_wrong_last_hour,
    coalesce(min(created_at) FILTER (WHERE failed_attempts > 0), 'epoch')::timestamptz AS oldest_wrong_last_day,
    now()::timestamptz AS checked_at
FROM identity_sign_in_challenges
WHERE email = @email AND purpose = @purpose AND created_at > now() - interval '1 day';

-- name: DeleteOldChallenges :exec
DELETE FROM identity_sign_in_challenges WHERE created_at < now() - interval '1 day';

-- name: EndLiveChallenges :exec
-- A new code replaces the address's earlier ones of its purpose; their wrong
-- guesses still count.
UPDATE identity_sign_in_challenges SET expires_at = now()
WHERE email = @email AND purpose = @purpose AND expires_at > now();

-- name: InsertChallenge :one
INSERT INTO identity_sign_in_challenges (id, email, code_hash, purpose, expires_at)
VALUES (@id, @email, @code_hash, @purpose, now() + make_interval(secs => @lifetime_seconds::integer))
RETURNING expires_at;

-- name: DeleteChallenge :execrows
DELETE FROM identity_sign_in_challenges WHERE id = @id;

-- name: LiveChallenge :one
-- The address's one live code of the purpose, for a sign-in that names the
-- address instead of the challenge (a code the command line issued).
SELECT id FROM identity_sign_in_challenges
WHERE email = @email AND purpose = @purpose AND expires_at > now()
ORDER BY created_at DESC
LIMIT 1;

-- name: SpendAttempt :one
-- Pays for a guess before the code is compared, so every guess is counted.
UPDATE identity_sign_in_challenges
SET failed_attempts = failed_attempts + 1
WHERE id = @id AND purpose = @purpose AND expires_at > now() AND failed_attempts < @max_attempts::integer
RETURNING email, code_hash;

-- name: ChallengeExhausted :one
SELECT EXISTS (
    SELECT 1 FROM identity_sign_in_challenges
    WHERE id = @id AND purpose = @purpose AND expires_at > now() AND failed_attempts >= @max_attempts::integer
);

-- name: UpsertAccount :one
INSERT INTO identity_accounts (email) VALUES (@email::text)
ON CONFLICT (email) DO UPDATE SET email = EXCLUDED.email
RETURNING id, email, role, display_name, team;

-- name: GrantRole :one
INSERT INTO identity_accounts (email, role) VALUES (@email::text, @role)
ON CONFLICT (email) DO UPDATE SET role = EXCLUDED.role
RETURNING id, email, role, display_name, team;

-- name: LockAdmins :exec
-- Serializes the changes of who is an admin until the transaction ends, so
-- two revokes cannot both leave the other one the last admin.
SELECT pg_advisory_xact_lock(hashtextextended('identity:admins', 0));

-- name: CountAdmins :one
SELECT count(*) FROM identity_accounts WHERE role = 'admin';

-- name: RecordSignIn :exec
UPDATE identity_accounts SET last_signed_in_at = now() WHERE id = @id;

-- name: SetRole :one
UPDATE identity_accounts SET role = @role WHERE id = @id
RETURNING id, email, role, display_name, team;

-- name: GetAccount :one
SELECT id, email, role, display_name, team FROM identity_accounts WHERE id = @id;

-- name: GetAccounts :many
SELECT id, email, role, display_name, team FROM identity_accounts WHERE id = ANY(@ids::uuid[]);

-- name: FindAccountByEmail :one
SELECT id, email, role, display_name, team FROM identity_accounts WHERE email = @email::text;

-- name: InsertSession :one
INSERT INTO identity_sessions (account_id, token_hash, expires_at)
VALUES (@account_id, @token_hash, now() + make_interval(secs => @lifetime_seconds::integer))
RETURNING id, expires_at;

-- name: FindSession :one
SELECT s.id, s.account_id, s.last_seen_at, a.role, a.email
FROM identity_sessions s JOIN identity_accounts a ON a.id = s.account_id
WHERE s.token_hash = @token_hash AND s.expires_at > now();

-- name: TouchSession :exec
UPDATE identity_sessions
SET last_seen_at = now(), expires_at = now() + make_interval(secs => @lifetime_seconds::integer)
WHERE id = @id;

-- name: DeleteSession :exec
DELETE FROM identity_sessions WHERE id = @id;

-- name: DeleteExpiredSessions :exec
DELETE FROM identity_sessions WHERE account_id = @account_id AND expires_at <= now();

-- name: SetProfile :one
-- The name and the team the person chose.
UPDATE identity_accounts SET display_name = @display_name, team = @team WHERE id = @id
RETURNING id, email, role, display_name, team;

-- name: PurgeExpiredSessions :execrows
-- Every account's sessions past their end, which signing in only clears for its own account.
DELETE FROM identity_sessions WHERE expires_at <= now();

-- name: ListDisplayNames :many
SELECT DISTINCT display_name FROM identity_accounts WHERE display_name <> '';
