-- +goose Up
ALTER TABLE request_types ADD COLUMN IF NOT EXISTS required_evidence JSONB NOT NULL DEFAULT '{}'
    CHECK (jsonb_typeof(required_evidence) = 'object');
ALTER TABLE document_requests
    ADD COLUMN IF NOT EXISTS tracking_code TEXT NOT NULL DEFAULT ('P67-' || right(replace(upper(uuidv7()::text), '-', ''), 26)),
    ADD COLUMN IF NOT EXISTS idempotency_key TEXT CHECK (char_length(btrim(idempotency_key)) BETWEEN 1 AND 100),
    ADD COLUMN IF NOT EXISTS submission_hash BYTEA CHECK (octet_length(submission_hash) = 32);
CREATE UNIQUE INDEX IF NOT EXISTS document_requests_tracking_code_key ON document_requests (tracking_code);
CREATE UNIQUE INDEX IF NOT EXISTS document_requests_student_idempotency_idx ON document_requests (student_id, idempotency_key);
ALTER TABLE request_revisions ADD COLUMN IF NOT EXISTS fields JSONB NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(fields) = 'object');

CREATE TABLE request_attachments (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id UUID NOT NULL UNIQUE DEFAULT uuidv7(),
    revision_id BIGINT NOT NULL REFERENCES request_revisions(id),
    original_name TEXT NOT NULL CHECK (char_length(original_name) BETWEEN 1 AND 255),
    mime_type TEXT NOT NULL CHECK (mime_type IN ('application/pdf', 'image/jpeg', 'image/png')),
    content BYTEA NOT NULL CHECK (octet_length(content) BETWEEN 1 AND 5242880),
    uploaded_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX request_attachments_revision_idx ON request_attachments (revision_id);

-- +goose Down
DROP TABLE request_attachments;
ALTER TABLE request_revisions DROP COLUMN fields;
ALTER TABLE document_requests DROP COLUMN submission_hash, DROP COLUMN idempotency_key, DROP COLUMN tracking_code;
ALTER TABLE request_types DROP COLUMN required_evidence;
