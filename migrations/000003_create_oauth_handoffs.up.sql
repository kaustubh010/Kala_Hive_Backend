CREATE TABLE IF NOT EXISTS oauth_handoffs (
    code_hash TEXT PRIMARY KEY,
    payload JSONB NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    consumed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_oauth_handoffs_expires_at ON oauth_handoffs(expires_at);
