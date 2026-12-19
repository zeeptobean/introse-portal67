-- +goose Up
-- Keep older attempts and their foreign keys intact on upgrades. Only the
-- active or most recent attempt can be reactivated for a student/section.
ALTER TABLE registration.enrollments ADD COLUMN IF NOT EXISTS historical boolean NOT NULL DEFAULT false;
WITH ranked AS (
    SELECT id, row_number() OVER (
        PARTITION BY student_id, section_id ORDER BY (status = 'enrolled') DESC, registered_at DESC, id DESC
    ) AS attempt FROM registration.enrollments
)
UPDATE registration.enrollments e SET historical = true FROM ranked r WHERE r.id = e.id AND r.attempt > 1;
CREATE UNIQUE INDEX IF NOT EXISTS enrollments_current_pair_idx
    ON registration.enrollments (student_id, section_id) WHERE NOT historical;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION registration.count_seats() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    effective_capacity integer;
BEGIN
    IF TG_OP = 'INSERT' OR OLD.status = 'cancelled' THEN
        IF NEW.status = 'enrolled' THEN
            UPDATE registration.section_seats SET active_count = active_count + 1 WHERE section_id = NEW.section_id;
        END IF;
    ELSIF OLD.status = 'enrolled' AND NEW.status = 'cancelled' THEN
        UPDATE registration.section_seats
        SET active_count = active_count - 1,
            capacity = CASE WHEN pending_capacity IS NOT NULL THEN greatest(pending_capacity, active_count - 1) ELSE capacity END,
            pending_capacity = CASE WHEN pending_capacity < active_count - 1 THEN pending_capacity END
        WHERE section_id = NEW.section_id RETURNING capacity INTO effective_capacity;
        UPDATE registration.sections SET capacity = effective_capacity
        WHERE id = NEW.section_id AND capacity <> effective_capacity;
    END IF;
    RETURN NEW;
END
$$;
-- +goose StatementEnd

-- Demo installations have an explicit Standard 2024 window. Leave
-- institutional terms and any existing window configuration untouched.
INSERT INTO registration.registration_windows
    (term_id, program_track, cohort_year, opens_at, closes_at, drop_deadline, status)
SELECT t.id, 'STANDARD', 2024, t.registration_opens_at, t.registration_closes_at, t.registration_closes_at, 'OPEN'
FROM registration.terms t
WHERE t.code = '2026-2' AND to_regclass('public.portal67_demo_migrations') IS NOT NULL
    AND NOT EXISTS (SELECT 1 FROM registration.registration_windows w WHERE w.term_id = t.id)
ON CONFLICT DO NOTHING;

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION registration.count_seats() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    effective_capacity integer;
BEGIN
    IF TG_OP = 'INSERT' THEN
        IF NEW.status = 'enrolled' THEN
            UPDATE registration.section_seats SET active_count = active_count + 1 WHERE section_id = NEW.section_id;
        END IF;
    ELSIF OLD.status = 'enrolled' AND NEW.status = 'cancelled' THEN
        UPDATE registration.section_seats
        SET active_count = active_count - 1,
            capacity = CASE WHEN pending_capacity IS NOT NULL THEN greatest(pending_capacity, active_count - 1) ELSE capacity END,
            pending_capacity = CASE WHEN pending_capacity < active_count - 1 THEN pending_capacity END
        WHERE section_id = NEW.section_id RETURNING capacity INTO effective_capacity;
        UPDATE registration.sections SET capacity = effective_capacity
        WHERE id = NEW.section_id AND capacity <> effective_capacity;
    END IF;
    RETURN NEW;
END
$$;
-- +goose StatementEnd

DROP INDEX IF EXISTS registration.enrollments_current_pair_idx;
ALTER TABLE registration.enrollments DROP COLUMN historical;
