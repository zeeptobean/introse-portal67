-- +goose Up
-- BR-09: component scores run from 0.0 to 10.0 with one decimal place.
-- Scores saved with two decimals are rounded half up.
ALTER TABLE grades ALTER COLUMN score TYPE NUMERIC(3,1) USING round(score, 1);
ALTER TABLE grade_revisions ALTER COLUMN score TYPE NUMERIC(3,1) USING round(score, 1);

-- +goose Down
ALTER TABLE grade_revisions ALTER COLUMN score TYPE NUMERIC(4,2);
ALTER TABLE grades ALTER COLUMN score TYPE NUMERIC(4,2);
