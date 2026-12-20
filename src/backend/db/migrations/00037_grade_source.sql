-- +goose Up
-- The existing grade outbox serializes the grade row. A full publication
-- gets one sheet alert, while later corrections still need their own alert.
ALTER TABLE grades ADD COLUMN IF NOT EXISTS grade_source TEXT
    CHECK (grade_source IN ('FINALIZATION', 'CORRECTION'));

-- +goose Down
ALTER TABLE grades DROP COLUMN grade_source;
