-- +goose Up
-- Teaching assignments (PA3 academic.section_lecturers): a section has one
-- primary lecturer and may have co-lecturers and teaching assistants.
-- sections.lecturer_id stays as the primary lecturer; a trigger keeps the
-- PRIMARY assignment in step with it.
CREATE TABLE section_lecturers (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    section_id BIGINT NOT NULL REFERENCES sections (id),
    lecturer_id BIGINT NOT NULL REFERENCES users (id),
    role TEXT NOT NULL CHECK (role IN ('PRIMARY', 'CO_LECTURER', 'TA')),
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (section_id, lecturer_id)
);
CREATE UNIQUE INDEX section_lecturers_primary_idx ON section_lecturers (section_id) WHERE role = 'PRIMARY';
CREATE INDEX section_lecturers_lecturer_idx ON section_lecturers (lecturer_id);

INSERT INTO section_lecturers (section_id, lecturer_id, role)
SELECT id, lecturer_id, 'PRIMARY' FROM sections;

-- +goose StatementBegin
CREATE FUNCTION sync_primary_lecturer() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    DELETE FROM section_lecturers
    WHERE section_id = NEW.id AND role = 'PRIMARY' AND lecturer_id <> NEW.lecturer_id;
    INSERT INTO section_lecturers (section_id, lecturer_id, role) VALUES (NEW.id, NEW.lecturer_id, 'PRIMARY')
    ON CONFLICT (section_id, lecturer_id) DO UPDATE SET role = 'PRIMARY'
    WHERE section_lecturers.role <> 'PRIMARY';
    RETURN NULL;
END
$$;
-- +goose StatementEnd
CREATE TRIGGER section_primary_lecturer AFTER INSERT OR UPDATE OF lecturer_id ON sections
    FOR EACH ROW EXECUTE FUNCTION sync_primary_lecturer();

-- +goose Down
DROP TRIGGER section_primary_lecturer ON sections;
DROP FUNCTION sync_primary_lecturer();
DROP TABLE section_lecturers;
