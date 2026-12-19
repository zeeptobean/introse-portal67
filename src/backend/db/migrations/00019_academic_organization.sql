-- +goose Up
-- The academic organization and the student and lecturer profiles of PA3
-- (academic.faculties, departments, program_types, programs, students,
-- lecturers). Keys stay BIGINT identities like every other table; a profile
-- shares its account's id.
CREATE TABLE faculties (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    faculty_code VARCHAR(20) NOT NULL UNIQUE CHECK (btrim(faculty_code) <> ''),
    faculty_name VARCHAR(100) NOT NULL CHECK (btrim(faculty_name) <> '')
);

CREATE TABLE departments (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    faculty_id BIGINT NOT NULL REFERENCES faculties (id),
    department_code VARCHAR(20) NOT NULL UNIQUE CHECK (btrim(department_code) <> ''),
    department_name VARCHAR(100) NOT NULL CHECK (btrim(department_name) <> '')
);
CREATE INDEX departments_faculty_idx ON departments (faculty_id);

-- The two academic tracks (BR-06, ADR-008). The office managing a track and
-- its number of terms a year follow from the track.
CREATE TABLE program_types (
    code VARCHAR(20) PRIMARY KEY CHECK (code IN ('STANDARD', 'PROJECT_BASED')),
    terms_per_year SMALLINT NOT NULL,
    managing_unit VARCHAR(30) NOT NULL CHECK (managing_unit IN ('PHONG_DAO_TAO', 'VP_DE_AN')),
    CHECK ((code = 'STANDARD' AND terms_per_year = 2) OR (code = 'PROJECT_BASED' AND terms_per_year = 3))
);
INSERT INTO program_types (code, terms_per_year, managing_unit) VALUES
    ('STANDARD', 2, 'PHONG_DAO_TAO'),
    ('PROJECT_BASED', 3, 'VP_DE_AN');

CREATE TABLE programs (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    program_code VARCHAR(20) NOT NULL UNIQUE CHECK (btrim(program_code) <> ''),
    program_name VARCHAR(100) NOT NULL CHECK (btrim(program_name) <> ''),
    program_type VARCHAR(20) NOT NULL REFERENCES program_types (code),
    faculty_id BIGINT NOT NULL REFERENCES faculties (id)
);
CREATE INDEX programs_faculty_idx ON programs (faculty_id);

CREATE TABLE lecturers (
    id BIGINT PRIMARY KEY REFERENCES users (id),
    department_id BIGINT NOT NULL REFERENCES departments (id)
);
CREATE INDEX lecturers_department_idx ON lecturers (department_id);

-- Students may change only their contact details (BR-19); program, cohort,
-- standing and advisor are kept by staff.
CREATE TABLE students (
    id BIGINT PRIMARY KEY REFERENCES users (id),
    program_id BIGINT NOT NULL REFERENCES programs (id),
    cohort_year SMALLINT NOT NULL CHECK (cohort_year BETWEEN 2000 AND 2100),
    academic_status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE'
        CHECK (academic_status IN ('ACTIVE', 'SUSPENDED', 'GRADUATED', 'WITHDRAWN')),
    advisor_id BIGINT REFERENCES lecturers (id),
    contact_phone VARCHAR(30),
    contact_address TEXT
);
CREATE INDEX students_program_idx ON students (program_id);
CREATE INDEX students_advisor_idx ON students (advisor_id);

-- Existing accounts need a profile, so the faculty of the portal and one
-- department and program per track exist from the start. Staff rename or
-- add to them later.
INSERT INTO faculties (faculty_code, faculty_name) VALUES ('FIT', 'Faculty of Information Technology');
INSERT INTO departments (faculty_id, department_code, department_name)
SELECT id, 'SE', 'Software Engineering' FROM faculties WHERE faculty_code = 'FIT';
INSERT INTO programs (program_code, program_name, program_type, faculty_id)
SELECT p.code, p.name, p.type, f.id
FROM faculties f, (VALUES
    ('IT', 'Information Technology', 'STANDARD'),
    ('IT_PB', 'Information Technology (project-based)', 'PROJECT_BASED')
) AS p (code, name, type)
WHERE f.faculty_code = 'FIT';

INSERT INTO lecturers (id, department_id)
SELECT u.id, d.id FROM users u, departments d
WHERE u.role = 'LECTURER' AND d.department_code = 'SE';

-- A student without a recorded cohort joined in the year of their account.
INSERT INTO students (id, program_id, cohort_year)
SELECT u.id, p.id, coalesce(u.cohort_year, extract(year FROM u.created_at)::smallint)
FROM users u
JOIN programs p ON p.program_code = CASE coalesce(u.program_track, 'STANDARD') WHEN 'STANDARD' THEN 'IT' ELSE 'IT_PB' END
WHERE u.role = 'STUDENT';

-- +goose Down
DROP TABLE students;
DROP TABLE lecturers;
DROP TABLE programs;
DROP TABLE program_types;
DROP TABLE departments;
DROP TABLE faculties;
