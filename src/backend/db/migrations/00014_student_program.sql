-- +goose Up
-- The program track (BR-06, ADR-008) and cohort of a student, carried in
-- their access token (ADR-003). Other roles have neither.
ALTER TABLE users
    ADD COLUMN program_track TEXT CHECK (program_track IN ('STANDARD', 'PROJECT_BASED')),
    ADD COLUMN cohort_year SMALLINT CHECK (cohort_year BETWEEN 2000 AND 2100);

-- Existing students follow the standard track. Their cohort is the intake
-- year in the first two digits of the MSSV.
UPDATE users SET program_track = 'STANDARD',
    cohort_year = CASE WHEN institutional_id ~ '^[0-9]{2}' THEN 2000 + left(institutional_id, 2)::int END
WHERE role = 'STUDENT';

-- +goose Down
ALTER TABLE users DROP COLUMN cohort_year, DROP COLUMN program_track;
