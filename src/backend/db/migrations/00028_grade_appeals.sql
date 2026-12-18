-- +goose Up
CREATE TABLE appeal_windows (
    term_id BIGINT PRIMARY KEY REFERENCES terms(id),
    opens_at TIMESTAMPTZ NOT NULL,
    closes_at TIMESTAMPTZ NOT NULL CHECK (opens_at < closes_at),
    status TEXT NOT NULL CHECK (status IN ('OPEN', 'CLOSED'))
);
CREATE TABLE grade_appeals (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id UUID NOT NULL UNIQUE DEFAULT uuidv7(),
    enrollment_id BIGINT NOT NULL,
    component_name TEXT NOT NULL,
    reason TEXT NOT NULL CHECK (char_length(btrim(reason)) BETWEEN 1 AND 1000),
    status TEXT NOT NULL DEFAULT 'SUBMITTED' CHECK (status IN ('SUBMITTED', 'UNDER_REVIEW', 'APPROVED', 'REJECTED', 'COMPLETED')),
    version BIGINT NOT NULL DEFAULT 1 CHECK (version > 0),
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    FOREIGN KEY (enrollment_id, component_name) REFERENCES component_grades(enrollment_id, component_name)
);
CREATE UNIQUE INDEX grade_appeals_one_open ON grade_appeals (enrollment_id, component_name)
    WHERE status IN ('SUBMITTED', 'UNDER_REVIEW', 'APPROVED');
CREATE TABLE grade_appeal_events (
    appeal_id BIGINT NOT NULL REFERENCES grade_appeals(id),
    version BIGINT NOT NULL CHECK (version > 1),
    status TEXT NOT NULL CHECK (status IN ('UNDER_REVIEW', 'APPROVED', 'REJECTED', 'COMPLETED')),
    actor_id BIGINT NOT NULL REFERENCES users(id),
    reason TEXT NOT NULL CHECK (char_length(btrim(reason)) BETWEEN 1 AND 1000),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (appeal_id, version)
);
ALTER TABLE grade_corrections ADD COLUMN appeal_id BIGINT UNIQUE REFERENCES grade_appeals(id);

-- +goose Down
ALTER TABLE grade_corrections DROP COLUMN appeal_id;
DROP TABLE grade_appeal_events, grade_appeals, appeal_windows;
