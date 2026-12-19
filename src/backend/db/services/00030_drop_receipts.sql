-- +goose Up
-- Use a separate key namespace from pending ADD commands in Redis.
ALTER TABLE registration.operations ADD COLUMN IF NOT EXISTS drop_key text,
    ADD COLUMN IF NOT EXISTS drop_response jsonb;
CREATE UNIQUE INDEX IF NOT EXISTS operations_drop_key ON registration.operations(student_id,drop_key)
    WHERE drop_key IS NOT NULL;

-- +goose Down
ALTER TABLE registration.operations DROP COLUMN drop_key, DROP COLUMN drop_response;
