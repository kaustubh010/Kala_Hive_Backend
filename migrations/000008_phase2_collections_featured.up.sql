-- Phase 2: Collections, collection_artworks, and scheduled featured_items

CREATE TABLE IF NOT EXISTS collections (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    artist_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(150) NOT NULL,
    slug TEXT NOT NULL UNIQUE,
    description TEXT,
    cover_image_url TEXT,
    is_public BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_collections_artist_id ON collections(artist_id);
CREATE INDEX IF NOT EXISTS idx_collections_is_public ON collections(is_public);

CREATE TABLE IF NOT EXISTS collection_artworks (
    collection_id UUID NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
    artwork_id UUID NOT NULL REFERENCES artworks(id) ON DELETE CASCADE,
    display_order INT NOT NULL DEFAULT 0,
    PRIMARY KEY (collection_id, artwork_id),
    CONSTRAINT chk_collection_artworks_display_order_non_negative CHECK (display_order >= 0)
);

CREATE INDEX IF NOT EXISTS idx_collection_artworks_artwork_id ON collection_artworks(artwork_id);

CREATE TABLE IF NOT EXISTS featured_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    item_type VARCHAR(20) NOT NULL,
    item_id UUID NOT NULL,
    position INT NOT NULL DEFAULT 0,
    starts_at TIMESTAMPTZ,
    ends_at TIMESTAMPTZ,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chk_featured_items_type CHECK (item_type IN ('artist', 'artwork')),
    CONSTRAINT chk_featured_items_position_non_negative CHECK (position >= 0),
    CONSTRAINT chk_featured_items_window CHECK (ends_at IS NULL OR starts_at IS NULL OR ends_at > starts_at),
    CONSTRAINT uq_featured_items_type_id UNIQUE (item_type, item_id)
);

CREATE INDEX IF NOT EXISTS idx_featured_items_active_pos ON featured_items(is_active, position ASC);
CREATE INDEX IF NOT EXISTS idx_featured_items_item ON featured_items(item_type, item_id);
