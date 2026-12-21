-- +goose Up
CREATE TABLE planner_drafts (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id UUID NOT NULL UNIQUE DEFAULT uuidv7(),
    student_id BIGINT NOT NULL REFERENCES users(id),
    term_id BIGINT NOT NULL REFERENCES terms(id),
    name TEXT NOT NULL CHECK (char_length(btrim(name)) BETWEEN 1 AND 100),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (student_id, term_id, name)
);
CREATE TABLE planner_items (
    planner_id BIGINT NOT NULL REFERENCES planner_drafts(id) ON DELETE CASCADE,
    section_id BIGINT NOT NULL REFERENCES sections(id),
    position SMALLINT NOT NULL CHECK (position BETWEEN 1 AND 50),
    PRIMARY KEY (planner_id, section_id),
    UNIQUE (planner_id, position)
);

-- +goose Down
DROP TABLE planner_items, planner_drafts;
