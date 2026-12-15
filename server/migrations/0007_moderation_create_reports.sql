-- "Báo cáo" on an idea or a comment: why, by whom (the guest row every
-- writer's browser holds, and the account when signed in). One report per
-- browser and target.
-- +goose Up
CREATE TABLE moderation_reports (
    id                   uuid        PRIMARY KEY DEFAULT uuidv7(),
    target_type          text        NOT NULL CHECK (target_type IN ('idea', 'comment')),
    target_id            uuid        NOT NULL,
    reason               text        NOT NULL CHECK (reason IN ('abuse', 'personal_info', 'spam', 'other')),
    note                 text        NOT NULL DEFAULT '' CHECK (char_length(note) <= 500),
    reporter_account_id  uuid,
    reporter_guest_id    uuid        NOT NULL,
    created_at           timestamptz NOT NULL DEFAULT now(),
    UNIQUE (target_type, target_id, reporter_guest_id)
);

CREATE INDEX moderation_reports_created ON moderation_reports (created_at DESC, id DESC);

-- +goose Down
DROP TABLE moderation_reports;
