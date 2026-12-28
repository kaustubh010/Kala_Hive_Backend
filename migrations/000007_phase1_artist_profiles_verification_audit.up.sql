-- Phase 1: Artist profiles, verification audit trail, and admin actions

CREATE TABLE IF NOT EXISTS artist_profiles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    verification_status VARCHAR(20) NOT NULL DEFAULT 'unverified',
    verified_at TIMESTAMPTZ,
    verified_by UUID REFERENCES users(id) ON DELETE SET NULL,
    rejection_reason TEXT,
    bio TEXT,
    cover_image_url TEXT,
    instagram_handle VARCHAR(100),
    youtube_handle VARCHAR(100),
    website_url TEXT,
    portfolio_tags TEXT[] NOT NULL DEFAULT '{}',
    total_sales INT NOT NULL DEFAULT 0,
    average_rating NUMERIC(3, 2),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chk_artist_profiles_verification_status
        CHECK (verification_status IN ('unverified', 'pending', 'approved', 'rejected')),
    CONSTRAINT chk_artist_profiles_total_sales_non_negative CHECK (total_sales >= 0)
);

CREATE INDEX IF NOT EXISTS idx_artist_profiles_verification_status ON artist_profiles(verification_status);
CREATE INDEX IF NOT EXISTS idx_artist_profiles_verified_by ON artist_profiles(verified_by);

CREATE TABLE IF NOT EXISTS artist_verification_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    artist_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    sample_artwork_urls TEXT[] NOT NULL DEFAULT '{}',
    admin_notes TEXT,
    reviewed_by UUID REFERENCES users(id) ON DELETE SET NULL,
    reviewed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chk_artist_verification_requests_status
        CHECK (status IN ('pending', 'approved', 'rejected'))
);

CREATE INDEX IF NOT EXISTS idx_artist_verification_requests_artist_id ON artist_verification_requests(artist_id);
CREATE INDEX IF NOT EXISTS idx_artist_verification_requests_status ON artist_verification_requests(status);
CREATE INDEX IF NOT EXISTS idx_artist_verification_requests_reviewed_by ON artist_verification_requests(reviewed_by);

CREATE TABLE IF NOT EXISTS admin_actions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    admin_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    action_type VARCHAR(100) NOT NULL,
    entity_type VARCHAR(50) NOT NULL,
    entity_id UUID NOT NULL,
    metadata JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_admin_actions_admin_id ON admin_actions(admin_id);
CREATE INDEX IF NOT EXISTS idx_admin_actions_entity ON admin_actions(entity_type, entity_id);
CREATE INDEX IF NOT EXISTS idx_admin_actions_created_at ON admin_actions(created_at DESC);
