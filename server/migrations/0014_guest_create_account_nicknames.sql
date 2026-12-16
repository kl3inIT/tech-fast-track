-- Anonymous nicknames for signed-in accounts, kept per account rather than per
-- browser so a member's anonymous posts and comments share one nickname across
-- devices and never adopt a browser's guest name.
-- +goose Up
CREATE TABLE guest_account_nicknames (
    account_id  uuid        PRIMARY KEY,
    nickname    text        NOT NULL CHECK (char_length(nickname) BETWEEN 1 AND 60),
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE guest_account_nicknames;
