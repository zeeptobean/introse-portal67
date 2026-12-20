-- +goose Up
-- The existing directory version triggers include this field, while excluding
-- password_hash. Credential resets and forced logout must invalidate JWTs too.
ALTER TABLE identity.users ADD COLUMN security_revision bigint NOT NULL DEFAULT 0;
CREATE TABLE identity.security_settings (
 singleton boolean PRIMARY KEY DEFAULT true CHECK(singleton),
 min_password_length integer NOT NULL DEFAULT 12 CHECK(min_password_length BETWEEN 12 AND 128),
 require_digit boolean NOT NULL DEFAULT false,
 identifier_limit integer NOT NULL DEFAULT 5 CHECK(identifier_limit BETWEEN 1 AND 5),
 ip_limit integer NOT NULL DEFAULT 30 CHECK(ip_limit BETWEEN 1 AND 30)
);
INSERT INTO identity.security_settings DEFAULT VALUES;
GRANT SELECT, UPDATE ON identity.security_settings TO portal67_identity;

-- Shared authorization metadata only. No service receives another service's
-- directory, password, student or business table privileges.
CREATE SCHEMA portal67_security;
CREATE TABLE portal67_security.revocations (
 user_id bigint PRIMARY KEY, min_version bigint NOT NULL
);
CREATE TABLE portal67_security.restrictions (
 role text NOT NULL CHECK(role IN ('STUDENT','LECTURER','ACADEMIC_STAFF','AFFAIRS_STAFF')),
 service text NOT NULL CHECK(service IN ('academic','registration','grades','affairs','notification','identity')),
 operation text NOT NULL CHECK(operation IN ('read','write')),
 PRIMARY KEY(role,service,operation)
);
CREATE TABLE portal67_security.audit (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 occurred_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 actor_id bigint, client_ip text NOT NULL,
 action text NOT NULL, target text NOT NULL, status integer NOT NULL,
 details jsonb NOT NULL DEFAULT '{}'
);
CREATE INDEX audit_by_actor ON portal67_security.audit(actor_id,id DESC);
CREATE INDEX audit_by_action ON portal67_security.audit(action,id DESC);
GRANT SELECT ON portal67_security.audit TO portal67_identity;
GRANT INSERT, UPDATE ON portal67_security.revocations TO portal67_identity;
GRANT INSERT, DELETE ON portal67_security.restrictions TO portal67_identity;
-- +goose StatementBegin
DO $$
DECLARE svc text;
BEGIN
 FOREACH svc IN ARRAY ARRAY['identity','academic','grades','registration','affairs','notification'] LOOP
  EXECUTE format('GRANT USAGE ON SCHEMA portal67_security TO %I','portal67_'||svc);
  EXECUTE format('GRANT SELECT ON portal67_security.revocations, portal67_security.restrictions TO %I','portal67_'||svc);
  EXECUTE format('GRANT INSERT(actor_id,client_ip,action,target,status,details) ON portal67_security.audit TO %I','portal67_'||svc);
 END LOOP;
END
$$;
-- +goose StatementEnd

-- +goose Down
DROP TABLE portal67_security.audit, portal67_security.restrictions, portal67_security.revocations;
DROP SCHEMA portal67_security;
DROP TABLE identity.security_settings;
ALTER TABLE identity.users DROP COLUMN security_revision;
