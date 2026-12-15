-- The browsers that wrote without signing in, or wrote at all: each holds a
-- signed cookie naming its row, and writes under the animal nickname kept
-- here, which it may reroll.
-- +goose Up
CREATE TABLE guest_guests (
    id          uuid        PRIMARY KEY DEFAULT uuidv7(),
    nickname    text        NOT NULL CHECK (char_length(nickname) BETWEEN 1 AND 60),
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE guest_guests;
