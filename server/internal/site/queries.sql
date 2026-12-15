-- name: GetSettings :one
SELECT product_name, hero_eyebrow, hero_title, hero_subtitle, updated_at FROM site_settings WHERE id = 1;

-- name: LockSettings :one
SELECT product_name, hero_eyebrow, hero_title, hero_subtitle, updated_at FROM site_settings WHERE id = 1 FOR UPDATE;

-- name: SaveSettings :one
UPDATE site_settings
SET product_name = @product_name, hero_eyebrow = @hero_eyebrow, hero_title = @hero_title,
    hero_subtitle = @hero_subtitle, updated_at = now(), updated_by = @updated_by
WHERE id = 1
RETURNING product_name, hero_eyebrow, hero_title, hero_subtitle, updated_at;
