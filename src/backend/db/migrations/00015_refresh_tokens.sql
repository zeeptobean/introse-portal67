-- +goose Up
-- Refresh tokens of the stateless JWT authentication (ADR-003, NFR-06). Only
-- a SHA-256 digest of each token is stored. A token is used once: refreshing
-- marks it rotated and issues a successor in the same family, which keeps the
-- expiry of the first login. The sessions table is no longer used; it stays
-- because services migration 00001 copies it.
CREATE TABLE refresh_tokens (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    token_hash BYTEA NOT NULL UNIQUE CHECK (length(token_hash) = 32),
    user_id BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    family_id UUID NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    rotated_at TIMESTAMPTZ,
    revoked_at TIMESTAMPTZ
);
CREATE INDEX refresh_tokens_family_idx ON refresh_tokens (family_id);
CREATE INDEX refresh_tokens_user_idx ON refresh_tokens (user_id);
CREATE INDEX refresh_tokens_expiry_idx ON refresh_tokens (expires_at);

-- +goose Down
DROP TABLE refresh_tokens;
