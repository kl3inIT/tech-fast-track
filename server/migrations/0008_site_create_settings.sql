-- The site's own words, which admins edit in "Cài đặt trang". The defaults
-- are neutral; production starts with them and nothing else.
-- +goose Up
CREATE TABLE site_settings (
    id             smallint    PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    product_name   text        NOT NULL CHECK (char_length(product_name) BETWEEN 1 AND 100),
    hero_eyebrow   text        NOT NULL CHECK (char_length(hero_eyebrow) <= 100),
    hero_title     text        NOT NULL CHECK (char_length(hero_title) BETWEEN 1 AND 200),
    hero_subtitle  text        NOT NULL CHECK (char_length(hero_subtitle) <= 500),
    updated_at     timestamptz NOT NULL DEFAULT now(),
    updated_by     uuid
);

INSERT INTO site_settings (product_name, hero_eyebrow, hero_title, hero_subtitle) VALUES (
    'Technology Fast Track',
    'Technology Fast Track',
    'Có ý tưởng công nghệ? Đưa nó đi nhanh hơn.',
    'Đăng ý tưởng, ghi rõ cần gì để làm, tìm người cùng làm và nhận hỗ trợ để làm thử.'
);

-- +goose Down
DROP TABLE site_settings;
