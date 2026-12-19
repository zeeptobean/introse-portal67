-- +goose Up
-- Users sign in with their institutional identifier (FR-01, BR-18). A database
-- created after legacy migration 00011 already has these rules on
-- identity.users, because 00001 copied them from public.users.
UPDATE identity.users SET institutional_id = upper(btrim(institutional_id))
WHERE institutional_id IS DISTINCT FROM upper(btrim(institutional_id));
ALTER TABLE identity.users
    ALTER COLUMN institutional_id SET NOT NULL,
    DROP CONSTRAINT IF EXISTS users_institutional_id_check,
    ADD CONSTRAINT users_institutional_id_check
        CHECK (institutional_id = upper(btrim(institutional_id)) AND institutional_id <> '');

-- +goose Down
ALTER TABLE identity.users
    DROP CONSTRAINT users_institutional_id_check,
    ALTER COLUMN institutional_id DROP NOT NULL;
