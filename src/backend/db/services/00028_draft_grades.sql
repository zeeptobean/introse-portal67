-- +goose Up
-- Before reactivation, every active enrollment was on its first version.
ALTER TABLE grades.grades ADD COLUMN IF NOT EXISTS enrollment_version bigint NOT NULL DEFAULT 1 CHECK (enrollment_version > 0);
ALTER TABLE registration.grades ADD COLUMN IF NOT EXISTS enrollment_version bigint NOT NULL DEFAULT 1 CHECK (enrollment_version > 0);
ALTER TABLE grades.grade_sheets ADD COLUMN total_only boolean NOT NULL DEFAULT false;
-- A draft belongs to one enrollment cycle. A drop and subsequent add keep the
-- same enrollment ID but must never restore an old draft to the new attempt.
ALTER TABLE grades.component_grades ADD COLUMN enrollment_version bigint;
UPDATE grades.component_grades g SET enrollment_version = e.version FROM grades.enrollments e WHERE e.id = g.enrollment_id;
ALTER TABLE grades.component_grades ALTER COLUMN enrollment_version SET NOT NULL;
ALTER TABLE grades.grade_revisions
    ADD COLUMN IF NOT EXISTS component_name text,
    ADD COLUMN IF NOT EXISTS previous_score numeric;

-- +goose StatementBegin
CREATE FUNCTION grades.audit_component_score() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'UPDATE' AND OLD.score = NEW.score AND OLD.enrollment_version = NEW.enrollment_version THEN
        RETURN NULL;
    END IF;
    INSERT INTO grades.grade_revisions (enrollment_id, component_name, previous_score, score, graded_by, created_at)
    VALUES (NEW.enrollment_id, NEW.component_name,
        CASE WHEN TG_OP = 'UPDATE' AND OLD.enrollment_version = NEW.enrollment_version THEN OLD.score END,
        NEW.score, NEW.graded_by, NEW.graded_at);
    RETURN NULL;
END
$$;
-- +goose StatementEnd
CREATE TRIGGER component_score_history AFTER INSERT OR UPDATE ON grades.component_grades
    FOR EACH ROW EXECUTE FUNCTION grades.audit_component_score();
REVOKE UPDATE, DELETE, TRUNCATE ON grades.grade_revisions FROM portal67_grades;
GRANT INSERT (component_name, previous_score) ON grades.grade_revisions TO portal67_grades;

-- +goose Down
-- Refuse a downgrade that would present draft edits as official total revisions.
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM grades.grade_revisions WHERE component_name IS NOT NULL) THEN
        RAISE EXCEPTION 'preserve component grade history before downgrading';
    END IF;
END
$$;
-- +goose StatementEnd
DROP TRIGGER component_score_history ON grades.component_grades;
DROP FUNCTION grades.audit_component_score();
ALTER TABLE grades.grade_revisions DROP COLUMN component_name, DROP COLUMN previous_score;
ALTER TABLE grades.component_grades DROP COLUMN enrollment_version;
ALTER TABLE grades.grade_sheets DROP COLUMN total_only;
ALTER TABLE grades.grades DROP COLUMN enrollment_version;
ALTER TABLE registration.grades DROP COLUMN enrollment_version;
