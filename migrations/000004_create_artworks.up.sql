CREATE TYPE enum_artwork_status AS ENUM ('DRAFT', 'PUBLISHED', 'SOLD', 'ARCHIVED');

CREATE TABLE IF NOT EXISTS artworks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    artist_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    title TEXT NOT NULL,
    slug TEXT NOT NULL UNIQUE,
    description TEXT,
    price BIGINT,
    status enum_artwork_status NOT NULL DEFAULT 'DRAFT',
    is_featured BOOLEAN NOT NULL DEFAULT false,
    view_count BIGINT NOT NULL DEFAULT 0,
    favorite_count BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT artworks_price_non_negative CHECK (
        price IS NULL
        OR price >= 0
    ),
    CONSTRAINT artworks_view_count_non_negative CHECK (view_count >= 0),
    CONSTRAINT artworks_favorite_count_non_negative CHECK (favorite_count >= 0)
);

CREATE TABLE IF NOT EXISTS uploaded_files (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    storage_key TEXT NOT NULL,
    file_url TEXT NOT NULL,
    file_name TEXT,
    mime_type VARCHAR(100),
    file_size BIGINT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT uploaded_files_file_size_non_negative CHECK (
        file_size IS NULL
        OR file_size >= 0
    )
);

CREATE TABLE IF NOT EXISTS artwork_images (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    artwork_id UUID NOT NULL REFERENCES artworks(id) ON DELETE CASCADE,
    image_url TEXT NOT NULL,
    file_id UUID NOT NULL REFERENCES uploaded_files(id) ON DELETE RESTRICT,
    is_primary BOOLEAN NOT NULL DEFAULT false,
    display_order INT NOT NULL DEFAULT 0,
    alt_text TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT artwork_images_display_order_non_negative CHECK (display_order >= 0),
    CONSTRAINT artwork_images_unique_file UNIQUE (artwork_id, file_id)
);

CREATE TABLE IF NOT EXISTS tags (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS artwork_tags (
    artwork_id UUID NOT NULL REFERENCES artworks(id) ON DELETE CASCADE,
    tag_id UUID NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (artwork_id, tag_id)
);

CREATE INDEX IF NOT EXISTS idx_artworks_artist_id ON artworks(artist_id);

CREATE INDEX IF NOT EXISTS idx_artworks_status ON artworks(status);

CREATE INDEX IF NOT EXISTS idx_artworks_created_at ON artworks(created_at DESC);

CREATE INDEX IF NOT EXISTS idx_uploaded_files_owner_id ON uploaded_files(owner_id);

CREATE INDEX IF NOT EXISTS idx_artwork_images_artwork_id ON artwork_images(artwork_id);

CREATE INDEX IF NOT EXISTS idx_artwork_images_file_id ON artwork_images(file_id);

CREATE INDEX IF NOT EXISTS idx_artwork_tags_tag_id ON artwork_tags(tag_id);

CREATE UNIQUE INDEX IF NOT EXISTS idx_one_primary_image_per_artwork ON artwork_images(artwork_id)
WHERE
    is_primary = true;