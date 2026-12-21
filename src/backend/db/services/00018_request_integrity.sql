-- +goose Up
-- Old submissions could move directly to APPROVED or REJECTED. Preserve
-- those rows while enforcing SM-03 on every new history entry.
ALTER TABLE affairs.document_request_events
    ADD CONSTRAINT document_request_events_new_transition_check CHECK ((
        (from_status IS NULL AND to_status = 'SUBMITTED')
        OR (from_status, to_status) IN (
            ('SUBMITTED', 'UNDER_REVIEW'),
            ('UNDER_REVIEW', 'REQUIRES_INFORMATION'), ('UNDER_REVIEW', 'APPROVED'), ('UNDER_REVIEW', 'REJECTED'),
            ('REQUIRES_INFORMATION', 'SUBMITTED'), ('APPROVED', 'COMPLETED'))
    ) IS TRUE) NOT VALID;

REVOKE UPDATE, DELETE, TRUNCATE ON affairs.document_request_events, affairs.request_revisions FROM portal67_affairs;
REVOKE INSERT, UPDATE, DELETE, TRUNCATE ON affairs.request_types FROM portal67_affairs;
REVOKE UPDATE, DELETE, TRUNCATE ON affairs.document_requests FROM portal67_affairs;
GRANT UPDATE (purpose, status, version) ON affairs.document_requests TO portal67_affairs;

-- +goose StatementBegin
CREATE FUNCTION affairs.check_request_state() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog, affairs AS $$
DECLARE
    type_active boolean;
BEGIN
    IF TG_OP = 'INSERT' THEN
        -- Hold a row lock so a concurrent deactivation and submission are
        -- ordered. Existing requests may continue through their workflow.
        SELECT is_active INTO type_active FROM affairs.request_types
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

CREATE TRIGGER document_requests_check_state BEFORE INSERT OR UPDATE ON affairs.document_requests
    FOR EACH ROW EXECUTE FUNCTION affairs.check_request_state();

-- +goose Down
DROP TRIGGER document_requests_check_state ON affairs.document_requests;
DROP FUNCTION affairs.check_request_state();
ALTER TABLE affairs.document_request_events DROP CONSTRAINT document_request_events_new_transition_check;

GRANT UPDATE, DELETE ON affairs.document_request_events, affairs.request_revisions TO portal67_affairs;
GRANT INSERT, UPDATE, DELETE ON affairs.request_types TO portal67_affairs;
GRANT UPDATE, DELETE ON affairs.document_requests TO portal67_affairs;
REVOKE UPDATE (purpose, status, version) ON affairs.document_requests FROM portal67_affairs;
