-- +goose Up
-- Users sign in with their institutional identifier (FR-01, BR-18): the
-- student ID (MSSV) for students and the staff ID (MSCB) for everyone else.
UPDATE users SET institutional_id = upper(btrim(institutional_id))
WHERE institutional_id IS DISTINCT FROM upper(btrim(institutional_id));
ALTER TABLE users
    ALTER COLUMN institutional_id SET NOT NULL,
    ADD CONSTRAINT users_institutional_id_check
        CHECK (institutional_id = upper(btrim(institutional_id)) AND institutional_id <> '');

-- +goose Down
ALTER TABLE users
    DROP CONSTRAINT users_institutional_id_check,
    ALTER COLUMN institutional_id DROP NOT NULL;
