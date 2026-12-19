-- +goose Up
-- Read-only audience contract. Affairs gets no access to academic profiles.
CREATE VIEW announcement_targets AS
    SELECT 'PROGRAM'::text AS audience_type, id, program_code AS code, program_name AS name FROM programs
    UNION ALL SELECT 'FACULTY', id, faculty_code, faculty_name FROM faculties;
CREATE VIEW announcement_members AS
    SELECT s.id, s.program_id, p.faculty_id FROM students s JOIN programs p ON p.id=s.program_id
    UNION ALL
    SELECT l.id, NULL::bigint, d.faculty_id FROM lecturers l JOIN departments d ON d.id=l.department_id;

CREATE TABLE announcements (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    author_id BIGINT NOT NULL REFERENCES users(id),
    title VARCHAR(200) NOT NULL CHECK (btrim(title) <> ''),
    body_markdown TEXT NOT NULL CHECK (btrim(body_markdown) <> ''),
    audience_type TEXT NOT NULL,
    program_id BIGINT,
    faculty_id BIGINT,
    published_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK ((audience_type='GLOBAL' AND program_id IS NULL AND faculty_id IS NULL)
        OR (audience_type='PROGRAM' AND program_id IS NOT NULL AND faculty_id IS NULL)
        OR (audience_type='FACULTY' AND program_id IS NULL AND faculty_id IS NOT NULL))
);
CREATE INDEX announcements_published_idx ON announcements (published_at DESC, id DESC);

-- +goose Down
DROP TABLE announcements;
DROP VIEW announcement_members, announcement_targets;
