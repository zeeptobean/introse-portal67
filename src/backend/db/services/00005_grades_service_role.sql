-- +goose Up
-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'portal67_grades') THEN
        CREATE ROLE portal67_grades NOLOGIN;
    END IF;
END
$$;
-- +goose StatementEnd

GRANT USAGE ON SCHEMA academic TO portal67_grades;
GRANT SELECT ON academic.terms, academic.courses, academic.sections, academic.enrollments,
    academic.users, academic.grade_bands, academic.grades, academic.grade_revisions TO portal67_grades;
-- PostgreSQL requires UPDATE on at least one column to take row locks.
GRANT UPDATE (id) ON academic.sections, academic.enrollments TO portal67_grades;
GRANT INSERT (enrollment_id, score, graded_by, updated_at), UPDATE (score, graded_by, updated_at)
    ON academic.grades TO portal67_grades;
GRANT INSERT (enrollment_id, score, graded_by, created_at) ON academic.grade_revisions TO portal67_grades;
-- The existing trigger writes grade events without giving the grades role
-- permission to insert arbitrary events into the shared outbox.
ALTER FUNCTION academic.grade_event() SECURITY DEFINER;
ALTER FUNCTION academic.grade_event() SET search_path TO pg_catalog, pg_temp;
REVOKE EXECUTE ON FUNCTION academic.grade_event() FROM PUBLIC;
GRANT SELECT (published_at, created_at) ON academic.outbox TO portal67_grades;

-- +goose Down
REVOKE SELECT (published_at, created_at) ON academic.outbox FROM portal67_grades;
ALTER FUNCTION academic.grade_event() SECURITY INVOKER;
ALTER FUNCTION academic.grade_event() RESET search_path;
GRANT EXECUTE ON FUNCTION academic.grade_event() TO PUBLIC;
REVOKE INSERT (enrollment_id, score, graded_by, created_at) ON academic.grade_revisions FROM portal67_grades;
REVOKE INSERT (enrollment_id, score, graded_by, updated_at), UPDATE (score, graded_by, updated_at)
    ON academic.grades FROM portal67_grades;
REVOKE UPDATE (id) ON academic.sections, academic.enrollments FROM portal67_grades;
REVOKE SELECT ON academic.terms, academic.courses, academic.sections, academic.enrollments,
    academic.users, academic.grade_bands, academic.grades, academic.grade_revisions FROM portal67_grades;
REVOKE USAGE ON SCHEMA academic FROM portal67_grades;
