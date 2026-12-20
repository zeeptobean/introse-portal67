-- +goose Up
ALTER TABLE document_requests ADD COLUMN IF NOT EXISTS pickup_date date;
-- Prototype templates. Leave any institution-specific rules untouched.
UPDATE request_types SET required_evidence='{"fields":["issue_date"],"attachment":true}'
WHERE code IN ('ENGLISH_CERTIFICATE','IT_CERTIFICATE') AND required_evidence='{}';
UPDATE request_types SET required_evidence='{"fields":["exam_date"],"attachment":true}'
WHERE code='EXAM_POSTPONEMENT' AND required_evidence='{}';

-- +goose StatementBegin
CREATE FUNCTION guard_identifier() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF OLD.institutional_id IS DISTINCT FROM NEW.institutional_id THEN
        RAISE EXCEPTION 'institutional identifier is immutable' USING ERRCODE='23514';
    END IF;
    RETURN NEW;
END
$$;
-- +goose StatementEnd
CREATE TRIGGER guard_identifier BEFORE UPDATE OF institutional_id ON users
    FOR EACH ROW EXECUTE FUNCTION guard_identifier();

-- +goose Down
DROP TRIGGER guard_identifier ON users;
DROP FUNCTION guard_identifier();
ALTER TABLE document_requests DROP COLUMN pickup_date;
