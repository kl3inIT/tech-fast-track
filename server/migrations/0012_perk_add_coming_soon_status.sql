-- Allow 'coming_soon' perks: listed after active ones, not requestable and
-- not featurable. Additive on live rows (drops and re-adds CHECK constraints
-- only, no data or default change).
-- +goose Up
ALTER TABLE perk_perks
    DROP CONSTRAINT perk_perks_status_check,
    DROP CONSTRAINT perk_perks_check,
    ADD CONSTRAINT perk_perks_status_check CHECK (status IN ('active', 'coming_soon', 'archived')),
    ADD CONSTRAINT perk_perks_check CHECK (NOT (featured AND status <> 'active'));

-- +goose Down
ALTER TABLE perk_perks
    DROP CONSTRAINT perk_perks_check,
    DROP CONSTRAINT perk_perks_status_check,
    ADD CONSTRAINT perk_perks_status_check CHECK (status IN ('active', 'archived')),
    ADD CONSTRAINT perk_perks_check CHECK (NOT (featured AND status = 'archived'));
