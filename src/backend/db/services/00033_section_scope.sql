-- +goose Up
ALTER TABLE academic.courses ADD COLUMN IF NOT EXISTS department_id BIGINT;
ALTER TABLE academic.courses ADD CONSTRAINT course_department_fk FOREIGN KEY(department_id) REFERENCES academic.departments(id);
ALTER TABLE academic.sections ADD COLUMN IF NOT EXISTS cohort_year SMALLINT CHECK (cohort_year BETWEEN 2000 AND 2100);

-- Only infer a legacy course's department when its primary lecturers agree.
UPDATE academic.courses c SET department_id=m.department_id FROM (
    SELECT s.course_id, min(l.department_id) AS department_id
    FROM academic.sections s JOIN academic.lecturers l ON l.id=s.lecturer_id
    GROUP BY s.course_id HAVING count(DISTINCT l.department_id)=1
) m WHERE m.course_id=c.id AND c.department_id IS NULL;
ALTER TABLE registration.courses ADD COLUMN IF NOT EXISTS department_id BIGINT;
ALTER TABLE registration.sections ADD COLUMN IF NOT EXISTS cohort_year SMALLINT CHECK (cohort_year BETWEEN 2000 AND 2100);
UPDATE registration.courses t SET department_id=c.department_id FROM academic.courses c WHERE t.id=c.id;
UPDATE registration.sections t SET cohort_year=s.cohort_year FROM academic.sections s WHERE t.id=s.id;

-- +goose Down
ALTER TABLE registration.courses DROP COLUMN department_id;
ALTER TABLE registration.sections DROP COLUMN cohort_year;
ALTER TABLE academic.courses DROP COLUMN department_id;
ALTER TABLE academic.sections DROP COLUMN cohort_year;
