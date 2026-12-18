-- +goose Up
-- Receipts of registration commands (PA3 registration.operations). See
-- legacy migration 00018. The registration service owns the table.
CREATE TABLE IF NOT EXISTS registration.operations (LIKE public.operations INCLUDING ALL);
ALTER TABLE registration.operations
    DROP CONSTRAINT IF EXISTS operations_student_id_fkey,
    DROP CONSTRAINT IF EXISTS operations_section_id_fkey,
    DROP CONSTRAINT IF EXISTS operations_enrollment_id_fkey,
    ADD CONSTRAINT operations_student_id_fkey FOREIGN KEY (student_id) REFERENCES registration.users (id),
    ADD CONSTRAINT operations_section_id_fkey FOREIGN KEY (section_id) REFERENCES registration.sections (id),
    ADD CONSTRAINT operations_enrollment_id_fkey FOREIGN KEY (enrollment_id) REFERENCES registration.enrollments (id);
GRANT SELECT, INSERT, UPDATE, DELETE ON registration.operations TO portal67_registration;

-- +goose Down
DROP TABLE registration.operations;
