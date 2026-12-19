-- +goose Up
-- Classrooms and weekly section schedules (PA3). See legacy migration 00020.
-- They replace class_meetings in the split schemas: academic owns them and
-- publishes academic.classroom.* and academic.schedule.* events, and
-- registration keeps a projection for timetables and overlap warnings.
CREATE TABLE academic.classrooms (LIKE public.classrooms INCLUDING ALL);
ALTER TABLE academic.classrooms ADD COLUMN version BIGINT NOT NULL DEFAULT 1;
CREATE TABLE academic.section_schedules (LIKE public.section_schedules INCLUDING ALL);
ALTER TABLE academic.section_schedules
    ADD COLUMN version BIGINT NOT NULL DEFAULT 1,
    ADD CONSTRAINT section_schedules_section_id_fkey FOREIGN KEY (section_id) REFERENCES academic.sections (id),
    ADD CONSTRAINT section_schedules_classroom_id_fkey FOREIGN KEY (classroom_id) REFERENCES academic.classrooms (id);

CREATE TABLE registration.classrooms (LIKE academic.classrooms INCLUDING ALL);
CREATE TABLE registration.section_schedules (LIKE academic.section_schedules INCLUDING ALL);
ALTER TABLE registration.section_schedules
    ADD CONSTRAINT section_schedules_section_id_fkey FOREIGN KEY (section_id) REFERENCES registration.sections (id),
    ADD CONSTRAINT section_schedules_classroom_id_fkey FOREIGN KEY (classroom_id) REFERENCES registration.classrooms (id);

-- +goose StatementBegin
-- A section event lists the section's schedules with their rooms.
CREATE OR REPLACE FUNCTION academic.emit_catalog(entity text, data jsonb, deleted boolean DEFAULT false)
RETURNS void LANGUAGE plpgsql AS $$
DECLARE
    row_id bigint := (data->>'id')::bigint;
    version bigint := (data->>'version')::bigint;
BEGIN
    IF entity = 'section' AND NOT deleted THEN
        data := data || (
            SELECT jsonb_build_object(
                'course_code', c.code, 'course_name', c.name, 'credits', c.credits,
                'lecturer_name', u.full_name,
                'schedules', COALESCE((
                    SELECT jsonb_agg(to_jsonb(m) || jsonb_build_object(
                        'room_code', r.room_code, 'building', r.building, 'campus', r.campus) ORDER BY m.id)
                    FROM academic.section_schedules m JOIN academic.classrooms r ON r.id = m.classroom_id
                    WHERE m.section_id = row_id), '[]'::jsonb)
            )
            FROM academic.courses c JOIN academic.users u ON u.id = (data->>'lecturer_id')::bigint
            WHERE c.id = (data->>'course_id')::bigint
        );
    END IF;
    PERFORM portal67_events.emit('academic',
        'academic.' || entity || CASE WHEN deleted THEN '.deleted' ELSE '.upserted' END,
        entity, row_id, version + CASE WHEN deleted THEN 1 ELSE 0 END, 0, data);
END
$$;

-- Converts a clock time range to periods, as legacy migration 00020 does.
CREATE OR REPLACE FUNCTION pg_temp.period_range(starts_at TIME, ends_at TIME, OUT start_period SMALLINT, OUT end_period SMALLINT)
LANGUAGE sql AS $$
    WITH periods (n, starts, ends) AS (VALUES
        (1, '07:30'::time, '08:20'::time), (2, '08:20', '09:10'), (3, '09:10', '10:00'),
        (4, '10:00', '10:50'), (5, '10:50', '11:40'), (6, '13:30', '14:20'),
        (7, '14:20', '15:10'), (8, '15:10', '16:00'), (9, '16:00', '16:50'),
        (10, '16:50', '17:40'), (11, '17:50', '18:40'), (12, '18:40', '19:30'))
    SELECT s::smallint, greatest(s, e)::smallint FROM (
        SELECT coalesce((SELECT min(n) FROM periods WHERE ends > starts_at), 12) AS s,
            coalesce((SELECT max(n) FROM periods WHERE starts < ends_at), 1) AS e
    ) AS r
$$;
-- +goose StatementEnd

-- Classrooms are published before the schedules that use them.
CREATE TRIGGER classroom_version BEFORE UPDATE ON academic.classrooms FOR EACH ROW
    EXECUTE FUNCTION portal67_events.bump_version('version');
CREATE TRIGGER classroom_outbox AFTER INSERT OR UPDATE ON academic.classrooms FOR EACH ROW
    EXECUTE FUNCTION academic.catalog_event('classroom');
CREATE TRIGGER schedule_version BEFORE UPDATE ON academic.section_schedules FOR EACH ROW
    EXECUTE FUNCTION portal67_events.bump_version('version');
CREATE TRIGGER schedule_outbox AFTER INSERT OR UPDATE OR DELETE ON academic.section_schedules FOR EACH ROW
    EXECUTE FUNCTION academic.catalog_event('schedule');

-- The split copy of class_meetings holds the current meetings. Public holds
-- them only as they were at the split, so the public schedules converted from
-- those meetings are skipped; a fresh database has its demo schedules only in
-- public. Classrooms come from public, and rooms named only by a current
-- meeting are added as legacy migration 00020 adds them.
INSERT INTO academic.classrooms (id, room_code, building, campus, room_capacity, room_type)
OVERRIDING SYSTEM VALUE
SELECT id, room_code, building, campus, room_capacity, room_type FROM public.classrooms ORDER BY id;
SELECT setval(pg_get_serial_sequence('academic.classrooms', 'id'), coalesce(max(id), 1), count(*) > 0)
FROM academic.classrooms;
INSERT INTO academic.classrooms (room_code, building, campus, room_capacity, room_type)
SELECT r.code, coalesce(upper(substring(r.code FROM '^[A-Za-z]+')), 'TBA'), 'CS1_NV_CU', max(s.capacity),
    CASE WHEN r.code ILIKE 'lab%' THEN 'COMPUTER_LAB' ELSE 'THEORY' END
FROM academic.class_meetings m
JOIN academic.sections s ON s.id = m.section_id
CROSS JOIN LATERAL (SELECT left(coalesce(nullif(btrim(m.room), ''), 'TBA'), 20) AS code) AS r
WHERE NOT EXISTS (SELECT 1 FROM academic.classrooms c WHERE c.campus = 'CS1_NV_CU' AND c.room_code = r.code)
GROUP BY r.code
ORDER BY r.code;

INSERT INTO academic.section_schedules (id, section_id, classroom_id, session_type, day_of_week, start_period, end_period)
OVERRIDING SYSTEM VALUE
SELECT m.id, m.section_id, c.id, CASE c.room_type WHEN 'COMPUTER_LAB' THEN 'PRACTICE' ELSE 'THEORY' END,
    m.weekday + 1, p.start_period, p.end_period
FROM academic.class_meetings m
JOIN LATERAL (
    SELECT c.id, c.room_type FROM academic.classrooms c
    WHERE c.campus = 'CS1_NV_CU' AND c.room_code = left(coalesce(nullif(btrim(m.room), ''), 'TBA'), 20)
    ORDER BY c.id LIMIT 1
) AS c ON true
CROSS JOIN LATERAL pg_temp.period_range(m.starts_at, m.ends_at) AS p
ORDER BY m.id;
INSERT INTO academic.section_schedules (id, section_id, classroom_id, session_type, day_of_week, start_period, end_period)
OVERRIDING SYSTEM VALUE
SELECT p.id, p.section_id, p.classroom_id, p.session_type, p.day_of_week, p.start_period, p.end_period
FROM public.section_schedules p
WHERE NOT EXISTS (SELECT 1 FROM public.class_meetings m WHERE m.id = p.id)
    AND EXISTS (SELECT 1 FROM academic.sections s WHERE s.id = p.section_id)
ORDER BY p.id
ON CONFLICT (id) DO NOTHING;
SELECT setval(pg_get_serial_sequence('academic.section_schedules', 'id'), coalesce(max(id), 1), count(*) > 0)
FROM academic.section_schedules;
DROP FUNCTION pg_temp.period_range(TIME, TIME);

-- The projection starts with what academic has just published, so the
-- events find the same versions and change nothing.
INSERT INTO registration.classrooms OVERRIDING SYSTEM VALUE SELECT * FROM academic.classrooms;
INSERT INTO registration.section_schedules OVERRIDING SYSTEM VALUE
SELECT m.* FROM academic.section_schedules m
WHERE EXISTS (SELECT 1 FROM registration.sections s WHERE s.id = m.section_id);

DROP TABLE academic.class_meetings;
DROP TABLE registration.class_meetings;
DELETE FROM registration.catalog_versions WHERE entity = 'meeting';

GRANT SELECT, INSERT, UPDATE, DELETE ON academic.classrooms, academic.section_schedules TO portal67_academic;
GRANT USAGE, SELECT ON SEQUENCE academic.classrooms_id_seq, academic.section_schedules_id_seq TO portal67_academic;
GRANT SELECT, INSERT, UPDATE, DELETE ON registration.classrooms, registration.section_schedules TO portal67_registration;

-- +goose Down
-- The meetings are not restored.
DROP TABLE registration.section_schedules;
DROP TABLE registration.classrooms;
DROP TABLE academic.section_schedules;
DROP TABLE academic.classrooms;
