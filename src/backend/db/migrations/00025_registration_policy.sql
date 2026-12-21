-- +goose Up
ALTER TABLE sections
    ADD COLUMN IF NOT EXISTS program_track TEXT NOT NULL DEFAULT 'STANDARD'
        CHECK (program_track IN ('STANDARD', 'PROJECT_BASED')),
    ADD COLUMN IF NOT EXISTS is_cross_enrollment_allowed BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE courses ADD COLUMN IF NOT EXISTS has_lab BOOLEAN NOT NULL DEFAULT false;

CREATE TABLE registration_windows (
    term_id BIGINT NOT NULL REFERENCES terms (id),
    program_track TEXT NOT NULL CHECK (program_track IN ('STANDARD', 'PROJECT_BASED')),
    cohort_year SMALLINT NOT NULL CHECK (cohort_year BETWEEN 2000 AND 2100),
    opens_at TIMESTAMPTZ NOT NULL,
    closes_at TIMESTAMPTZ NOT NULL,
    drop_deadline TIMESTAMPTZ NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('SCHEDULED', 'OPEN', 'SUSPENDED', 'CLOSED')),
    PRIMARY KEY (term_id, program_track, cohort_year),
    CHECK (opens_at < closes_at AND drop_deadline BETWEEN opens_at AND closes_at)
);

CREATE TABLE cross_registration_petitions (
    student_id BIGINT NOT NULL REFERENCES users (id),
    section_id BIGINT NOT NULL REFERENCES sections (id),
    purpose TEXT NOT NULL CHECK (char_length(btrim(purpose)) BETWEEN 1 AND 1000),
    status TEXT NOT NULL DEFAULT 'SUBMITTED' CHECK (status IN ('SUBMITTED', 'APPROVED', 'REJECTED')),
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    reviewed_by BIGINT REFERENCES users (id),
    reviewed_at TIMESTAMPTZ,
    PRIMARY KEY (student_id, section_id),
    CHECK ((status = 'SUBMITTED' AND reviewed_by IS NULL AND reviewed_at IS NULL)
        OR (status <> 'SUBMITTED' AND reviewed_by IS NOT NULL AND reviewed_at IS NOT NULL))
);

-- +goose Down
DROP TABLE cross_registration_petitions, registration_windows;
ALTER TABLE courses DROP COLUMN has_lab;
ALTER TABLE sections DROP COLUMN is_cross_enrollment_allowed, DROP COLUMN program_track;
