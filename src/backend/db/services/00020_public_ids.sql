-- +goose Up
-- Preserve UUIDs already copied by a fresh split. Backfill an existing split
-- at each owner, then hydrate its matching projections with those same IDs.
ALTER TABLE identity.users ADD COLUMN IF NOT EXISTS public_id UUID;
ALTER TABLE identity.users DISABLE TRIGGER user_version;
UPDATE identity.users SET public_id = uuidv7() WHERE public_id IS NULL;
ALTER TABLE identity.users ENABLE TRIGGER user_version;
ALTER TABLE identity.users ALTER COLUMN public_id SET DEFAULT uuidv7(), ALTER COLUMN public_id SET NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS users_public_id_key ON identity.users (public_id);

ALTER TABLE academic.sections ADD COLUMN IF NOT EXISTS public_id UUID;
ALTER TABLE academic.sections DISABLE TRIGGER section_version;
UPDATE academic.sections SET public_id = uuidv7() WHERE public_id IS NULL;
ALTER TABLE academic.sections ENABLE TRIGGER section_version;
ALTER TABLE academic.sections ALTER COLUMN public_id SET DEFAULT uuidv7(), ALTER COLUMN public_id SET NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS sections_public_id_key ON academic.sections (public_id);

ALTER TABLE registration.enrollments ADD COLUMN IF NOT EXISTS public_id UUID;
UPDATE registration.enrollments SET public_id = uuidv7() WHERE public_id IS NULL;
ALTER TABLE registration.enrollments ALTER COLUMN public_id SET DEFAULT uuidv7(), ALTER COLUMN public_id SET NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS enrollments_public_id_key ON registration.enrollments (public_id);

ALTER TABLE affairs.document_requests ADD COLUMN IF NOT EXISTS public_id UUID;
ALTER TABLE affairs.document_requests DISABLE TRIGGER document_requests_check_state;
UPDATE affairs.document_requests SET public_id = uuidv7() WHERE public_id IS NULL;
ALTER TABLE affairs.document_requests ENABLE TRIGGER document_requests_check_state;
ALTER TABLE affairs.document_requests ALTER COLUMN public_id SET DEFAULT uuidv7(), ALTER COLUMN public_id SET NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS document_requests_public_id_key ON affairs.document_requests (public_id);

-- Old retained events may have no UUID. Projection keys remain nullable while
-- the owner supplies them through backfill, live events or snapshot replay.
ALTER TABLE academic.users ADD COLUMN IF NOT EXISTS public_id UUID;
ALTER TABLE academic.users ALTER COLUMN public_id DROP DEFAULT, ALTER COLUMN public_id DROP NOT NULL;
UPDATE academic.users p SET public_id = o.public_id FROM identity.users o
WHERE p.id = o.id AND p.public_id IS DISTINCT FROM o.public_id;
CREATE UNIQUE INDEX IF NOT EXISTS users_public_id_key ON academic.users (public_id);

ALTER TABLE registration.users ADD COLUMN IF NOT EXISTS public_id UUID;
ALTER TABLE registration.users ALTER COLUMN public_id DROP DEFAULT, ALTER COLUMN public_id DROP NOT NULL;
UPDATE registration.users p SET public_id = o.public_id FROM identity.users o
WHERE p.id = o.id AND p.public_id IS DISTINCT FROM o.public_id;
CREATE UNIQUE INDEX IF NOT EXISTS users_public_id_key ON registration.users (public_id);

ALTER TABLE grades.users ADD COLUMN IF NOT EXISTS public_id UUID;
ALTER TABLE grades.users ALTER COLUMN public_id DROP DEFAULT, ALTER COLUMN public_id DROP NOT NULL;
UPDATE grades.users p SET public_id = o.public_id FROM identity.users o
WHERE p.id = o.id AND p.public_id IS DISTINCT FROM o.public_id;
CREATE UNIQUE INDEX IF NOT EXISTS users_public_id_key ON grades.users (public_id);

ALTER TABLE affairs.users ADD COLUMN IF NOT EXISTS public_id UUID;
ALTER TABLE affairs.users ALTER COLUMN public_id DROP DEFAULT, ALTER COLUMN public_id DROP NOT NULL;
UPDATE affairs.users p SET public_id = o.public_id FROM identity.users o
WHERE p.id = o.id AND p.public_id IS DISTINCT FROM o.public_id;
CREATE UNIQUE INDEX IF NOT EXISTS users_public_id_key ON affairs.users (public_id);

ALTER TABLE notification.users ADD COLUMN IF NOT EXISTS public_id UUID;
ALTER TABLE notification.users ALTER COLUMN public_id DROP DEFAULT, ALTER COLUMN public_id DROP NOT NULL;
UPDATE notification.users p SET public_id = o.public_id FROM identity.users o
WHERE p.id = o.id AND p.public_id IS DISTINCT FROM o.public_id;
CREATE UNIQUE INDEX IF NOT EXISTS users_public_id_key ON notification.users (public_id);

ALTER TABLE registration.sections ADD COLUMN IF NOT EXISTS public_id UUID;
ALTER TABLE registration.sections ALTER COLUMN public_id DROP DEFAULT, ALTER COLUMN public_id DROP NOT NULL;
UPDATE registration.sections p SET public_id = o.public_id FROM academic.sections o
WHERE p.id = o.id AND p.public_id IS DISTINCT FROM o.public_id;
CREATE UNIQUE INDEX IF NOT EXISTS sections_public_id_key ON registration.sections (public_id);

ALTER TABLE grades.sections ADD COLUMN IF NOT EXISTS public_id UUID;
ALTER TABLE grades.sections ALTER COLUMN public_id DROP DEFAULT, ALTER COLUMN public_id DROP NOT NULL;
UPDATE grades.sections p SET public_id = o.public_id FROM academic.sections o
WHERE p.id = o.id AND p.public_id IS DISTINCT FROM o.public_id;
CREATE UNIQUE INDEX IF NOT EXISTS sections_public_id_key ON grades.sections (public_id);

ALTER TABLE academic.enrollments ADD COLUMN IF NOT EXISTS public_id UUID;
ALTER TABLE academic.enrollments ALTER COLUMN public_id DROP DEFAULT, ALTER COLUMN public_id DROP NOT NULL;
UPDATE academic.enrollments p SET public_id = o.public_id FROM registration.enrollments o
WHERE p.id = o.id AND p.public_id IS DISTINCT FROM o.public_id;
CREATE UNIQUE INDEX IF NOT EXISTS enrollments_public_id_key ON academic.enrollments (public_id);

ALTER TABLE grades.enrollments ADD COLUMN IF NOT EXISTS public_id UUID;
ALTER TABLE grades.enrollments ALTER COLUMN public_id DROP DEFAULT, ALTER COLUMN public_id DROP NOT NULL;
UPDATE grades.enrollments p SET public_id = o.public_id FROM registration.enrollments o
WHERE p.id = o.id AND p.public_id IS DISTINCT FROM o.public_id;
CREATE UNIQUE INDEX IF NOT EXISTS enrollments_public_id_key ON grades.enrollments (public_id);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION identity.emit_user(value identity.users) RETURNS void LANGUAGE sql AS $$
    SELECT portal67_events.emit('identity',
        CASE WHEN value.is_active THEN 'identity.user.upserted' ELSE 'identity.user.deactivated' END,
        'user', value.id, value.version, 0, jsonb_build_object(
            'id', value.id, 'public_id', value.public_id, 'institutional_id', value.institutional_id, 'full_name', value.full_name,
            'email', value.email, 'role', value.role, 'is_active', value.is_active, 'version', value.version
        ))
$$;

CREATE OR REPLACE FUNCTION affairs.document_event() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    request affairs.document_requests;
    kind text := CASE WHEN NEW.to_status = 'SUBMITTED' THEN 'submitted' ELSE 'status_changed' END;
BEGIN
    SELECT * INTO STRICT request FROM affairs.document_requests WHERE id = NEW.document_request_id;
    PERFORM portal67_events.emit('affairs', 'affairs.document_request.' || kind, 'document_request',
        request.id, NEW.id, NEW.actor_id, jsonb_build_object(
            'id', request.id, 'public_id', request.public_id, 'student_id', request.student_id, 'request_type', request.request_type,
            'status', NEW.to_status, 'from_status', NEW.from_status, 'submitted_at', request.submitted_at,
            'comment', NEW.comment, 'actor_id', NEW.actor_id, 'changed_at', NEW.created_at
        ));
    RETURN NULL;
END
$$;

CREATE FUNCTION portal67_events.keep_public_id() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.public_id IS DISTINCT FROM OLD.public_id THEN
        RAISE EXCEPTION 'public_id is immutable' USING ERRCODE = '23514';
    END IF;
    RETURN NEW;
END
$$;
-- +goose StatementEnd

CREATE TRIGGER keep_public_id BEFORE UPDATE OF public_id ON identity.users
    FOR EACH ROW EXECUTE FUNCTION portal67_events.keep_public_id();
CREATE TRIGGER keep_public_id BEFORE UPDATE OF public_id ON academic.sections
    FOR EACH ROW EXECUTE FUNCTION portal67_events.keep_public_id();
CREATE TRIGGER keep_public_id BEFORE UPDATE OF public_id ON registration.enrollments
    FOR EACH ROW EXECUTE FUNCTION portal67_events.keep_public_id();
CREATE TRIGGER keep_public_id BEFORE UPDATE OF public_id ON affairs.document_requests
    FOR EACH ROW EXECUTE FUNCTION portal67_events.keep_public_id();

-- Normalize projections that were still waiting for an older event.
SELECT identity.emit_user(u) FROM identity.users u ORDER BY id;
SELECT academic.emit_catalog('section', to_jsonb(s)) FROM academic.sections s ORDER BY id;
SELECT portal67_events.emit('registration', 'registration.enrollment.snapshot', 'enrollment',
    id, version, student_id, (to_jsonb(e) - 'id') || jsonb_build_object('enrollment_id', id))
FROM registration.enrollments e ORDER BY id;

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION affairs.document_event() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    request affairs.document_requests;
    kind text := CASE WHEN NEW.to_status = 'SUBMITTED' THEN 'submitted' ELSE 'status_changed' END;
BEGIN
    SELECT * INTO STRICT request FROM affairs.document_requests WHERE id = NEW.document_request_id;
    PERFORM portal67_events.emit('affairs', 'affairs.document_request.' || kind, 'document_request',
        request.id, NEW.id, NEW.actor_id, jsonb_build_object(
            'id', request.id, 'student_id', request.student_id, 'request_type', request.request_type,
            'status', NEW.to_status, 'from_status', NEW.from_status, 'submitted_at', request.submitted_at,
            'comment', NEW.comment, 'actor_id', NEW.actor_id, 'changed_at', NEW.created_at
        ));
    RETURN NULL;
END
$$;

CREATE OR REPLACE FUNCTION identity.emit_user(value identity.users) RETURNS void LANGUAGE sql AS $$
    SELECT portal67_events.emit('identity',
        CASE WHEN value.is_active THEN 'identity.user.upserted' ELSE 'identity.user.deactivated' END,
        'user', value.id, value.version, 0, jsonb_build_object(
            'id', value.id, 'institutional_id', value.institutional_id, 'full_name', value.full_name,
            'email', value.email, 'role', value.role, 'is_active', value.is_active, 'version', value.version
        ))
$$;
-- +goose StatementEnd
DROP TRIGGER keep_public_id ON identity.users;
DROP TRIGGER keep_public_id ON academic.sections;
DROP TRIGGER keep_public_id ON registration.enrollments;
DROP TRIGGER keep_public_id ON affairs.document_requests;
DROP FUNCTION portal67_events.keep_public_id();
ALTER TABLE affairs.document_requests DROP COLUMN public_id;
ALTER TABLE registration.enrollments DROP COLUMN public_id;
ALTER TABLE grades.enrollments DROP COLUMN public_id;
ALTER TABLE academic.enrollments DROP COLUMN public_id;
ALTER TABLE academic.sections DROP COLUMN public_id;
ALTER TABLE grades.sections DROP COLUMN public_id;
ALTER TABLE registration.sections DROP COLUMN public_id;
ALTER TABLE identity.users DROP COLUMN public_id;
ALTER TABLE notification.users DROP COLUMN public_id;
ALTER TABLE affairs.users DROP COLUMN public_id;
ALTER TABLE grades.users DROP COLUMN public_id;
ALTER TABLE registration.users DROP COLUMN public_id;
ALTER TABLE academic.users DROP COLUMN public_id;
