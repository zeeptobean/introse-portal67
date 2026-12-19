-- +goose Up
ALTER TABLE courses ADD COLUMN IF NOT EXISTS department_id BIGINT;
ALTER TABLE courses ADD CONSTRAINT course_department_fk FOREIGN KEY(department_id) REFERENCES departments(id);
ALTER TABLE sections ADD COLUMN IF NOT EXISTS cohort_year SMALLINT CHECK (cohort_year BETWEEN 2000 AND 2100);

-- Only infer a legacy course's department when its primary lecturers agree.
UPDATE courses c SET department_id=m.department_id FROM (
    SELECT s.course_id, min(l.department_id) AS department_id
    FROM sections s JOIN lecturers l ON l.id=s.lecturer_id
    GROUP BY s.course_id HAVING count(DISTINCT l.department_id)=1
) m WHERE m.course_id=c.id AND c.department_id IS NULL;

-- +goose Down
ALTER TABLE courses DROP COLUMN department_id;
ALTER TABLE sections DROP COLUMN cohort_year;
