-- +goose Up
ALTER TABLE affairs.request_types ADD COLUMN IF NOT EXISTS required_evidence JSONB NOT NULL DEFAULT '{}'
    CHECK (jsonb_typeof(required_evidence) = 'object');
ALTER TABLE affairs.document_requests
    ADD COLUMN IF NOT EXISTS tracking_code TEXT NOT NULL DEFAULT ('P67-' || right(replace(upper(uuidv7()::text), '-', ''), 26)),
    ADD COLUMN IF NOT EXISTS idempotency_key TEXT CHECK (char_length(btrim(idempotency_key)) BETWEEN 1 AND 100),
    ADD COLUMN IF NOT EXISTS submission_hash BYTEA CHECK (octet_length(submission_hash) = 32);
CREATE UNIQUE INDEX IF NOT EXISTS document_requests_tracking_code_key ON affairs.document_requests (tracking_code);
CREATE UNIQUE INDEX IF NOT EXISTS document_requests_student_idempotency_idx ON affairs.document_requests (student_id, idempotency_key);
ALTER TABLE affairs.request_revisions ADD COLUMN IF NOT EXISTS fields JSONB NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(fields) = 'object');

CREATE TABLE affairs.request_attachments (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id UUID NOT NULL UNIQUE DEFAULT uuidv7(),
    revision_id BIGINT NOT NULL REFERENCES affairs.request_revisions(id),
    original_name TEXT NOT NULL CHECK (char_length(original_name) BETWEEN 1 AND 255),
    mime_type TEXT NOT NULL CHECK (mime_type IN ('application/pdf', 'image/jpeg', 'image/png')),
    content BYTEA NOT NULL CHECK (octet_length(content) BETWEEN 1 AND 5242880),
    uploaded_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX request_attachments_revision_idx ON affairs.request_attachments (revision_id);

-- A fresh split keeps the original public ID. Use that identity and the
-- revision number to recover evidence from an upgraded legacy deployment.
UPDATE affairs.request_revisions target SET fields = source.fields
FROM public.request_revisions source
JOIN public.document_requests original ON original.id = source.document_request_id
JOIN affairs.document_requests request ON request.public_id = original.public_id
WHERE target.document_request_id = request.id AND target.revision_number = source.revision_number
    AND target.fields = '{}'::jsonb;
INSERT INTO affairs.request_attachments (public_id, revision_id, original_name, mime_type, content, uploaded_at)
SELECT a.public_id, target.id, a.original_name, a.mime_type, a.content, a.uploaded_at
FROM public.request_attachments a
JOIN public.request_revisions source ON source.id = a.revision_id
JOIN public.document_requests original ON original.id = source.document_request_id
JOIN affairs.document_requests request ON request.public_id = original.public_id
JOIN affairs.request_revisions target ON target.document_request_id = request.id AND target.revision_number = source.revision_number
ON CONFLICT (public_id) DO NOTHING;

GRANT SELECT, INSERT ON affairs.request_attachments TO portal67_affairs;
GRANT USAGE ON SEQUENCE affairs.request_attachments_id_seq TO portal67_affairs;

-- +goose Down
DROP TABLE affairs.request_attachments;
ALTER TABLE affairs.request_revisions DROP COLUMN fields;
ALTER TABLE affairs.document_requests DROP COLUMN submission_hash, DROP COLUMN idempotency_key, DROP COLUMN tracking_code;
ALTER TABLE affairs.request_types DROP COLUMN required_evidence;
