-- Allow pre-registration on selected coming_soon perks and mark those rows in
-- perk_requests. Additive and online-safe on live tables (constant defaults
-- only, no rewrite).
-- +goose Up
ALTER TABLE perk_perks
    ADD COLUMN preregister boolean NOT NULL DEFAULT false;

ALTER TABLE perk_requests
    ADD COLUMN kind text NOT NULL DEFAULT 'request' CHECK (kind IN ('request', 'preregister'));

-- +goose Down
ALTER TABLE perk_requests
    DROP COLUMN kind;

ALTER TABLE perk_perks
    DROP COLUMN preregister;
