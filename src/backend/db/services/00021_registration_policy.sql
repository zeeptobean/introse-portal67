-- +goose Up
ALTER TABLE academic.sections
    ADD COLUMN IF NOT EXISTS program_track TEXT NOT NULL DEFAULT 'STANDARD'
        CHECK (program_track IN ('STANDARD', 'PROJECT_BASED')),
    ADD COLUMN IF NOT EXISTS is_cross_enrollment_allowed BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE academic.courses ADD COLUMN IF NOT EXISTS has_lab BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE registration.sections
    ADD COLUMN IF NOT EXISTS program_track TEXT NOT NULL DEFAULT 'STANDARD'
        CHECK (program_track IN ('STANDARD', 'PROJECT_BASED')),
    ADD COLUMN IF NOT EXISTS is_cross_enrollment_allowed BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE registration.courses ADD COLUMN IF NOT EXISTS has_lab BOOLEAN NOT NULL DEFAULT false;

UPDATE registration.sections p SET program_track = o.program_track,
    is_cross_enrollment_allowed = o.is_cross_enrollment_allowed
FROM academic.sections o WHERE p.id = o.id;
UPDATE registration.courses p SET has_lab = o.has_lab FROM academic.courses o WHERE p.id = o.id;

ALTER TABLE academic.users ADD COLUMN program_track TEXT, ADD COLUMN cohort_year SMALLINT;
UPDATE academic.users p SET program_track = o.program_track, cohort_year = o.cohort_year
FROM identity.users o WHERE p.id = o.id;

ALTER TABLE registration.users ADD COLUMN program_track TEXT, ADD COLUMN cohort_year SMALLINT;
UPDATE registration.users p SET program_track = o.program_track, cohort_year = o.cohort_year
FROM identity.users o WHERE p.id = o.id;

ALTER TABLE grades.users ADD COLUMN program_track TEXT, ADD COLUMN cohort_year SMALLINT;
UPDATE grades.users p SET program_track = o.program_track, cohort_year = o.cohort_year
FROM identity.users o WHERE p.id = o.id;

ALTER TABLE affairs.users ADD COLUMN program_track TEXT, ADD COLUMN cohort_year SMALLINT;
UPDATE affairs.users p SET program_track = o.program_track, cohort_year = o.cohort_year
FROM identity.users o WHERE p.id = o.id;

ALTER TABLE notification.users ADD COLUMN program_track TEXT, ADD COLUMN cohort_year SMALLINT;
UPDATE notification.users p SET program_track = o.program_track, cohort_year = o.cohort_year
FROM identity.users o WHERE p.id = o.id;

CREATE TABLE registration.registration_windows (
    term_id BIGINT NOT NULL REFERENCES registration.terms (id),
    program_track TEXT NOT NULL CHECK (program_track IN ('STANDARD', 'PROJECT_BASED')),
    cohort_year SMALLINT NOT NULL CHECK (cohort_year BETWEEN 2000 AND 2100),
    opens_at TIMESTAMPTZ NOT NULL,
    closes_at TIMESTAMPTZ NOT NULL,
    drop_deadline TIMESTAMPTZ NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('SCHEDULED', 'OPEN', 'SUSPENDED', 'CLOSED')),
    PRIMARY KEY (term_id, program_track, cohort_year),
    CHECK (opens_at < closes_at AND drop_deadline BETWEEN opens_at AND closes_at)
);

CREATE TABLE registration.cross_registration_petitions (
    student_id BIGINT NOT NULL REFERENCES registration.users (id),
    section_id BIGINT NOT NULL REFERENCES registration.sections (id),
    purpose TEXT NOT NULL CHECK (char_length(btrim(purpose)) BETWEEN 1 AND 1000),
    status TEXT NOT NULL DEFAULT 'SUBMITTED' CHECK (status IN ('SUBMITTED', 'APPROVED', 'REJECTED')),
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    reviewed_by BIGINT REFERENCES registration.users (id),
    reviewed_at TIMESTAMPTZ,
    PRIMARY KEY (student_id, section_id),
    CHECK ((status = 'SUBMITTED' AND reviewed_by IS NULL AND reviewed_at IS NULL)
        OR (status <> 'SUBMITTED' AND reviewed_by IS NOT NULL AND reviewed_at IS NOT NULL))
);
GRANT SELECT, INSERT, UPDATE ON registration.registration_windows, registration.cross_registration_petitions
    TO portal67_registration;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION identity.emit_user(value identity.users) RETURNS void LANGUAGE sql AS $$
    SELECT portal67_events.emit('identity',
        CASE WHEN value.is_active THEN 'identity.user.upserted' ELSE 'identity.user.deactivated' END,
        'user', value.id, value.version, 0, jsonb_build_object(
            'id', value.id, 'public_id', value.public_id, 'institutional_id', value.institutional_id, 'full_name', value.full_name,
            'email', value.email, 'role', value.role, 'is_active', value.is_active, 'version', value.version,
            'program_track', value.program_track, 'cohort_year', value.cohort_year
        ))
$$;
-- +goose StatementEnd
SELECT identity.emit_user(u) FROM identity.users u ORDER BY id;

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION identity.emit_user(value identity.users) RETURNS void LANGUAGE sql AS $$
    SELECT portal67_events.emit('identity',
        CASE WHEN value.is_active THEN 'identity.user.upserted' ELSE 'identity.user.deactivated' END,
        'user', value.id, value.version, 0, jsonb_build_object(
            'id', value.id, 'public_id', value.public_id, 'institutional_id', value.institutional_id, 'full_name', value.full_name,
            'email', value.email, 'role', value.role, 'is_active', value.is_active, 'version', value.version
        ))
$$;
-- +goose StatementEnd
DROP TABLE registration.cross_registration_petitions, registration.registration_windows;
ALTER TABLE academic.users DROP COLUMN cohort_year, DROP COLUMN program_track;
ALTER TABLE registration.users DROP COLUMN cohort_year, DROP COLUMN program_track;
ALTER TABLE grades.users DROP COLUMN cohort_year, DROP COLUMN program_track;
ALTER TABLE affairs.users DROP COLUMN cohort_year, DROP COLUMN program_track;
ALTER TABLE notification.users DROP COLUMN cohort_year, DROP COLUMN program_track;
ALTER TABLE registration.courses DROP COLUMN has_lab;
ALTER TABLE registration.sections DROP COLUMN is_cross_enrollment_allowed, DROP COLUMN program_track;
ALTER TABLE academic.courses DROP COLUMN has_lab;
ALTER TABLE academic.sections DROP COLUMN is_cross_enrollment_allowed, DROP COLUMN program_track;
