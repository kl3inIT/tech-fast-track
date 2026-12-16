-- Perks signed-in members submit. A submission waits for an admin, who
-- approves it into a coming_soon perk crediting its submitter or declines it
-- with a reason, once, as ever-works' items are reviewed
-- (apps/web/lib/types/item.ts:28-35, lib/utils/review-notes.ts:17-43).
-- Additive and online-safe on live tables: a new table and a nullable column
-- without a default, no rewrite, no data change.
-- +goose Up
-- account_id, decided_by and submitted_by name accounts of the identity
-- module, so they carry no foreign key, as perk_requests.account_id does not.
CREATE TABLE perk_submissions (
    id             uuid        PRIMARY KEY DEFAULT uuidv7(),
    account_id     uuid        NOT NULL,
    name           text        NOT NULL CHECK (char_length(name) BETWEEN 1 AND 120),
    offer          text        NOT NULL CHECK (char_length(offer) BETWEEN 1 AND 120),
    description    text        NOT NULL DEFAULT '' CHECK (char_length(description) <= 500),
    category       text        NOT NULL DEFAULT '' CHECK (char_length(category) <= 60),
    terms_url      text        NOT NULL CHECK (char_length(terms_url) BETWEEN 1 AND 2048),
    submitter_note text        NOT NULL DEFAULT '' CHECK (char_length(submitter_note) <= 500),
    status         text        NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'declined')),
    admin_note     text        NOT NULL DEFAULT '' CHECK (char_length(admin_note) <= 500),
    perk_id        uuid        REFERENCES perk_perks (id) ON DELETE SET NULL,
    decided_by     uuid,
    decided_at     timestamptz,
    created_at     timestamptz NOT NULL DEFAULT now(),
    CHECK ((status = 'pending') = (decided_at IS NULL) AND (decided_at IS NULL) = (decided_by IS NULL)),
    CHECK (status <> 'declined' OR char_length(btrim(admin_note)) >= 10)
);

CREATE INDEX perk_submissions_account ON perk_submissions (account_id, created_at DESC);
CREATE INDEX perk_submissions_status ON perk_submissions (status, created_at DESC);
-- One pending submission per link, so two members sending it at once do not
-- both wait in the queue.
CREATE UNIQUE INDEX perk_submissions_one_pending_url ON perk_submissions (lower(btrim(terms_url))) WHERE status = 'pending';

ALTER TABLE perk_perks
    ADD COLUMN submitted_by uuid;

-- +goose Down
ALTER TABLE perk_perks
    DROP COLUMN submitted_by;

DROP TABLE perk_submissions;
