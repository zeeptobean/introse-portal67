-- +goose Up
-- Refresh tokens replace server-side sessions (ADR-003, NFR-06). See legacy
-- migration 00015.
CREATE TABLE identity.refresh_tokens (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    token_hash BYTEA NOT NULL UNIQUE CHECK (length(token_hash) = 32),
    user_id BIGINT NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    family_id UUID NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    rotated_at TIMESTAMPTZ,
    revoked_at TIMESTAMPTZ
);
CREATE INDEX refresh_tokens_family_idx ON identity.refresh_tokens (family_id);
CREATE INDEX refresh_tokens_user_idx ON identity.refresh_tokens (user_id);
CREATE INDEX refresh_tokens_expiry_idx ON identity.refresh_tokens (expires_at);
GRANT SELECT, INSERT, UPDATE, DELETE ON identity.refresh_tokens TO portal67_identity;
GRANT USAGE, SELECT ON SEQUENCE identity.refresh_tokens_id_seq TO portal67_identity;

DROP TABLE identity.sessions;

-- +goose Down
CREATE TABLE identity.sessions (LIKE public.sessions INCLUDING ALL);
GRANT SELECT, INSERT, UPDATE, DELETE ON identity.sessions TO portal67_identity;
DROP TABLE identity.refresh_tokens;
