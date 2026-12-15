-- An admin dismisses the reports of an idea or a comment that breaks no
-- rule; dismissed reports leave the queue. Kept as when and by whom, as
-- Quackback keeps a dismissed merge suggestion
-- (packages/db/src/schema/merge-suggestions.ts:19-32).
-- +goose Up
ALTER TABLE moderation_reports
    ADD COLUMN dismissed_at timestamptz,
    ADD COLUMN dismissed_by uuid,
    ADD CONSTRAINT moderation_reports_dismissed CHECK ((dismissed_at IS NULL) = (dismissed_by IS NULL));

-- +goose Down
ALTER TABLE moderation_reports
    DROP CONSTRAINT moderation_reports_dismissed,
    DROP COLUMN dismissed_by,
    DROP COLUMN dismissed_at;
