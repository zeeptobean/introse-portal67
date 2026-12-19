\set ON_ERROR_STOP on
-- Run only in a disposable benchmark database. RACE_RUN must be unique.
INSERT INTO identity.users (email, password_hash, institutional_id, full_name, date_of_birth, role, program_track, cohort_year)
SELECT 'perf-student-' || n || '@portal67.test', demo.password_hash, (99000000 + n)::text,
    'Performance Student ' || n, DATE '2006-01-01', 'STUDENT', 'STANDARD', 2024
FROM generate_series(1, 101) AS n
CROSS JOIN identity.users demo
WHERE demo.institutional_id = '24120001'
ON CONFLICT (email) DO NOTHING;

INSERT INTO academic.terms (code, name, starts_on, ends_on, grading_scale_id,
    registration_opens_at, registration_closes_at, grading_closes_at)
SELECT 'PERF-' || :'run_id', 'Performance fixture', current_date, current_date + 60,
    grading_scale_id, now() - interval '1 day', now() + interval '1 day', now() + interval '90 days'
FROM academic.terms ORDER BY id LIMIT 1
RETURNING id AS term_id \gset

INSERT INTO academic.courses (code, name, credits, kind)
SELECT 'PERF-' || :'run_id' || '-' || mode, 'Performance ' || mode, 3, 'course'
FROM (VALUES ('last'), ('full'), ('writes')) cases(mode);

INSERT INTO academic.sections (course_id, term_id, lecturer_id, section_code, capacity)
SELECT c.id, :term_id, lecturer.id, cases.mode, cases.capacity
FROM (VALUES ('last', 1), ('full', 1), ('writes', 100)) cases(mode, capacity)
JOIN academic.courses c ON c.code = 'PERF-' || :'run_id' || '-' || cases.mode
CROSS JOIN academic.users lecturer WHERE lecturer.institutional_id = 'GV0001';
