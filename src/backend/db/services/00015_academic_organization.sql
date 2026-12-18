-- +goose Up
-- The academic organization and the student and lecturer profiles (PA3). See
-- legacy migration 00019. The academic service owns them; a profile shares
-- the id of its account in the academic user directory.
CREATE TABLE IF NOT EXISTS academic.faculties (LIKE public.faculties INCLUDING ALL);
CREATE TABLE IF NOT EXISTS academic.departments (LIKE public.departments INCLUDING ALL);
CREATE TABLE IF NOT EXISTS academic.program_types (LIKE public.program_types INCLUDING ALL);
CREATE TABLE IF NOT EXISTS academic.programs (LIKE public.programs INCLUDING ALL);
CREATE TABLE IF NOT EXISTS academic.lecturers (LIKE public.lecturers INCLUDING ALL);
CREATE TABLE IF NOT EXISTS academic.students (LIKE public.students INCLUDING ALL);

ALTER TABLE academic.departments
    DROP CONSTRAINT IF EXISTS departments_faculty_id_fkey,
    ADD CONSTRAINT departments_faculty_id_fkey FOREIGN KEY (faculty_id) REFERENCES academic.faculties (id);
ALTER TABLE academic.programs
    DROP CONSTRAINT IF EXISTS programs_program_type_fkey,
    DROP CONSTRAINT IF EXISTS programs_faculty_id_fkey,
    ADD CONSTRAINT programs_program_type_fkey FOREIGN KEY (program_type) REFERENCES academic.program_types (code),
    ADD CONSTRAINT programs_faculty_id_fkey FOREIGN KEY (faculty_id) REFERENCES academic.faculties (id);
ALTER TABLE academic.lecturers
    DROP CONSTRAINT IF EXISTS lecturers_id_fkey,
    DROP CONSTRAINT IF EXISTS lecturers_department_id_fkey,
    ADD CONSTRAINT lecturers_id_fkey FOREIGN KEY (id) REFERENCES academic.users (id),
    ADD CONSTRAINT lecturers_department_id_fkey FOREIGN KEY (department_id) REFERENCES academic.departments (id);
ALTER TABLE academic.students
    DROP CONSTRAINT IF EXISTS students_id_fkey,
    DROP CONSTRAINT IF EXISTS students_program_id_fkey,
    DROP CONSTRAINT IF EXISTS students_advisor_id_fkey,
    ADD CONSTRAINT students_id_fkey FOREIGN KEY (id) REFERENCES academic.users (id),
    ADD CONSTRAINT students_program_id_fkey FOREIGN KEY (program_id) REFERENCES academic.programs (id),
    ADD CONSTRAINT students_advisor_id_fkey FOREIGN KEY (advisor_id) REFERENCES academic.lecturers (id);

-- The reference rows come from public, where legacy migration 00019 created
-- them.
INSERT INTO academic.faculties OVERRIDING SYSTEM VALUE SELECT * FROM public.faculties ON CONFLICT DO NOTHING;
INSERT INTO academic.program_types SELECT * FROM public.program_types ON CONFLICT DO NOTHING;
INSERT INTO academic.departments OVERRIDING SYSTEM VALUE SELECT * FROM public.departments ON CONFLICT DO NOTHING;
INSERT INTO academic.programs OVERRIDING SYSTEM VALUE SELECT * FROM public.programs ON CONFLICT DO NOTHING;
SELECT setval(pg_get_serial_sequence('academic.faculties', 'id'), coalesce(max(id), 1), count(*) > 0) FROM academic.faculties;
SELECT setval(pg_get_serial_sequence('academic.departments', 'id'), coalesce(max(id), 1), count(*) > 0) FROM academic.departments;
SELECT setval(pg_get_serial_sequence('academic.programs', 'id'), coalesce(max(id), 1), count(*) > 0) FROM academic.programs;

-- Profiles copied from public keep their details. Accounts created after the
-- split exist only in identity, so they get a profile from their account,
-- as in legacy migration 00019.
INSERT INTO academic.lecturers
SELECT l.* FROM public.lecturers l JOIN academic.users u ON u.id = l.id
ON CONFLICT DO NOTHING;
INSERT INTO academic.lecturers (id, department_id)
SELECT u.id, d.id FROM identity.users u
JOIN academic.users a ON a.id = u.id
JOIN academic.departments d ON d.department_code = 'SE'
WHERE u.role = 'LECTURER'
ON CONFLICT DO NOTHING;
INSERT INTO academic.students
SELECT s.* FROM public.students s JOIN academic.users u ON u.id = s.id
ON CONFLICT DO NOTHING;
INSERT INTO academic.students (id, program_id, cohort_year)
SELECT u.id, p.id, coalesce(u.cohort_year, extract(year FROM u.created_at)::smallint)
FROM identity.users u
JOIN academic.users a ON a.id = u.id
JOIN academic.programs p ON p.program_code = CASE coalesce(u.program_track, 'STANDARD') WHEN 'STANDARD' THEN 'IT' ELSE 'IT_PB' END
WHERE u.role = 'STUDENT'
ON CONFLICT DO NOTHING;

GRANT SELECT, INSERT, UPDATE, DELETE ON academic.faculties, academic.departments, academic.program_types,
    academic.programs, academic.lecturers, academic.students TO portal67_academic;
GRANT USAGE, SELECT ON SEQUENCE academic.faculties_id_seq, academic.departments_id_seq, academic.programs_id_seq
    TO portal67_academic;

-- +goose Down
DROP TABLE academic.students;
DROP TABLE academic.lecturers;
DROP TABLE academic.programs;
DROP TABLE academic.program_types;
DROP TABLE academic.departments;
DROP TABLE academic.faculties;
