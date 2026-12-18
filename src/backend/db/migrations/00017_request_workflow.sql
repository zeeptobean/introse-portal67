-- +goose Up
-- The 14 administrative request types of PA3 (UI-07, affairs.request_types)
-- and the request lifecycle SM-03 (BR-15, BR-16):
--   SUBMITTED -> UNDER_REVIEW -> APPROVED | REJECTED | REQUIRES_INFORMATION
--   REQUIRES_INFORMATION -> SUBMITTED (the student revises the request)
--   APPROVED -> COMPLETED
CREATE TABLE request_types (
    code TEXT PRIMARY KEY CHECK (code = upper(btrim(code)) AND code <> ''),
    name TEXT NOT NULL CHECK (btrim(name) <> ''),
    category TEXT NOT NULL CHECK (btrim(category) <> ''),
    display_order SMALLINT NOT NULL UNIQUE,
    is_active BOOLEAN NOT NULL DEFAULT true
);
INSERT INTO request_types (code, name, category, display_order) VALUES
    ('ENROLLMENT_VERIFICATION', 'Student-status verification', 'Certificates and confirmations', 1),
    ('MILITARY_POSTPONEMENT', 'Military-service confirmation (NVQS)', 'Certificates and confirmations', 2),
    ('BANK_LOAN_CONFIRMATION', 'Bank-loan confirmation', 'Certificates and confirmations', 3),
    ('VISA_SUPPORT_LETTER', 'Visa or study-abroad support letter', 'Certificates and confirmations', 4),
    ('INTRODUCTION_LETTER', 'Introduction letter', 'Certificates and confirmations', 5),
    ('ACHIEVEMENT_CONFIRMATION', 'Achievement confirmation', 'Certificates and confirmations', 6),
    ('TRAINING_POINT_CONFIRMATION', 'Training-point confirmation', 'Certificates and confirmations', 7),
    ('HEALTH_INSURANCE_CONFIRMATION', 'Health-insurance confirmation', 'Certificates and confirmations', 8),
    ('OFFICIAL_TRANSCRIPT', 'Official transcript', 'Transcripts', 9),
    ('ENGLISH_CERTIFICATE', 'English certificate', 'Certificates to verify', 10),
    ('IT_CERTIFICATE', 'IT exit certificate', 'Certificates to verify', 11),
    ('TUITION_EXTENSION', 'Tuition payment extension', 'Tuition and exams', 12),
    ('EXAM_POSTPONEMENT', 'Exam postponement', 'Tuition and exams', 13),
    ('OTHER', 'Other faculty request', 'Other', 14);

ALTER TABLE document_requests
    DROP CONSTRAINT document_requests_request_type_check,
    DROP CONSTRAINT document_requests_status_check;
DROP INDEX document_requests_pending_idx;
UPDATE document_requests SET
    request_type = CASE request_type
        WHEN 'enrollment_confirmation' THEN 'ENROLLMENT_VERIFICATION'
        WHEN 'transcript' THEN 'OFFICIAL_TRANSCRIPT'
        ELSE 'OTHER' END,
    status = CASE status WHEN 'pending' THEN 'SUBMITTED' WHEN 'approved' THEN 'APPROVED' ELSE 'REJECTED' END;
-- version counts the request's status changes; staff decisions send the
-- version they reviewed, so a concurrent decision fails instead of
-- overwriting the first one.
ALTER TABLE document_requests
    ALTER COLUMN status SET DEFAULT 'SUBMITTED',
    ADD CONSTRAINT document_requests_status_check CHECK (status IN
        ('SUBMITTED', 'UNDER_REVIEW', 'REQUIRES_INFORMATION', 'APPROVED', 'REJECTED', 'COMPLETED')),
    ADD CONSTRAINT document_requests_request_type_fkey FOREIGN KEY (request_type) REFERENCES request_types (code),
    ADD COLUMN version BIGINT NOT NULL DEFAULT 1 CHECK (version > 0);
CREATE INDEX document_requests_queue_idx ON document_requests (submitted_at, id)
    WHERE status IN ('SUBMITTED', 'UNDER_REVIEW');

ALTER TABLE document_request_events
    DROP CONSTRAINT document_request_events_check,
    DROP CONSTRAINT document_request_events_check1,
    DROP CONSTRAINT document_request_events_document_request_id_to_status_key;
DROP INDEX document_request_events_one_decision_idx;
UPDATE document_request_events SET
    from_status = CASE from_status WHEN 'pending' THEN 'SUBMITTED' END,
    to_status = CASE to_status WHEN 'pending' THEN 'SUBMITTED' WHEN 'approved' THEN 'APPROVED' ELSE 'REJECTED' END;
UPDATE document_requests r SET version = (
    SELECT count(*) FROM document_request_events e WHERE e.document_request_id = r.id)
WHERE EXISTS (SELECT 1 FROM document_request_events e WHERE e.document_request_id = r.id);
-- Decisions recorded before the review states existed went straight from
-- SUBMITTED to APPROVED or REJECTED.
ALTER TABLE document_request_events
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

-- Each submission and each revision after REQUIRES_INFORMATION keeps its
-- purpose (BR-16).
CREATE TABLE request_revisions (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    document_request_id BIGINT NOT NULL REFERENCES document_requests (id),
    revision_number INTEGER NOT NULL CHECK (revision_number > 0),
    purpose TEXT NOT NULL CHECK (btrim(purpose) <> ''),
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (document_request_id, revision_number)
);
INSERT INTO request_revisions (document_request_id, revision_number, purpose, submitted_at)
SELECT id, 1, purpose, submitted_at FROM document_requests;

-- +goose Down
DROP TABLE request_revisions;
ALTER TABLE document_request_events
    DROP CONSTRAINT document_request_events_transition_check,
    DROP CONSTRAINT document_request_events_reason_check;
DELETE FROM document_request_events WHERE to_status NOT IN ('SUBMITTED', 'APPROVED', 'REJECTED')
    OR (from_status IS NOT NULL AND from_status <> 'SUBMITTED');
UPDATE document_request_events SET
    from_status = CASE WHEN from_status IS NOT NULL THEN 'pending' END,
    to_status = CASE to_status WHEN 'SUBMITTED' THEN 'pending' WHEN 'APPROVED' THEN 'approved' ELSE 'rejected' END;
ALTER TABLE document_request_events
    ADD CHECK (
        (from_status IS NULL AND to_status = 'pending')
        OR (from_status IS NOT NULL AND from_status = 'pending' AND to_status IN ('approved', 'rejected'))),
    ADD CHECK (to_status = 'pending' OR (comment IS NOT NULL AND btrim(comment) <> '')),
    ADD UNIQUE (document_request_id, to_status);
CREATE UNIQUE INDEX document_request_events_one_decision_idx
    ON document_request_events (document_request_id) WHERE from_status = 'pending';
DROP INDEX document_requests_queue_idx;
ALTER TABLE document_requests
    DROP COLUMN version,
    DROP CONSTRAINT document_requests_request_type_fkey,
    DROP CONSTRAINT document_requests_status_check,
    ALTER COLUMN status SET DEFAULT 'pending';
UPDATE document_requests SET
    request_type = CASE request_type
        WHEN 'ENROLLMENT_VERIFICATION' THEN 'enrollment_confirmation'
        WHEN 'OFFICIAL_TRANSCRIPT' THEN 'transcript'
        ELSE 'other' END,
    status = CASE status WHEN 'APPROVED' THEN 'approved' WHEN 'REJECTED' THEN 'rejected' ELSE 'pending' END;
ALTER TABLE document_requests
    ADD CONSTRAINT document_requests_request_type_check
        CHECK (request_type IN ('enrollment_confirmation', 'transcript', 'other')),
    ADD CONSTRAINT document_requests_status_check CHECK (status IN ('pending', 'approved', 'rejected'));
CREATE INDEX document_requests_pending_idx ON document_requests (submitted_at) WHERE status = 'pending';
DROP TABLE request_types;
