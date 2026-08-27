CREATE TYPE enum_user_role AS ENUM ('BUYER', 'ARTIST', 'ADMIN'); 

CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    role enum_user_role NOT NULL DEFAULT 'BUYER',
    email VARCHAR(100) UNIQUE NOT NULL,
    hashed_password TEXT,
    google_id VARCHAR(255) UNIQUE,
    user_name VARCHAR(50) UNIQUE NOT NULL,
    name VARCHAR(50) NOT NULL,
    avatar_url TEXT,
    phone_number VARCHAR(10),
    location TEXT,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    
    CONSTRAINT chk_auth_method CHECK (hashed_password IS NOT NULL OR google_id IS NOT NULL)
); 

CREATE INDEX IF NOT EXISTS idx_users_email ON users(email); 
CREATE INDEX IF NOT EXISTS idx_users_userName ON users(user_name);