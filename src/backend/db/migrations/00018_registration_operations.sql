-- +goose Up
-- The durable receipt of each settled registration command (PA3
-- registration.operations, SM-01, ADR-007). A claim waits in the seat engine
-- as PENDING; the write-behind worker records it here as COMMITTED with its
-- enrollment or REJECTED with the rule that refused it. Drops are recorded
-- when they commit.
CREATE TABLE operations (
    id UUID PRIMARY KEY,
    student_id BIGINT NOT NULL REFERENCES users (id),
    section_id BIGINT NOT NULL REFERENCES sections (id),
    idempotency_key TEXT NOT NULL CHECK (btrim(idempotency_key) <> '' AND char_length(idempotency_key) <= 100),
    action TEXT NOT NULL CHECK (action IN ('ADD', 'DROP')),
    sequence_no BIGINT NOT NULL CHECK (sequence_no > 0),
    status TEXT NOT NULL CHECK (status IN ('COMMITTED', 'REJECTED')),
    error_code TEXT,
    enrollment_id BIGINT REFERENCES enrollments (id),
    accepted_at TIMESTAMPTZ NOT NULL,
    settled_at TIMESTAMPTZ NOT NULL,
    UNIQUE (student_id, idempotency_key),
    UNIQUE (student_id, section_id, sequence_no),
    CHECK (settled_at >= accepted_at),
    CHECK ((status = 'REJECTED') = (error_code IS NOT NULL)),
    CHECK (status = 'REJECTED' OR enrollment_id IS NOT NULL)
);
CREATE INDEX operations_enrollment_idx ON operations (enrollment_id);

-- +goose Down
DROP TABLE operations;
