-- +goose Up
CREATE TABLE personal_profiles (
    user_id bigint PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    version integer NOT NULL CHECK (version > 0),
    details jsonb NOT NULL
);

-- +goose Down
DROP TABLE personal_profiles;
