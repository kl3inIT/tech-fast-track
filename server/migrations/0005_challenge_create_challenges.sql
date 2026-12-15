-- The challenges admins set, ideas answer, and their cover images, kept in
-- the database beside them.
-- +goose Up
CREATE TABLE challenge_challenges (
    id           uuid        PRIMARY KEY DEFAULT uuidv7(),
    slug         text        NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$' AND char_length(slug) <= 80),
    title        text        NOT NULL CHECK (char_length(title) BETWEEN 1 AND 200),
    description  text        NOT NULL DEFAULT '' CHECK (char_length(description) <= 5000),
    set_by       text        NOT NULL DEFAULT '' CHECK (char_length(set_by) <= 200),
    offered      text        NOT NULL DEFAULT '' CHECK (char_length(offered) <= 2000),
    deadline     timestamptz,
    status       text        NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'closed')),
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX challenge_challenges_created ON challenge_challenges (created_at DESC);

CREATE TABLE challenge_covers (
    challenge_id  uuid        PRIMARY KEY REFERENCES challenge_challenges ON DELETE CASCADE,
    content_type  text        NOT NULL CHECK (content_type IN ('image/jpeg', 'image/png', 'image/webp')),
    data          bytea       NOT NULL,
    updated_at    timestamptz NOT NULL DEFAULT now()
);

-- Images do not compress: keep the bytes out of line without trying.
ALTER TABLE challenge_covers ALTER COLUMN data SET STORAGE EXTERNAL;

-- +goose Down
DROP TABLE challenge_covers;
DROP TABLE challenge_challenges;
