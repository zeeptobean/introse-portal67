-- +goose Up
-- Grades takes ownership of the gradebook and publishes grade events on its own
-- stream. Stop academic-service and grades-service before applying this
-- migration, and start them together with the matching binaries afterwards.
-- Academic keeps the catalog and its enrollment projection. Terms keep
-- grading_scale_id as a reference to a grades-owned scale.
CREATE SCHEMA grades;

LOCK TABLE academic.users, academic.terms, academic.courses, academic.sections, academic.enrollments,
    academic.grading_scales, academic.grade_bands, academic.grades, academic.grade_revisions
    IN SHARE ROW EXCLUSIVE MODE;

DROP TRIGGER grade_outbox ON academic.grades;
DROP FUNCTION academic.grade_event(), academic.emit_grade(academic.grades);

-- Remove the interim access to academic from the grades API stage.
REVOKE ALL ON ALL TABLES IN SCHEMA academic FROM portal67_grades;
REVOKE USAGE ON SCHEMA academic FROM portal67_grades;

-- Moving the tables keeps their data, identity sequences, indexes and the
-- version trigger.
ALTER TABLE academic.grading_scales SET SCHEMA grades;
ALTER TABLE academic.grade_bands SET SCHEMA grades;
ALTER TABLE academic.grades SET SCHEMA grades;
ALTER TABLE academic.grade_revisions SET SCHEMA grades;

-- Grades projects the directory, catalog and roster from events. Seed the
-- projections from academic so grading continues without waiting for replay.
CREATE TABLE grades.outbox (LIKE academic.outbox INCLUDING ALL);
CREATE TABLE grades.inbox (LIKE academic.inbox INCLUDING ALL);
CREATE TABLE grades.users (LIKE academic.users INCLUDING ALL);
CREATE TABLE grades.terms (LIKE academic.terms INCLUDING ALL);
CREATE TABLE grades.courses (LIKE academic.courses INCLUDING ALL);
CREATE TABLE grades.sections (LIKE academic.sections INCLUDING ALL);
CREATE TABLE grades.enrollments (LIKE academic.enrollments INCLUDING ALL);
INSERT INTO grades.users SELECT * FROM academic.users;
INSERT INTO grades.terms OVERRIDING SYSTEM VALUE SELECT * FROM academic.terms;
INSERT INTO grades.courses OVERRIDING SYSTEM VALUE SELECT * FROM academic.courses;
INSERT INTO grades.sections OVERRIDING SYSTEM VALUE SELECT * FROM academic.sections;
INSERT INTO grades.enrollments OVERRIDING SYSTEM VALUE SELECT * FROM academic.enrollments;

-- +goose StatementBegin
DO $constraints$
DECLARE
    fk record;
    saved_path text := current_setting('search_path');
BEGIN
    -- An empty search path makes pg_get_constraintdef qualify every table.
    PERFORM set_config('search_path', 'pg_catalog', true);
    FOR fk IN
        SELECT con.conname AS name, src.relname AS source, src.relnamespace::regnamespace::text AS source_schema,
            dst.relnamespace::regnamespace::text AS target_schema,
            regexp_replace(pg_get_constraintdef(con.oid), 'REFERENCES (academic|grades)[.]', 'REFERENCES grades.') AS definition
        FROM pg_constraint con
        JOIN pg_class src ON src.oid = con.conrelid
        JOIN pg_class dst ON dst.oid = con.confrelid
        WHERE con.contype = 'f'
          AND src.relnamespace IN ('academic'::regnamespace, 'grades'::regnamespace)
          AND dst.relnamespace IN ('academic'::regnamespace, 'grades'::regnamespace)
    LOOP
        IF fk.source_schema = 'grades' AND fk.target_schema = 'academic' THEN
            -- A moved gradebook table now refers to the grades projection.
            EXECUTE format('ALTER TABLE grades.%I DROP CONSTRAINT %I', fk.source, fk.name);
            EXECUTE format('ALTER TABLE grades.%I ADD CONSTRAINT %I %s', fk.source, fk.name, fk.definition);
        ELSIF fk.source_schema = 'academic' THEN
            -- Copy relations between projected tables, including terms to scales.
            IF to_regclass(format('grades.%I', fk.source)) IS NOT NULL THEN
                EXECUTE format('ALTER TABLE grades.%I ADD CONSTRAINT %I %s', fk.source, fk.name, fk.definition);
            END IF;
            IF fk.target_schema = 'grades' THEN
                EXECUTE format('ALTER TABLE academic.%I DROP CONSTRAINT %I', fk.source, fk.name);
            END IF;
        END IF;
    END LOOP;
    PERFORM set_config('search_path', saved_path, true);
END
$constraints$;

CREATE FUNCTION grades.emit_grade(value grades.grades) RETURNS void LANGUAGE plpgsql AS $$
DECLARE
    roster_row record;
    kind text := 'grades.grade.recorded';
BEGIN
    SELECT e.student_id, e.section_id, (
        SELECT band.letter_grade FROM grades.grade_bands band
        WHERE band.grading_scale_id = term.grading_scale_id AND band.lower_bound <= value.score
        ORDER BY band.lower_bound DESC LIMIT 1
    ) AS letter_grade INTO STRICT roster_row
    FROM grades.enrollments e
    JOIN grades.sections section ON section.id = e.section_id
    JOIN grades.terms term ON term.id = section.term_id
    WHERE e.id = value.enrollment_id;
    IF value.orphaned_at IS NOT NULL THEN
        kind := 'grades.grade.orphaned';
    END IF;
    PERFORM portal67_events.emit('grades', kind, 'grade', value.enrollment_id, value.version, value.graded_by,
        to_jsonb(value) || to_jsonb(roster_row));
END
$$;

CREATE FUNCTION grades.grade_event() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'INSERT' OR NEW.version <> OLD.version OR NEW.orphaned_at IS DISTINCT FROM OLD.orphaned_at THEN
        PERFORM grades.emit_grade(NEW);
    END IF;
    RETURN NULL;
END
$$;
-- +goose StatementEnd

CREATE TRIGGER grade_outbox AFTER INSERT OR UPDATE ON grades.grades FOR EACH ROW
    EXECUTE FUNCTION grades.grade_event();

-- Moved tables keep their old grants until revoked.
REVOKE ALL ON ALL TABLES IN SCHEMA grades FROM portal67_academic;
REVOKE ALL ON ALL SEQUENCES IN SCHEMA grades FROM portal67_academic;
GRANT USAGE ON SCHEMA grades, portal67_events TO portal67_grades;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA grades TO portal67_grades;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA grades TO portal67_grades;

-- +goose Down
-- Stop academic-service and grades-service first. Publish the grades outbox
-- and let academic's enrollment projection catch up before rolling back:
-- this discards the grades projections and unpublished grade events.
DROP TRIGGER grade_outbox ON grades.grades;
DROP FUNCTION grades.grade_event(), grades.emit_grade(grades.grades);
REVOKE ALL ON ALL TABLES IN SCHEMA grades FROM portal67_grades;
REVOKE ALL ON ALL SEQUENCES IN SCHEMA grades FROM portal67_grades;
REVOKE USAGE ON SCHEMA grades FROM portal67_grades;

-- +goose StatementBegin
DO $constraints$
DECLARE
    fk record;
    saved_path text := current_setting('search_path');
BEGIN
    PERFORM set_config('search_path', 'pg_catalog', true);
    FOR fk IN
        SELECT con.conname AS name, src.relname AS source,
            replace(pg_get_constraintdef(con.oid), 'REFERENCES grades.', 'REFERENCES academic.') AS definition
        FROM pg_constraint con
        JOIN pg_class src ON src.oid = con.conrelid
        JOIN pg_class dst ON dst.oid = con.confrelid
        WHERE con.contype = 'f' AND src.relnamespace = 'grades'::regnamespace
          AND src.relname IN ('grades', 'grade_revisions')
          AND dst.relname IN ('enrollments', 'users')
    LOOP
        EXECUTE format('ALTER TABLE grades.%I DROP CONSTRAINT %I', fk.source, fk.name);
        EXECUTE format('ALTER TABLE grades.%I ADD CONSTRAINT %I %s', fk.source, fk.name, fk.definition);
    END LOOP;
    PERFORM set_config('search_path', saved_path, true);
END
$constraints$;
-- +goose StatementEnd

ALTER TABLE grades.grading_scales SET SCHEMA academic;
ALTER TABLE grades.grade_bands SET SCHEMA academic;
ALTER TABLE grades.grades SET SCHEMA academic;
ALTER TABLE grades.grade_revisions SET SCHEMA academic;
ALTER TABLE academic.terms ADD CONSTRAINT terms_grading_scale_id_fkey
    FOREIGN KEY (grading_scale_id) REFERENCES academic.grading_scales(id);
DROP SCHEMA grades CASCADE;

GRANT SELECT, INSERT, UPDATE, DELETE ON academic.grading_scales, academic.grade_bands,
    academic.grades, academic.grade_revisions TO portal67_academic;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA academic TO portal67_academic;

-- Restore the grade events and grades API access from 00002 and 00005.
-- +goose StatementBegin
CREATE FUNCTION academic.emit_grade(value academic.grades) RETURNS void LANGUAGE plpgsql AS $$
DECLARE
    roster_row record;
    kind text := 'academic.grade.recorded';
    version bigint := value.version;
BEGIN
    SELECT e.student_id, e.section_id, (
        SELECT band.letter_grade FROM academic.grade_bands band
        WHERE band.grading_scale_id = term.grading_scale_id AND band.lower_bound <= value.score
        ORDER BY band.lower_bound DESC LIMIT 1
    ) AS letter_grade INTO STRICT roster_row
    FROM academic.enrollments e
    JOIN academic.sections section ON section.id = e.section_id
    JOIN academic.terms term ON term.id = section.term_id
    WHERE e.id = value.enrollment_id;
    IF value.orphaned_at IS NOT NULL THEN
        kind := 'academic.grade.orphaned';
    END IF;
    PERFORM portal67_events.emit('academic', kind, 'grade', value.enrollment_id, version, value.graded_by,
        to_jsonb(value) || to_jsonb(roster_row));
END
$$;

CREATE FUNCTION academic.grade_event() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'INSERT' OR NEW.version <> OLD.version OR NEW.orphaned_at IS DISTINCT FROM OLD.orphaned_at THEN
        PERFORM academic.emit_grade(NEW);
    END IF;
    RETURN NULL;
END
$$;
-- +goose StatementEnd
CREATE TRIGGER grade_outbox AFTER INSERT OR UPDATE ON academic.grades FOR EACH ROW
    EXECUTE FUNCTION academic.grade_event();

GRANT USAGE ON SCHEMA academic TO portal67_grades;
GRANT SELECT ON academic.terms, academic.courses, academic.sections, academic.enrollments,
    academic.users, academic.grade_bands, academic.grades, academic.grade_revisions TO portal67_grades;
GRANT UPDATE (id) ON academic.sections, academic.enrollments TO portal67_grades;
GRANT INSERT (enrollment_id, score, graded_by, updated_at), UPDATE (score, graded_by, updated_at)
    ON academic.grades TO portal67_grades;
GRANT INSERT (enrollment_id, score, graded_by, created_at) ON academic.grade_revisions TO portal67_grades;
ALTER FUNCTION academic.grade_event() SECURITY DEFINER;
ALTER FUNCTION academic.grade_event() SET search_path TO pg_catalog, pg_temp;
REVOKE EXECUTE ON FUNCTION academic.grade_event() FROM PUBLIC;
GRANT SELECT (published_at, created_at) ON academic.outbox TO portal67_grades;
