-- The perks admins offer, their logos kept in the database as challenge
-- covers are, and the requests signed-in people make for them. A request is
-- decided once, as second-bite's seller is approved or rejected with a reason
-- (server/migrations/0017_seller_add_status_reason_and_search.sql).
-- +goose Up
CREATE TABLE perk_perks (
    id           uuid        PRIMARY KEY DEFAULT uuidv7(),
    name         text        NOT NULL CHECK (char_length(name) BETWEEN 1 AND 120),
    description  text        NOT NULL DEFAULT '' CHECK (char_length(description) <= 500),
    offer        text        NOT NULL DEFAULT '' CHECK (char_length(offer) <= 120),
    category     text        NOT NULL DEFAULT '' CHECK (char_length(category) <= 60),
    steps        text[]      NOT NULL DEFAULT '{}' CHECK (cardinality(steps) <= 10),
    featured     boolean     NOT NULL DEFAULT false,
    status       text        NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'archived')),
    sort_order   integer     NOT NULL DEFAULT 0,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    CHECK (NOT (featured AND status = 'archived'))
);

-- At most one perk is featured.
CREATE UNIQUE INDEX perk_perks_one_featured ON perk_perks ((true)) WHERE featured;

CREATE TABLE perk_logos (
    perk_id       uuid        PRIMARY KEY REFERENCES perk_perks ON DELETE CASCADE,
    content_type  text        NOT NULL CHECK (content_type IN ('image/jpeg', 'image/png', 'image/webp')),
    data          bytea       NOT NULL,
    updated_at    timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE perk_logos ALTER COLUMN data SET STORAGE EXTERNAL;

-- account_id and idea_id name rows of other modules, so they carry no
-- foreign key, as moderation_reports' target_id does not.
CREATE TABLE perk_requests (
    id           uuid        PRIMARY KEY DEFAULT uuidv7(),
    perk_id      uuid        NOT NULL REFERENCES perk_perks ON DELETE CASCADE,
    account_id   uuid        NOT NULL,
    idea_id      uuid,
    purpose      text        NOT NULL CHECK (char_length(purpose) BETWEEN 1 AND 1000),
    status       text        NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'declined')),
    admin_note   text        NOT NULL DEFAULT '' CHECK (char_length(admin_note) <= 500),
    decided_by   uuid,
    decided_at   timestamptz,
    created_at   timestamptz NOT NULL DEFAULT now(),
    CHECK ((status = 'pending') = (decided_at IS NULL) AND (decided_at IS NULL) = (decided_by IS NULL))
);

-- One open request per account per perk.
CREATE UNIQUE INDEX perk_requests_one_pending ON perk_requests (perk_id, account_id) WHERE status = 'pending';
CREATE INDEX perk_requests_account ON perk_requests (account_id, created_at DESC);
CREATE INDEX perk_requests_created ON perk_requests (created_at DESC);

-- +goose Down
DROP TABLE perk_requests;
DROP TABLE perk_logos;
DROP TABLE perk_perks;
