-- +goose Up
ALTER TABLE affairs.document_requests ADD COLUMN IF NOT EXISTS pickup_date date;
-- Prototype templates. Leave any institution-specific rules untouched.
UPDATE affairs.request_types SET required_evidence='{"fields":["issue_date"],"attachment":true}'
WHERE code IN ('ENGLISH_CERTIFICATE','IT_CERTIFICATE') AND required_evidence='{}';
UPDATE affairs.request_types SET required_evidence='{"fields":["exam_date"],"attachment":true}'
WHERE code='EXAM_POSTPONEMENT' AND required_evidence='{}';

-- +goose StatementBegin
CREATE FUNCTION identity.guard_identifier() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF OLD.institutional_id IS DISTINCT FROM NEW.institutional_id THEN
        RAISE EXCEPTION 'institutional identifier is immutable' USING ERRCODE='23514';
    END IF;
    RETURN NEW;
END
$$;
-- +goose StatementEnd
CREATE TRIGGER guard_identifier BEFORE UPDATE OF institutional_id ON identity.users
    FOR EACH ROW EXECUTE FUNCTION identity.guard_identifier();

GRANT UPDATE(pickup_date) ON affairs.document_requests TO portal67_affairs;

-- Only give the completed two-student demo section a synthetic rubric.
-- Never infer component scores for real legacy transcripts.
-- +goose StatementBegin
DO $$
DECLARE sid bigint;
BEGIN
    IF to_regclass('public.portal67_demo_migrations') IS NULL THEN RETURN; END IF;
    SELECT s.id INTO sid FROM grades.sections s
    JOIN grades.courses c ON c.id=s.course_id JOIN grades.terms t ON t.id=s.term_id
    JOIN grades.enrollments e ON e.section_id=s.id AND e.status='enrolled'
    LEFT JOIN grades.grades g ON g.enrollment_id=e.id AND g.enrollment_version=e.version
    WHERE c.code='CSC10001' AND t.code='2026-1' AND s.section_code='01'
      AND NOT EXISTS (SELECT FROM grades.grade_sheets sh WHERE sh.section_id=s.id)
    GROUP BY s.id HAVING count(*)=2 AND count(g.score)=2 AND min(g.score)=8.5 AND max(g.score)=9.2;
    IF sid IS NULL THEN RETURN; END IF;
    INSERT INTO grades.grade_sheets(section_id,status,version) VALUES(sid,'FINALIZED',3);
    INSERT INTO grades.grade_components VALUES(sid,'Coursework',4000),(sid,'Exam',6000);
    INSERT INTO grades.component_grades(section_id,enrollment_id,component_name,score,graded_by,graded_at,enrollment_version)
    SELECT sid,e.id,c.name,g.score,g.graded_by,g.updated_at,e.version
    FROM grades.enrollments e JOIN grades.grades g ON g.enrollment_id=e.id AND g.enrollment_version=e.version
    JOIN grades.grade_components c ON c.section_id=e.section_id
    WHERE e.section_id=sid AND e.status='enrolled';
    INSERT INTO grades.grade_sheet_events(section_id,version,status,actor_id,created_at)
    SELECT sid,3,'FINALIZED',id,'2026-07-05 10:00+07' FROM grades.users WHERE institutional_id='NV0002' AND role='ACADEMIC_STAFF';
END
$$;
-- +goose StatementEnd

-- +goose Down
DROP TRIGGER guard_identifier ON identity.users;
DROP FUNCTION identity.guard_identifier();
ALTER TABLE affairs.document_requests DROP COLUMN pickup_date;
