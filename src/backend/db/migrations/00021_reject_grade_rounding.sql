-- +goose Up
-- A numeric typmod rounds before CHECK constraints run. Keep the exact
-- value so the database can reject excess precision instead of rounding it.
ALTER TABLE grades ALTER COLUMN score TYPE NUMERIC,
    ADD CONSTRAINT grades_score_increment_check CHECK (score = trunc(score, 1));
ALTER TABLE grade_revisions ALTER COLUMN score TYPE NUMERIC,
    ADD CONSTRAINT grade_revisions_score_increment_check CHECK (score = trunc(score, 1));

-- +goose Down
ALTER TABLE grade_revisions DROP CONSTRAINT grade_revisions_score_increment_check,
    ALTER COLUMN score TYPE NUMERIC(3,1);
ALTER TABLE grades DROP CONSTRAINT grades_score_increment_check,
    ALTER COLUMN score TYPE NUMERIC(3,1);
