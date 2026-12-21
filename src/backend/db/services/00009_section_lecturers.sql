-- +goose Up
-- Teaching assignments (PA3 academic.section_lecturers): a section has one
-- primary lecturer and may have co-lecturers and teaching assistants.
-- academic owns them and publishes academic.section_lecturer.* events;
-- grades keeps a projection to authorize grade entry. sections.lecturer_id
-- stays as the primary lecturer, and a trigger keeps the PRIMARY assignment
-- in step with it.
CREATE TABLE academic.section_lecturers (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    section_id BIGINT NOT NULL REFERENCES academic.sections (id),
    lecturer_id BIGINT NOT NULL REFERENCES academic.users (id),
    role TEXT NOT NULL CHECK (role IN ('PRIMARY', 'CO_LECTURER', 'TA')),
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    version BIGINT NOT NULL DEFAULT 1,
    UNIQUE (section_id, lecturer_id)
);
CREATE UNIQUE INDEX section_lecturers_primary_idx ON academic.section_lecturers (section_id) WHERE role = 'PRIMARY';
CREATE INDEX section_lecturers_lecturer_idx ON academic.section_lecturers (lecturer_id);

-- The projection accepts what academic publishes; academic enforces one
-- assignment per lecturer and one primary lecturer per section. Without those
-- constraints here, replaying old events cannot collide with newer rows.
CREATE TABLE grades.section_lecturers (
    id BIGINT PRIMARY KEY,
    section_id BIGINT NOT NULL REFERENCES grades.sections (id),
    lecturer_id BIGINT NOT NULL,
    role TEXT NOT NULL,
    assigned_at TIMESTAMPTZ NOT NULL,
    version BIGINT NOT NULL
);
CREATE INDEX section_lecturers_assignment_idx ON grades.section_lecturers (section_id, lecturer_id);

-- +goose StatementBegin
CREATE FUNCTION academic.sync_primary_lecturer() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    DELETE FROM academic.section_lecturers
    WHERE section_id = NEW.id AND role = 'PRIMARY' AND lecturer_id <> NEW.lecturer_id;
    INSERT INTO academic.section_lecturers AS sl (section_id, lecturer_id, role)
    VALUES (NEW.id, NEW.lecturer_id, 'PRIMARY')
    ON CONFLICT (section_id, lecturer_id) DO UPDATE SET role = 'PRIMARY'
    WHERE sl.role <> 'PRIMARY';
    RETURN NULL;
END
$$;
-- +goose StatementEnd

-- section_outbox sorts before section_primary_lecturer, so a new section is
-- published before its primary assignment.
CREATE TRIGGER section_primary_lecturer AFTER INSERT OR UPDATE OF lecturer_id ON academic.sections
    FOR EACH ROW EXECUTE FUNCTION academic.sync_primary_lecturer();
CREATE TRIGGER section_lecturer_version BEFORE UPDATE ON academic.section_lecturers FOR EACH ROW
    EXECUTE FUNCTION portal67_events.bump_version('version');
CREATE TRIGGER section_lecturer_outbox AFTER INSERT OR UPDATE OR DELETE ON academic.section_lecturers FOR EACH ROW
    EXECUTE FUNCTION academic.catalog_event('section_lecturer');

-- Publishes an event for every existing primary lecturer. The grades
-- projection is filled here as well, so grading works before the events
-- are consumed; the events then find the same versions and change nothing.
INSERT INTO academic.section_lecturers (section_id, lecturer_id, role)
SELECT id, lecturer_id, 'PRIMARY' FROM academic.sections;
INSERT INTO grades.section_lecturers (id, section_id, lecturer_id, role, assigned_at, version)
SELECT sl.id, sl.section_id, sl.lecturer_id, sl.role, sl.assigned_at, sl.version
FROM academic.section_lecturers sl
WHERE EXISTS (SELECT 1 FROM grades.sections s WHERE s.id = sl.section_id);

GRANT SELECT, INSERT, UPDATE, DELETE ON academic.section_lecturers TO portal67_academic;
GRANT USAGE, SELECT ON SEQUENCE academic.section_lecturers_id_seq TO portal67_academic;
GRANT SELECT, INSERT, UPDATE, DELETE ON grades.section_lecturers TO portal67_grades;

-- +goose Down
DROP TABLE grades.section_lecturers;
DROP TRIGGER section_lecturer_outbox ON academic.section_lecturers;
DROP TRIGGER section_lecturer_version ON academic.section_lecturers;
DROP TRIGGER section_primary_lecturer ON academic.sections;
DROP FUNCTION academic.sync_primary_lecturer();
DROP TABLE academic.section_lecturers;
