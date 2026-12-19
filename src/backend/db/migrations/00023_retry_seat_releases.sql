-- +goose Up
CREATE SEQUENCE seat_reconcile_version;
ALTER TABLE operations
    ADD COLUMN IF NOT EXISTS seat_release_pending BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE operations
    DROP CONSTRAINT IF EXISTS operations_seat_release_pending_check,
    ADD CONSTRAINT operations_seat_release_pending_check
        CHECK (NOT seat_release_pending OR (action = 'DROP' AND status = 'COMMITTED'));
CREATE INDEX IF NOT EXISTS operations_seat_release_idx ON operations (accepted_at, id)
    WHERE seat_release_pending;

-- +goose Down
DROP SEQUENCE seat_reconcile_version;
DROP INDEX IF EXISTS operations_seat_release_idx;
ALTER TABLE operations
    DROP CONSTRAINT IF EXISTS operations_seat_release_pending_check,
    DROP COLUMN IF EXISTS seat_release_pending;
