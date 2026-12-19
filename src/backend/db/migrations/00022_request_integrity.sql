-- +goose Up
-- Old submissions could move directly to APPROVED or REJECTED. Preserve
-- those rows while enforcing SM-03 on every new history entry.
-- Use a trigger in public so bootstrap can copy old rows into affairs;
-- CREATE TABLE LIKE copies CHECK constraints but does not copy triggers.
-- +goose StatementBegin
CREATE FUNCTION check_request_event_transition() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF (
        (NEW.from_status IS NULL AND NEW.to_status = 'SUBMITTED')
        OR (NEW.from_status, NEW.to_status) IN (
            ('SUBMITTED', 'UNDER_REVIEW'),
            ('UNDER_REVIEW', 'REQUIRES_INFORMATION'), ('UNDER_REVIEW', 'APPROVED'), ('UNDER_REVIEW', 'REJECTED'),
            ('REQUIRES_INFORMATION', 'SUBMITTED'), ('APPROVED', 'COMPLETED'))
    ) IS TRUE THEN
        RETURN NEW;
    END IF;
    RAISE EXCEPTION 'invalid request history transition' USING ERRCODE = '23514',
        CONSTRAINT = 'document_request_events_new_transition_check';
END
$$;
-- +goose StatementEnd

CREATE TRIGGER document_request_events_check_transition BEFORE INSERT OR UPDATE ON document_request_events
    FOR EACH ROW EXECUTE FUNCTION check_request_event_transition();

-- +goose StatementBegin
CREATE FUNCTION check_request_state() RETURNS trigger
LANGUAGE plpgsql AS $$
DECLARE
    type_active boolean;
BEGIN
    IF TG_OP = 'INSERT' THEN
        -- Hold a row lock so a concurrent deactivation and submission are
        -- ordered. Existing requests may continue through their workflow.
        SELECT is_active INTO type_active FROM request_types
            WHERE code = NEW.request_type FOR SHARE;
        IF type_active IS DISTINCT FROM true THEN
            RAISE EXCEPTION 'request type must be active' USING ERRCODE = '23514',
                CONSTRAINT = 'document_requests_active_type_check';
        END IF;
        IF NEW.status = 'SUBMITTED' AND NEW.version = 1 THEN
            RETURN NEW;
        END IF;
    ELSIF ROW(NEW.id, NEW.student_id, NEW.request_type, NEW.submitted_at)
        IS NOT DISTINCT FROM ROW(OLD.id, OLD.student_id, OLD.request_type, OLD.submitted_at)
        AND NEW.version = OLD.version + 1
        AND (NEW.purpose = OLD.purpose OR (OLD.status, NEW.status) = ('REQUIRES_INFORMATION', 'SUBMITTED'))
        AND (OLD.status, NEW.status) IN (
            ('SUBMITTED', 'UNDER_REVIEW'),
            ('UNDER_REVIEW', 'REQUIRES_INFORMATION'), ('UNDER_REVIEW', 'APPROVED'), ('UNDER_REVIEW', 'REJECTED'),
            ('REQUIRES_INFORMATION', 'SUBMITTED'), ('APPROVED', 'COMPLETED')) THEN
        RETURN NEW;
    END IF;
    RAISE EXCEPTION 'invalid request state change' USING ERRCODE = '23514',
        CONSTRAINT = 'document_requests_state_change_check';
END
$$;
-- +goose StatementEnd

CREATE TRIGGER document_requests_check_state BEFORE INSERT OR UPDATE ON document_requests
    FOR EACH ROW EXECUTE FUNCTION check_request_state();

-- +goose Down
DROP TRIGGER document_requests_check_state ON document_requests;
DROP FUNCTION check_request_state();
DROP TRIGGER document_request_events_check_transition ON document_request_events;
DROP FUNCTION check_request_event_transition();
