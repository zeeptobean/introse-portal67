-- +goose Up
-- The PA3 request types and lifecycle SM-03 (BR-15, BR-16). See legacy
-- migration 00017. A database created after it already copied the new
-- columns, checks and data into affairs, so every step here is idempotent.
CREATE TABLE IF NOT EXISTS affairs.request_types (LIKE public.request_types INCLUDING ALL);
INSERT INTO affairs.request_types SELECT * FROM public.request_types ON CONFLICT DO NOTHING;

-- +goose StatementBegin
DO $workflow$
DECLARE
    item record;
BEGIN
    -- The copied partial indexes and the old one-decision rules have
    -- generated names, so find them instead of naming them.
    FOR item IN
        SELECT indexrelid::regclass AS name FROM pg_index
        WHERE indrelid IN ('affairs.document_requests'::regclass, 'affairs.document_request_events'::regclass)
          AND indpred IS NOT NULL
    LOOP
        EXECUTE format('DROP INDEX %s', item.name);
    END LOOP;
    FOR item IN
        SELECT conname FROM pg_constraint
        WHERE conrelid = 'affairs.document_request_events'::regclass AND contype IN ('c', 'u')
    LOOP
        EXECUTE format('ALTER TABLE affairs.document_request_events DROP CONSTRAINT %I', item.conname);
    END LOOP;
END
$workflow$;
-- +goose StatementEnd

ALTER TABLE affairs.document_requests
    DROP CONSTRAINT IF EXISTS document_requests_request_type_check,
    DROP CONSTRAINT IF EXISTS document_requests_status_check,
    DROP CONSTRAINT IF EXISTS document_requests_request_type_fkey,
    ADD COLUMN IF NOT EXISTS version BIGINT NOT NULL DEFAULT 1 CHECK (version > 0);
UPDATE affairs.document_requests SET
    request_type = CASE request_type
        WHEN 'enrollment_confirmation' THEN 'ENROLLMENT_VERIFICATION'
        WHEN 'transcript' THEN 'OFFICIAL_TRANSCRIPT'
        WHEN 'other' THEN 'OTHER'
        ELSE request_type END,
    status = CASE status
        WHEN 'pending' THEN 'SUBMITTED' WHEN 'approved' THEN 'APPROVED' WHEN 'rejected' THEN 'REJECTED'
        ELSE status END
WHERE request_type IN ('enrollment_confirmation', 'transcript', 'other') OR status IN ('pending', 'approved', 'rejected');
UPDATE affairs.document_request_events SET
    from_status = CASE from_status WHEN 'pending' THEN 'SUBMITTED' ELSE from_status END,
    to_status = CASE to_status
        WHEN 'pending' THEN 'SUBMITTED' WHEN 'approved' THEN 'APPROVED' WHEN 'rejected' THEN 'REJECTED'
        ELSE to_status END
WHERE from_status = 'pending' OR to_status IN ('pending', 'approved', 'rejected');
UPDATE affairs.document_requests r SET version = history.changes
FROM (SELECT document_request_id, count(*) AS changes FROM affairs.document_request_events GROUP BY 1) history
WHERE history.document_request_id = r.id AND r.version < history.changes;
ALTER TABLE affairs.document_requests
    ALTER COLUMN status SET DEFAULT 'SUBMITTED',
    ADD CONSTRAINT document_requests_status_check CHECK (status IN
        ('SUBMITTED', 'UNDER_REVIEW', 'REQUIRES_INFORMATION', 'APPROVED', 'REJECTED', 'COMPLETED')),
    ADD CONSTRAINT document_requests_request_type_fkey FOREIGN KEY (request_type)
        REFERENCES affairs.request_types (code);
CREATE INDEX document_requests_queue_idx ON affairs.document_requests (submitted_at, id)
    WHERE status IN ('SUBMITTED', 'UNDER_REVIEW');

ALTER TABLE affairs.document_request_events
    ADD CONSTRAINT document_request_events_transition_check CHECK (
        (from_status IS NULL AND to_status = 'SUBMITTED')
        OR (from_status, to_status) IN (
            ('SUBMITTED', 'UNDER_REVIEW'), ('UNDER_REVIEW', 'REQUIRES_INFORMATION'),
            ('UNDER_REVIEW', 'APPROVED'), ('UNDER_REVIEW', 'REJECTED'),
            ('REQUIRES_INFORMATION', 'SUBMITTED'), ('APPROVED', 'COMPLETED'),
            ('SUBMITTED', 'APPROVED'), ('SUBMITTED', 'REJECTED'))),
    ADD CONSTRAINT document_request_events_reason_check CHECK (
        to_status NOT IN ('REQUIRES_INFORMATION', 'APPROVED', 'REJECTED')
        OR (comment IS NOT NULL AND btrim(comment) <> ''));

CREATE TABLE IF NOT EXISTS affairs.request_revisions (LIKE public.request_revisions INCLUDING ALL);
ALTER TABLE affairs.request_revisions
    DROP CONSTRAINT IF EXISTS request_revisions_document_request_id_fkey,
    ADD CONSTRAINT request_revisions_document_request_id_fkey FOREIGN KEY (document_request_id)
        REFERENCES affairs.document_requests (id);
INSERT INTO affairs.request_revisions (document_request_id, revision_number, purpose, submitted_at)
SELECT v.document_request_id, v.revision_number, v.purpose, v.submitted_at
FROM public.request_revisions v
JOIN public.document_requests original ON original.id = v.document_request_id
JOIN affairs.document_requests target ON target.id = original.id
    AND target.student_id = original.student_id AND target.submitted_at = original.submitted_at
ON CONFLICT (document_request_id, revision_number) DO NOTHING;
INSERT INTO affairs.request_revisions (document_request_id, revision_number, purpose, submitted_at)
SELECT r.id, 1, r.purpose, r.submitted_at FROM affairs.document_requests r
WHERE NOT EXISTS (SELECT 1 FROM affairs.request_revisions v WHERE v.document_request_id = r.id);

GRANT SELECT, INSERT, UPDATE, DELETE ON affairs.request_types, affairs.request_revisions TO portal67_affairs;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA affairs TO portal67_affairs;

-- A submission or a revision asks staff to review the request; any other
-- change tells the student where the request stands.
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
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION affairs.document_event() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    request affairs.document_requests;
    kind text := CASE WHEN NEW.to_status = 'pending' THEN 'submitted' ELSE 'decided' END;
BEGIN
    SELECT * INTO STRICT request FROM affairs.document_requests WHERE id = NEW.document_request_id;
    PERFORM portal67_events.emit('affairs', 'affairs.document_request.' || kind, 'document_request',
        request.id, NEW.id, NEW.actor_id, jsonb_build_object(
            'id', request.id, 'student_id', request.student_id, 'request_type', request.request_type,
            'status', NEW.to_status, 'submitted_at', request.submitted_at, 'comment', NEW.comment,
            'actor_id', NEW.actor_id, 'decided_at', CASE WHEN kind = 'decided' THEN NEW.created_at END
        ));
    RETURN NULL;
END
$$;
-- +goose StatementEnd
DROP TABLE affairs.request_revisions;
ALTER TABLE affairs.document_request_events
    DROP CONSTRAINT document_request_events_transition_check,
    DROP CONSTRAINT document_request_events_reason_check;
DELETE FROM affairs.document_request_events WHERE to_status NOT IN ('SUBMITTED', 'APPROVED', 'REJECTED')
    OR (from_status IS NOT NULL AND from_status <> 'SUBMITTED');
UPDATE affairs.document_request_events SET
    from_status = CASE WHEN from_status IS NOT NULL THEN 'pending' END,
    to_status = CASE to_status WHEN 'SUBMITTED' THEN 'pending' WHEN 'APPROVED' THEN 'approved' ELSE 'rejected' END;
ALTER TABLE affairs.document_request_events
    ADD CONSTRAINT document_request_events_check CHECK (
        (from_status IS NULL AND to_status = 'pending')
        OR (from_status IS NOT NULL AND from_status = 'pending' AND to_status IN ('approved', 'rejected'))),
    ADD CONSTRAINT document_request_events_check1
        CHECK (to_status = 'pending' OR (comment IS NOT NULL AND btrim(comment) <> '')),
    ADD UNIQUE (document_request_id, to_status);
CREATE UNIQUE INDEX ON affairs.document_request_events (document_request_id) WHERE from_status = 'pending';
DROP INDEX affairs.document_requests_queue_idx;
ALTER TABLE affairs.document_requests
    DROP COLUMN version,
    DROP CONSTRAINT document_requests_request_type_fkey,
    DROP CONSTRAINT document_requests_status_check,
    ALTER COLUMN status SET DEFAULT 'pending';
UPDATE affairs.document_requests SET
    request_type = CASE request_type
        WHEN 'ENROLLMENT_VERIFICATION' THEN 'enrollment_confirmation'
        WHEN 'OFFICIAL_TRANSCRIPT' THEN 'transcript'
        ELSE 'other' END,
    status = CASE status WHEN 'APPROVED' THEN 'approved' WHEN 'REJECTED' THEN 'rejected' ELSE 'pending' END;
ALTER TABLE affairs.document_requests
    ADD CONSTRAINT document_requests_request_type_check
        CHECK (request_type IN ('enrollment_confirmation', 'transcript', 'other')),
    ADD CONSTRAINT document_requests_status_check CHECK (status IN ('pending', 'approved', 'rejected'));
CREATE INDEX ON affairs.document_requests (submitted_at) WHERE status = 'pending';
DROP TABLE affairs.request_types;
