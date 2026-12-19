-- +goose Up
ALTER TABLE academic.sections ADD COLUMN IF NOT EXISTS publication_status TEXT NOT NULL DEFAULT 'PUBLISHED'
    CHECK (publication_status IN ('DRAFT','PUBLISHED','CLOSED'));
ALTER TABLE registration.sections ADD COLUMN IF NOT EXISTS publication_status TEXT NOT NULL DEFAULT 'PUBLISHED'
    CHECK (publication_status IN ('DRAFT','PUBLISHED','CLOSED'));

-- +goose Down
ALTER TABLE academic.sections DROP COLUMN publication_status;
ALTER TABLE registration.sections DROP COLUMN publication_status;
