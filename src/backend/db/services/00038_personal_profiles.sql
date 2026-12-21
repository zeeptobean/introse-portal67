-- +goose Up
CREATE TABLE identity.personal_profiles (
    user_id bigint PRIMARY KEY REFERENCES identity.users(id) ON DELETE CASCADE,
    version integer NOT NULL CHECK (version > 0),
    details jsonb NOT NULL
);
GRANT SELECT, INSERT, UPDATE ON identity.personal_profiles TO portal67_identity;

-- +goose Down
DROP TABLE identity.personal_profiles;
