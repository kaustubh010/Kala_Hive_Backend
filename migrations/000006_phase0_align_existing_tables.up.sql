-- Align users table with Backend Schema.md
ALTER TABLE users
    ALTER COLUMN phone_number TYPE VARCHAR(20),
    ADD COLUMN IF NOT EXISTS email_verified_at TIMESTAMPTZ;

-- Align artworks table with Backend Schema.md
ALTER TABLE artworks
    ADD COLUMN IF NOT EXISTS currency VARCHAR(3) NOT NULL DEFAULT 'INR',
    ADD COLUMN IF NOT EXISTS medium VARCHAR(100),
    ADD COLUMN IF NOT EXISTS style VARCHAR(100),
    ADD COLUMN IF NOT EXISTS search_vector tsvector
        GENERATED ALWAYS AS (
            to_tsvector('english', coalesce(title, '') || ' ' || coalesce(description, ''))
        ) STORED;

CREATE INDEX IF NOT EXISTS idx_artworks_status_featured ON artworks(status, is_featured);
CREATE INDEX IF NOT EXISTS idx_artworks_price ON artworks(price);
CREATE INDEX IF NOT EXISTS idx_artworks_search_vector ON artworks USING GIN (search_vector);

-- Align tags table with Backend Schema.md
ALTER TABLE tags
    ADD COLUMN IF NOT EXISTS slug TEXT,
    ADD COLUMN IF NOT EXISTS category VARCHAR(30) NOT NULL DEFAULT 'other';

UPDATE tags
SET slug = trim(both '-' from regexp_replace(lower(name), '[^a-z0-9]+', '-', 'g')) || '-' || substr(id::text, 1, 6)
WHERE slug IS NULL OR slug = '';

ALTER TABLE tags
    ALTER COLUMN slug SET NOT NULL,
    ADD CONSTRAINT uq_tags_slug UNIQUE (slug),
    ADD CONSTRAINT chk_tags_category CHECK (category IN ('style', 'medium', 'theme', 'other'));

CREATE INDEX IF NOT EXISTS idx_tags_category ON tags(category);
