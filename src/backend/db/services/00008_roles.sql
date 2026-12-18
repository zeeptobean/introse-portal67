-- +goose Up
-- The five account roles of PA3 (auth.roles, FR-03, ADR-003). Former staff
-- accounts processed document requests and tuition, so they become student
-- affairs staff. Changing identity.users publishes the new roles, and the
-- directory projections are updated here too so that they agree at once.
CREATE TABLE identity.roles (
    code TEXT PRIMARY KEY CHECK (code = upper(btrim(code)) AND code <> ''),
    name TEXT NOT NULL CHECK (btrim(name) <> '')
);
INSERT INTO identity.roles (code, name) VALUES
    ('STUDENT', 'Student'),
    ('LECTURER', 'Lecturer'),
    ('ACADEMIC_STAFF', 'Academic affairs staff'),
    ('AFFAIRS_STAFF', 'Student affairs staff'),
    ('SYSTEM_ADMIN', 'System administrator');
GRANT SELECT ON identity.roles TO portal67_identity;

-- users_role_check exists when identity.users was copied before legacy
-- migration 00012.
ALTER TABLE identity.users DROP CONSTRAINT IF EXISTS users_role_check;

-- +goose StatementBegin
DO $roles$
DECLARE
    service text;
BEGIN
    FOREACH service IN ARRAY ARRAY['identity', 'academic', 'grades', 'registration', 'affairs', 'notification'] LOOP
        EXECUTE format($sql$
            UPDATE %I.users SET role = CASE role
                WHEN 'student' THEN 'STUDENT'
                WHEN 'lecturer' THEN 'LECTURER'
                WHEN 'staff' THEN 'AFFAIRS_STAFF' END
            WHERE role IN ('student', 'lecturer', 'staff')$sql$, service);
    END LOOP;
END
$roles$;
-- +goose StatementEnd

ALTER TABLE identity.users ADD CONSTRAINT users_role_fkey FOREIGN KEY (role) REFERENCES identity.roles (code);

-- +goose Down
ALTER TABLE identity.users DROP CONSTRAINT users_role_fkey;
-- +goose StatementBegin
DO $roles$
DECLARE
    service text;
BEGIN
    FOREACH service IN ARRAY ARRAY['identity', 'academic', 'grades', 'registration', 'affairs', 'notification'] LOOP
        EXECUTE format($sql$
            UPDATE %I.users SET role = CASE role
                WHEN 'STUDENT' THEN 'student'
                WHEN 'LECTURER' THEN 'lecturer'
                ELSE 'staff' END$sql$, service);
    END LOOP;
END
$roles$;
-- +goose StatementEnd
ALTER TABLE identity.users ADD CONSTRAINT users_role_check CHECK (role IN ('student', 'lecturer', 'staff'));
DROP TABLE identity.roles;
