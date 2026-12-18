-- +goose Up
-- BR-09: component scores run from 0.0 to 10.0 with one decimal place. See
-- legacy migration 00016. A database created after it already has the type;
-- altering it again is harmless.
ALTER TABLE grades.grades ALTER COLUMN score TYPE NUMERIC(3,1) USING round(score, 1);
ALTER TABLE grades.grade_revisions ALTER COLUMN score TYPE NUMERIC(3,1) USING round(score, 1);

-- +goose Down
ALTER TABLE grades.grade_revisions ALTER COLUMN score TYPE NUMERIC(4,2);
ALTER TABLE grades.grades ALTER COLUMN score TYPE NUMERIC(4,2);
