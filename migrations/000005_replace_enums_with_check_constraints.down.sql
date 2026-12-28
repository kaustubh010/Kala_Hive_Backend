CREATE TYPE enum_user_role AS ENUM ('BUYER', 'ARTIST', 'ADMIN');

ALTER TABLE users
    DROP CONSTRAINT IF EXISTS chk_users_role,
    ALTER COLUMN role DROP DEFAULT,
    ALTER COLUMN role TYPE enum_user_role USING role::enum_user_role,
    ALTER COLUMN role SET DEFAULT 'BUYER'::enum_user_role;

CREATE TYPE enum_artwork_status AS ENUM ('DRAFT', 'PUBLISHED', 'SOLD', 'ARCHIVED');

ALTER TABLE artworks
    DROP CONSTRAINT IF EXISTS chk_artworks_status,
    ALTER COLUMN status DROP DEFAULT,
    ALTER COLUMN status TYPE enum_artwork_status USING status::enum_artwork_status,
    ALTER COLUMN status SET DEFAULT 'DRAFT'::enum_artwork_status;
