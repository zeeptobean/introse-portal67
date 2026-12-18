-- +goose Up
CREATE SEQUENCE registration.seat_reconcile_version;
GRANT USAGE ON SEQUENCE registration.seat_reconcile_version TO portal67_registration;
ALTER TABLE registration.operations
    ADD COLUMN IF NOT EXISTS seat_release_pending BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE registration.operations
    DROP CONSTRAINT IF EXISTS operations_seat_release_pending_check,
    ADD CONSTRAINT operations_seat_release_pending_check
        CHECK (NOT seat_release_pending OR (action = 'DROP' AND status = 'COMMITTED'));
CREATE INDEX IF NOT EXISTS operations_seat_release_idx ON registration.operations (accepted_at, id)
    WHERE seat_release_pending;

-- +goose Down
DROP SEQUENCE registration.seat_reconcile_version;
DROP INDEX IF EXISTS registration.operations_seat_release_idx;
ALTER TABLE registration.operations
    DROP CONSTRAINT IF EXISTS operations_seat_release_pending_check,
    DROP COLUMN IF EXISTS seat_release_pending;
