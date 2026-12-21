-- +goose Up
CREATE TABLE grades.appeal_windows (
    term_id BIGINT PRIMARY KEY REFERENCES grades.terms(id),
    opens_at TIMESTAMPTZ NOT NULL,
    closes_at TIMESTAMPTZ NOT NULL CHECK (opens_at < closes_at),
    status TEXT NOT NULL CHECK (status IN ('OPEN', 'CLOSED'))
);
CREATE TABLE grades.grade_appeals (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id UUID NOT NULL UNIQUE DEFAULT uuidv7(),
    enrollment_id BIGINT NOT NULL,
    component_name TEXT NOT NULL,
    reason TEXT NOT NULL CHECK (char_length(btrim(reason)) BETWEEN 1 AND 1000),
    status TEXT NOT NULL DEFAULT 'SUBMITTED' CHECK (status IN ('SUBMITTED', 'UNDER_REVIEW', 'APPROVED', 'REJECTED', 'COMPLETED')),
    version BIGINT NOT NULL DEFAULT 1 CHECK (version > 0),
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    FOREIGN KEY (enrollment_id, component_name) REFERENCES grades.component_grades(enrollment_id, component_name)
);
CREATE UNIQUE INDEX grade_appeals_one_open ON grades.grade_appeals (enrollment_id, component_name)
    WHERE status IN ('SUBMITTED', 'UNDER_REVIEW', 'APPROVED');
CREATE TABLE grades.grade_appeal_events (
    appeal_id BIGINT NOT NULL REFERENCES grades.grade_appeals(id),
    version BIGINT NOT NULL CHECK (version > 1),
    status TEXT NOT NULL CHECK (status IN ('UNDER_REVIEW', 'APPROVED', 'REJECTED', 'COMPLETED')),
    actor_id BIGINT NOT NULL REFERENCES grades.users(id),
    reason TEXT NOT NULL CHECK (char_length(btrim(reason)) BETWEEN 1 AND 1000),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (appeal_id, version)
);
ALTER TABLE grades.grade_corrections ADD COLUMN appeal_id BIGINT UNIQUE REFERENCES grades.grade_appeals(id);

GRANT SELECT, INSERT, UPDATE ON grades.appeal_windows, grades.grade_appeals TO portal67_grades;
GRANT SELECT, INSERT ON grades.grade_appeal_events TO portal67_grades;
GRANT USAGE ON SEQUENCE grades.grade_appeals_id_seq TO portal67_grades;

-- +goose Down
ALTER TABLE grades.grade_corrections DROP COLUMN appeal_id;
DROP TABLE grades.grade_appeal_events, grades.grade_appeals, grades.appeal_windows;
