-- +goose Up
CREATE TABLE grade_sheets (
    section_id BIGINT PRIMARY KEY REFERENCES sections(id),
    status TEXT NOT NULL DEFAULT 'DRAFT' CHECK (status IN ('DRAFT', 'SUBMITTED', 'FINALIZED')),
    version BIGINT NOT NULL DEFAULT 1 CHECK (version > 0)
);
CREATE TABLE grade_components (
    section_id BIGINT NOT NULL REFERENCES grade_sheets(section_id),
    name TEXT NOT NULL CHECK (char_length(btrim(name)) BETWEEN 1 AND 80),
    weight_basis_points INTEGER NOT NULL CHECK (weight_basis_points BETWEEN 1 AND 10000),
    PRIMARY KEY (section_id, name)
);
CREATE TABLE component_grades (
    section_id BIGINT NOT NULL,
    enrollment_id BIGINT NOT NULL REFERENCES enrollments(id),
    component_name TEXT NOT NULL,
    score NUMERIC NOT NULL CHECK (score BETWEEN 0 AND 10 AND score = trunc(score, 1)),
    graded_by BIGINT NOT NULL REFERENCES users(id),
    graded_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (enrollment_id, component_name),
    FOREIGN KEY (section_id, component_name) REFERENCES grade_components(section_id, name)
);
CREATE TABLE grade_sheet_events (
    section_id BIGINT NOT NULL REFERENCES grade_sheets(section_id),
    version BIGINT NOT NULL CHECK (version > 1),
    status TEXT NOT NULL CHECK (status IN ('DRAFT', 'SUBMITTED', 'FINALIZED')),
    actor_id BIGINT NOT NULL REFERENCES users(id),
    reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (status <> 'DRAFT' OR (reason IS NOT NULL AND btrim(reason) <> '')),
    PRIMARY KEY (section_id, version)
);
CREATE TABLE grade_corrections (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    section_id BIGINT NOT NULL,
    enrollment_id BIGINT NOT NULL,
    component_name TEXT NOT NULL,
    old_score NUMERIC NOT NULL CHECK (old_score BETWEEN 0 AND 10 AND old_score = trunc(old_score, 1)),
    new_score NUMERIC NOT NULL CHECK (new_score BETWEEN 0 AND 10 AND new_score = trunc(new_score, 1)),
    reason TEXT NOT NULL CHECK (char_length(btrim(reason)) BETWEEN 1 AND 1000),
    approved_by BIGINT NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (old_score <> new_score),
    FOREIGN KEY (section_id, component_name) REFERENCES grade_components(section_id, name),
    FOREIGN KEY (enrollment_id, component_name) REFERENCES component_grades(enrollment_id, component_name)
);

-- +goose Down
DROP TABLE grade_corrections, grade_sheet_events, component_grades, grade_components, grade_sheets;
