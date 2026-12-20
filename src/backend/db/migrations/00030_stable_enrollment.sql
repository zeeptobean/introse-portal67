-- +goose Up
-- Keep older attempts and their foreign keys intact on upgrades. Only the
-- active or most recent attempt can be reactivated for a student/section.
ALTER TABLE enrollments ADD COLUMN IF NOT EXISTS historical boolean NOT NULL DEFAULT false;
WITH ranked AS (
    SELECT id, row_number() OVER (
        PARTITION BY student_id, section_id ORDER BY (status = 'enrolled') DESC, registered_at DESC, id DESC
    ) AS attempt FROM enrollments
)
UPDATE enrollments e SET historical = true FROM ranked r WHERE r.id = e.id AND r.attempt > 1;
CREATE UNIQUE INDEX IF NOT EXISTS enrollments_current_pair_idx
    ON enrollments (student_id, section_id) WHERE NOT historical;

-- +goose Down
DROP INDEX IF EXISTS enrollments_current_pair_idx;
ALTER TABLE enrollments DROP COLUMN historical;
