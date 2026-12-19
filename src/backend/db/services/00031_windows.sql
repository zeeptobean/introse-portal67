-- +goose Up
ALTER TABLE registration.registration_windows ADD COLUMN id bigint GENERATED ALWAYS AS IDENTITY UNIQUE,
    ADD COLUMN version bigint NOT NULL DEFAULT 1 CHECK (version > 0);

-- +goose Down
ALTER TABLE registration.registration_windows DROP COLUMN id, DROP COLUMN version;
