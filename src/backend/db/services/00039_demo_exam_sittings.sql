-- +goose Up
-- Demo databases can already be split. Publish through the academic outbox
-- so registration receives the same section dates on new and upgraded installs.
INSERT INTO academic.exams (section_id, label, starts_at, ends_at, room)
SELECT s.id, x.label, x.starts_at::timestamptz, x.ends_at::timestamptz, x.room
FROM (VALUES
    ('CSC13002', 'Deferred final', '2027-01-12 08:00+07', '2027-01-12 10:00+07', 'F102'),
    ('MTH00003', 'Retake final', '2027-01-14 09:00+07', '2027-01-14 10:30+07', 'F301')
) AS x (course_code, label, starts_at, ends_at, room)
JOIN academic.courses c ON c.code = x.course_code
JOIN academic.sections s ON s.course_id = c.id AND s.section_code = '01'
JOIN academic.terms t ON t.id = s.term_id AND t.code = '2026-2'
WHERE to_regclass('public.portal67_demo_migrations') IS NOT NULL
  AND NOT EXISTS (SELECT FROM academic.exams e WHERE e.section_id = s.id AND e.label = x.label);

-- +goose Down
-- Leave published dates intact. They may have been referenced by student requests.
SELECT 1;
