ALTER TABLE users
    ALTER COLUMN role DROP DEFAULT,
    ALTER COLUMN role TYPE VARCHAR(20) USING role::text,
    ALTER COLUMN role SET DEFAULT 'BUYER',
    ADD CONSTRAINT chk_users_role CHECK (role IN ('BUYER', 'ARTIST', 'ADMIN'));

DROP TYPE IF EXISTS enum_user_role;

ALTER TABLE artworks
    ALTER COLUMN status DROP DEFAULT,
    ALTER COLUMN status TYPE VARCHAR(20) USING status::text,
    ALTER COLUMN status SET DEFAULT 'DRAFT',
    ADD CONSTRAINT chk_artworks_status CHECK (status IN ('DRAFT', 'PUBLISHED', 'SOLD', 'ARCHIVED'));

DROP TYPE IF EXISTS enum_artwork_status;
