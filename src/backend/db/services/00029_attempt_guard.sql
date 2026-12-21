-- +goose Up
-- This private interlock contains no grades or student data. Neither service
-- can read or write it directly. Both triggers compete for the same row in
-- their business transaction, independently of stream delivery order.
LOCK TABLE registration.enrollments, grades.grades IN SHARE ROW EXCLUSIVE MODE;
CREATE TABLE portal67_events.active_attempts (
    enrollment_id bigint PRIMARY KEY,
    attempt bigint NOT NULL,
    published boolean NOT NULL DEFAULT false
);
INSERT INTO portal67_events.active_attempts
SELECT e.id, e.version, g.enrollment_id IS NOT NULL
FROM registration.enrollments e LEFT JOIN grades.grades g
    ON g.enrollment_id=e.id AND g.enrollment_version=e.version
WHERE e.status='enrolled';

-- +goose StatementBegin
CREATE FUNCTION portal67_events.track_attempt() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog AS $$
BEGIN
    IF TG_OP='UPDATE' AND OLD.status='enrolled' THEN
        DELETE FROM portal67_events.active_attempts
        WHERE enrollment_id=OLD.id AND attempt=OLD.version AND NOT published;
        IF NOT FOUND THEN
            RAISE EXCEPTION 'attempt already graded' USING ERRCODE='P6701';
        END IF;
    END IF;
    IF NEW.status='enrolled' THEN
        INSERT INTO portal67_events.active_attempts(enrollment_id,attempt) VALUES (NEW.id,NEW.version);
    END IF;
    RETURN NULL;
END $$;
-- +goose StatementEnd
CREATE TRIGGER track_attempt AFTER INSERT OR UPDATE OF status,version ON registration.enrollments
FOR EACH ROW EXECUTE FUNCTION portal67_events.track_attempt();

-- +goose StatementBegin
CREATE FUNCTION portal67_events.publish_attempt() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog AS $$
BEGIN
    UPDATE portal67_events.active_attempts SET published=true
    WHERE enrollment_id=NEW.enrollment_id AND attempt=NEW.enrollment_version;
    IF NOT FOUND THEN
        RAISE EXCEPTION 'roster changed before publication' USING ERRCODE='P6702';
    END IF;
    RETURN NULL;
END $$;
-- +goose StatementEnd
CREATE TRIGGER publish_attempt AFTER INSERT OR UPDATE OF score,enrollment_version ON grades.grades
FOR EACH ROW EXECUTE FUNCTION portal67_events.publish_attempt();
REVOKE ALL ON FUNCTION portal67_events.track_attempt(), portal67_events.publish_attempt() FROM PUBLIC;

-- +goose Down
DROP TRIGGER publish_attempt ON grades.grades;
DROP TRIGGER track_attempt ON registration.enrollments;
DROP FUNCTION portal67_events.publish_attempt(), portal67_events.track_attempt();
DROP TABLE portal67_events.active_attempts;
