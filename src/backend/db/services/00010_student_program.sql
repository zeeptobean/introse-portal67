-- +goose Up
-- The program track (BR-06, ADR-008) and cohort of a student, carried in
-- their access token (ADR-003). Other roles have neither. A database created
-- after legacy migration 00014 already has the columns, because 00001 copied
-- them from public.users.
ALTER TABLE identity.users
    ADD COLUMN IF NOT EXISTS program_track TEXT,
    ADD COLUMN IF NOT EXISTS cohort_year SMALLINT,
    DROP CONSTRAINT IF EXISTS users_program_track_check,
    DROP CONSTRAINT IF EXISTS users_cohort_year_check,
    ADD CONSTRAINT users_program_track_check CHECK (program_track IN ('STANDARD', 'PROJECT_BASED')),
    ADD CONSTRAINT users_cohort_year_check CHECK (cohort_year BETWEEN 2000 AND 2100);

-- Existing students follow the standard track. Their cohort is the intake
-- year in the first two digits of the MSSV.
UPDATE identity.users SET program_track = 'STANDARD',
    cohort_year = CASE WHEN institutional_id ~ '^[0-9]{2}' THEN 2000 + left(institutional_id, 2)::int END
WHERE role = 'STUDENT' AND program_track IS NULL;

-- +goose Down
ALTER TABLE identity.users DROP COLUMN cohort_year, DROP COLUMN program_track;
