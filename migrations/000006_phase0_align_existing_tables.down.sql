DROP INDEX IF EXISTS idx_tags_category;

ALTER TABLE tags
    DROP CONSTRAINT IF EXISTS chk_tags_category,
    DROP CONSTRAINT IF EXISTS uq_tags_slug,
    DROP COLUMN IF EXISTS category,
    DROP COLUMN IF EXISTS slug;

DROP INDEX IF EXISTS idx_artworks_search_vector;
DROP INDEX IF EXISTS idx_artworks_price;
DROP INDEX IF EXISTS idx_artworks_status_featured;

ALTER TABLE artworks
    DROP COLUMN IF EXISTS search_vector,
    DROP COLUMN IF EXISTS style,
    DROP COLUMN IF EXISTS medium,
    DROP COLUMN IF EXISTS currency;

ALTER TABLE users
    DROP COLUMN IF EXISTS email_verified_at,
    ALTER COLUMN phone_number TYPE VARCHAR(10);
