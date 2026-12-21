-- +goose Up
ALTER TABLE sections ADD COLUMN IF NOT EXISTS publication_status TEXT NOT NULL DEFAULT 'PUBLISHED'
    CHECK (publication_status IN ('DRAFT','PUBLISHED','CLOSED'));

-- +goose Down
ALTER TABLE sections DROP COLUMN publication_status;
