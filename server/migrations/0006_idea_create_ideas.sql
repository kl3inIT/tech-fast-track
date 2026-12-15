-- Ideas, their upvotes, comments and the people who want to join them. An
-- author is an account or a guest (the guest module's row, without a foreign
-- key across modules); an anonymous post still keeps its account, which only
-- an admin reveals. The nickname is copied when the post is written, so a
-- reroll does not rename earlier posts. Hidden content is read by admins only.
-- +goose Up
CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE TABLE idea_ideas (
    id                 uuid        PRIMARY KEY DEFAULT uuidv7(),
    title              text        NOT NULL CHECK (char_length(title) BETWEEN 1 AND 200),
    description        text        NOT NULL DEFAULT '' CHECK (char_length(description) <= 5000),
    -- The challenge module's row; NULL is "Đề tự do".
    challenge_id       uuid,
    -- Each need is {"kind": data|api|people|budget|tools|other, "text": ...}.
    needs              jsonb       NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(needs) = 'array'),
    status             text        NOT NULL DEFAULT 'new'
                                   CHECK (status IN ('new', 'under_review', 'planned', 'in_progress', 'done')),
    author_account_id  uuid,
    author_guest_id    uuid        NOT NULL,
    anonymous          boolean     NOT NULL,
    author_nickname    text        NOT NULL,
    vote_count         integer     NOT NULL DEFAULT 0 CHECK (vote_count >= 0),
    hidden_at          timestamptz,
    hidden_by          uuid,
    created_at         timestamptz NOT NULL DEFAULT now(),
    search_vector      tsvector    GENERATED ALWAYS AS (to_tsvector('simple', title || ' ' || description)) STORED,
    -- A guest is anonymous by nature.
    CHECK (author_account_id IS NOT NULL OR anonymous)
);

CREATE INDEX idea_ideas_created ON idea_ideas (created_at DESC, id DESC);
CREATE INDEX idea_ideas_challenge ON idea_ideas (challenge_id, created_at DESC) WHERE challenge_id IS NOT NULL;
CREATE INDEX idea_ideas_search ON idea_ideas USING gin (search_vector);
CREATE INDEX idea_ideas_title_trgm ON idea_ideas USING gin (title gin_trgm_ops);

-- One upvote per account, or per browser for a guest who has not signed in.
CREATE TABLE idea_votes (
    id          uuid        PRIMARY KEY DEFAULT uuidv7(),
    idea_id     uuid        NOT NULL REFERENCES idea_ideas ON DELETE CASCADE,
    account_id  uuid,
    guest_id    uuid,
    created_at  timestamptz NOT NULL DEFAULT now(),
    CHECK ((account_id IS NULL) <> (guest_id IS NULL))
);

CREATE UNIQUE INDEX idea_votes_account ON idea_votes (idea_id, account_id) WHERE account_id IS NOT NULL;
CREATE UNIQUE INDEX idea_votes_guest ON idea_votes (idea_id, guest_id) WHERE guest_id IS NOT NULL;

-- One level of replies: parent_id names a top-level comment.
CREATE TABLE idea_comments (
    id                 uuid        PRIMARY KEY DEFAULT uuidv7(),
    idea_id            uuid        NOT NULL REFERENCES idea_ideas ON DELETE CASCADE,
    parent_id          uuid        REFERENCES idea_comments ON DELETE CASCADE,
    body               text        NOT NULL CHECK (char_length(body) BETWEEN 1 AND 2000),
    author_account_id  uuid,
    author_guest_id    uuid        NOT NULL,
    anonymous          boolean     NOT NULL,
    author_nickname    text        NOT NULL,
    hidden_at          timestamptz,
    hidden_by          uuid,
    created_at         timestamptz NOT NULL DEFAULT now(),
    CHECK (author_account_id IS NOT NULL OR anonymous)
);

CREATE INDEX idea_comments_idea ON idea_comments (idea_id, created_at);

CREATE TABLE idea_joins (
    idea_id     uuid        NOT NULL REFERENCES idea_ideas ON DELETE CASCADE,
    account_id  uuid        NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (idea_id, account_id)
);

CREATE INDEX idea_joins_account ON idea_joins (account_id);

-- +goose Down
DROP TABLE idea_joins;
DROP TABLE idea_comments;
DROP TABLE idea_votes;
DROP TABLE idea_ideas;
