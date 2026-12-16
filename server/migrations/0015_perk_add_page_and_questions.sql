-- A perk's page (about, terms and their address) and the questions a request
-- answers, kept as the partner platform keeps them; a request keeps its answers
-- by question id, NULL for the rows kept before. Additive and online-safe on
-- live tables: constant defaults only, no rewrite, no data change. steps is
-- there since 0010.
-- +goose Up
ALTER TABLE perk_perks
    ADD COLUMN about     text  NOT NULL DEFAULT '' CHECK (char_length(about) <= 4000),
    ADD COLUMN terms     text  NOT NULL DEFAULT '' CHECK (char_length(terms) <= 4000),
    ADD COLUMN terms_url text  NOT NULL DEFAULT '' CHECK (char_length(terms_url) <= 2048),
    ADD COLUMN questions jsonb NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(questions) = 'array');

ALTER TABLE perk_requests
    ADD COLUMN answers jsonb CHECK (answers IS NULL OR jsonb_typeof(answers) = 'object');

-- +goose Down
ALTER TABLE perk_requests
    DROP COLUMN answers;

ALTER TABLE perk_perks
    DROP COLUMN questions,
    DROP COLUMN terms_url,
    DROP COLUMN terms,
    DROP COLUMN about;
