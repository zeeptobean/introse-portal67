-- +goose Up
-- Classrooms and weekly section schedules of PA3 (academic.classrooms,
-- academic.section_schedules). A schedule names its room, whether it is a
-- theory or practice session, the day (2 = Monday ... 8 = Sunday) and a
-- range of the twelve daily periods. Keys stay BIGINT identities.
CREATE TABLE classrooms (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    room_code VARCHAR(20) NOT NULL CHECK (btrim(room_code) <> ''),
    building VARCHAR(30) NOT NULL CHECK (btrim(building) <> ''),
    campus VARCHAR(20) NOT NULL CHECK (campus IN ('CS1_NV_CU', 'CS2_LINH_TRUNG')),
    room_capacity INTEGER NOT NULL CHECK (room_capacity > 0),
    room_type VARCHAR(20) NOT NULL CHECK (room_type IN ('THEORY', 'COMPUTER_LAB', 'HALL')),
    UNIQUE (campus, building, room_code)
);

CREATE TABLE section_schedules (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    section_id BIGINT NOT NULL REFERENCES sections (id),
    classroom_id BIGINT NOT NULL REFERENCES classrooms (id),
    session_type VARCHAR(15) NOT NULL DEFAULT 'THEORY' CHECK (session_type IN ('THEORY', 'PRACTICE')),
    day_of_week SMALLINT NOT NULL CHECK (day_of_week BETWEEN 2 AND 8),
    start_period SMALLINT NOT NULL CHECK (start_period BETWEEN 1 AND 12),
    end_period SMALLINT NOT NULL,
    CHECK (end_period BETWEEN start_period AND 12)
);
CREATE INDEX section_schedules_section_idx ON section_schedules (section_id, day_of_week, start_period);
CREATE INDEX section_schedules_room_day_idx ON section_schedules (classroom_id, day_of_week, start_period);

-- +goose StatementBegin
-- Converts a clock time range to periods. PA3 gives no period times; this
-- assumes 50-minute periods, 1-5 from 07:30 and 6-12 from 13:30 with a
-- break after period 10, which matches the PA2 examples (07:30-09:10 is
-- periods 1-2). A meeting covers every period it touches.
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

-- Every room named by a meeting becomes a classroom on the Nguyen Van Cu
-- campus, in the building its code starts with; a meeting without a room
-- gets the room "TBA". Staff correct the details later.
INSERT INTO classrooms (room_code, building, campus, room_capacity, room_type)
SELECT r.code, coalesce(upper(substring(r.code FROM '^[A-Za-z]+')), 'TBA'), 'CS1_NV_CU', max(s.capacity),
    CASE WHEN r.code ILIKE 'lab%' THEN 'COMPUTER_LAB' ELSE 'THEORY' END
FROM class_meetings m
JOIN sections s ON s.id = m.section_id
CROSS JOIN LATERAL (SELECT left(coalesce(nullif(btrim(m.room), ''), 'TBA'), 20) AS code) AS r
GROUP BY r.code;

-- A meeting in a computer lab is a practice session.
INSERT INTO section_schedules (id, section_id, classroom_id, session_type, day_of_week, start_period, end_period)
OVERRIDING SYSTEM VALUE
SELECT m.id, m.section_id, c.id, CASE c.room_type WHEN 'COMPUTER_LAB' THEN 'PRACTICE' ELSE 'THEORY' END,
    m.weekday + 1, p.start_period, p.end_period
FROM class_meetings m
JOIN classrooms c ON c.campus = 'CS1_NV_CU' AND c.room_code = left(coalesce(nullif(btrim(m.room), ''), 'TBA'), 20)
CROSS JOIN LATERAL pg_temp.period_range(m.starts_at, m.ends_at) AS p;
SELECT setval(pg_get_serial_sequence('section_schedules', 'id'), coalesce(max(id), 1), count(*) > 0)
FROM section_schedules;
DROP FUNCTION pg_temp.period_range(TIME, TIME);

-- class_meetings stays, unused, because the split schemas are first copied
-- from it (services migration 00001); services migration 00016 moves their
-- copies to section_schedules.

-- +goose Down
DROP TABLE section_schedules;
DROP TABLE classrooms;
