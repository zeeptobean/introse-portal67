-- +goose Up
-- The five account roles of PA3 (auth.roles, FR-03, ADR-003). Former staff
-- accounts processed document requests and tuition, so they become
-- student affairs staff.
CREATE TABLE roles (
    code TEXT PRIMARY KEY CHECK (code = upper(btrim(code)) AND code <> ''),
    name TEXT NOT NULL CHECK (btrim(name) <> '')
);
INSERT INTO roles (code, name) VALUES
    ('STUDENT', 'Student'),
    ('LECTURER', 'Lecturer'),
    ('ACADEMIC_STAFF', 'Academic affairs staff'),
    ('AFFAIRS_STAFF', 'Student affairs staff'),
    ('SYSTEM_ADMIN', 'System administrator');

ALTER TABLE users DROP CONSTRAINT users_role_check;
UPDATE users SET role = CASE role
    WHEN 'student' THEN 'STUDENT'
    WHEN 'lecturer' THEN 'LECTURER'
    WHEN 'staff' THEN 'AFFAIRS_STAFF'
    ELSE role END;
ALTER TABLE users ADD CONSTRAINT users_role_fkey FOREIGN KEY (role) REFERENCES roles (code);

-- +goose Down
ALTER TABLE users DROP CONSTRAINT users_role_fkey;
UPDATE users SET role = CASE role
    WHEN 'STUDENT' THEN 'student'
    WHEN 'LECTURER' THEN 'lecturer'
    ELSE 'staff' END;
ALTER TABLE users ADD CONSTRAINT users_role_check CHECK (role IN ('student', 'lecturer', 'staff'));
DROP TABLE roles;
