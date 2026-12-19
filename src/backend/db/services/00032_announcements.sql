-- +goose Up
-- Read-only audience contract. Affairs gets no access to academic profiles.
CREATE VIEW affairs.announcement_targets AS
    SELECT 'PROGRAM'::text AS audience_type, id, program_code AS code, program_name AS name FROM academic.programs
    UNION ALL SELECT 'FACULTY', id, faculty_code, faculty_name FROM academic.faculties;
CREATE VIEW affairs.announcement_members AS
    SELECT s.id, s.program_id, p.faculty_id FROM academic.students s JOIN academic.programs p ON p.id=s.program_id
    UNION ALL
    SELECT l.id, NULL::bigint, d.faculty_id FROM academic.lecturers l JOIN academic.departments d ON d.id=l.department_id;

CREATE TABLE affairs.announcements (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    author_id BIGINT NOT NULL REFERENCES affairs.users(id),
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
CREATE INDEX announcements_published_idx ON affairs.announcements (published_at DESC, id DESC);
GRANT SELECT ON affairs.announcement_targets, affairs.announcement_members TO portal67_affairs;
GRANT SELECT, INSERT ON affairs.announcements TO portal67_affairs;

-- +goose Down
DROP TABLE affairs.announcements;
DROP VIEW affairs.announcement_members, affairs.announcement_targets;
