-- +goose Up
CREATE TABLE registration.planner_drafts (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id UUID NOT NULL UNIQUE DEFAULT uuidv7(),
    student_id BIGINT NOT NULL REFERENCES registration.users(id),
    term_id BIGINT NOT NULL REFERENCES registration.terms(id),
    name TEXT NOT NULL CHECK (char_length(btrim(name)) BETWEEN 1 AND 100),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (student_id, term_id, name)
);
CREATE TABLE registration.planner_items (
    planner_id BIGINT NOT NULL REFERENCES registration.planner_drafts(id) ON DELETE CASCADE,
    section_id BIGINT NOT NULL REFERENCES registration.sections(id),
    position SMALLINT NOT NULL CHECK (position BETWEEN 1 AND 50),
    PRIMARY KEY (planner_id, section_id),
    UNIQUE (planner_id, position)
);
GRANT SELECT, INSERT, UPDATE ON registration.planner_drafts TO portal67_registration;
GRANT SELECT, INSERT, DELETE ON registration.planner_items TO portal67_registration;
GRANT USAGE ON SEQUENCE registration.planner_drafts_id_seq TO portal67_registration;

-- +goose Down
DROP TABLE registration.planner_items, registration.planner_drafts;
