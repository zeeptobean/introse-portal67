-- Demo student requests (PA3 SM-03): one waiting for review, one approved
-- after review, and one where staff asked the student for more information.
-- Requires 00001_demo_users.sql.
-- +goose Up
INSERT INTO document_requests (student_id, request_type, purpose, submitted_at)
SELECT u.id, r.request_type, r.purpose, r.submitted_at::timestamptz
FROM (VALUES
    ('student1@portal67.test', 'ENROLLMENT_VERIFICATION', 'Apply for a student bus pass', '2026-10-20 09:15+07'),
    ('student1@portal67.test', 'OFFICIAL_TRANSCRIPT', 'Scholarship application', '2026-10-10 14:00+07'),
    ('student2@portal67.test', 'EXAM_POSTPONEMENT', 'Confirmation of exam absence', '2026-10-12 08:30+07')
) AS r (student_email, request_type, purpose, submitted_at)
JOIN users u ON u.email = r.student_email
WHERE NOT EXISTS (
    SELECT 1 FROM document_requests d WHERE d.student_id = u.id AND d.purpose = r.purpose
);

INSERT INTO request_revisions (document_request_id, revision_number, purpose, submitted_at)
SELECT d.id, 1, d.purpose, d.submitted_at
FROM document_requests d
JOIN users u ON u.id = d.student_id
WHERE u.email IN ('student1@portal67.test', 'student2@portal67.test')
ON CONFLICT DO NOTHING;

INSERT INTO document_request_events (document_request_id, actor_id, from_status, to_status, comment, created_at)
SELECT d.id, d.student_id, NULL, 'SUBMITTED', NULL, d.submitted_at
FROM document_requests d
JOIN users u ON u.id = d.student_id
WHERE u.email IN ('student1@portal67.test', 'student2@portal67.test');

INSERT INTO document_request_events (document_request_id, actor_id, from_status, to_status, comment, created_at)
SELECT d.id, staff.id, e.from_status, e.to_status, e.comment, d.submitted_at + e.after
FROM (VALUES
    ('Scholarship application', 'SUBMITTED', 'UNDER_REVIEW', NULL, interval '1 day'),
    ('Scholarship application', 'UNDER_REVIEW', 'APPROVED',
        'Transcript is ready for pickup at the faculty office.', interval '2 days'),
    ('Confirmation of exam absence', 'SUBMITTED', 'UNDER_REVIEW', NULL, interval '1 day'),
    ('Confirmation of exam absence', 'UNDER_REVIEW', 'REQUIRES_INFORMATION',
        'Please attach a medical certificate for the exam date.', interval '2 days')
) AS e (purpose, from_status, to_status, comment, after)
JOIN document_requests d ON d.purpose = e.purpose
JOIN users staff ON staff.email = 'staff1@portal67.test';

UPDATE document_requests d SET status = 'UNDER_REVIEW', version = version + 1
FROM users u WHERE d.student_id = u.id AND d.status = 'SUBMITTED' AND (
    (u.email = 'student1@portal67.test' AND d.purpose = 'Scholarship application')
    OR (u.email = 'student2@portal67.test' AND d.purpose = 'Confirmation of exam absence'));

UPDATE document_requests d SET status = CASE d.request_type
    WHEN 'OFFICIAL_TRANSCRIPT' THEN 'APPROVED' ELSE 'REQUIRES_INFORMATION' END,
    version = version + 1
FROM users u WHERE d.student_id = u.id AND d.status = 'UNDER_REVIEW' AND (
    (u.email = 'student1@portal67.test' AND d.purpose = 'Scholarship application')
    OR (u.email = 'student2@portal67.test' AND d.purpose = 'Confirmation of exam absence'));

-- +goose Down
DELETE FROM request_revisions WHERE document_request_id IN (
    SELECT d.id FROM document_requests d JOIN users u ON u.id = d.student_id
    WHERE u.email IN ('student1@portal67.test', 'student2@portal67.test')
);
DELETE FROM document_request_events WHERE document_request_id IN (
    SELECT d.id FROM document_requests d JOIN users u ON u.id = d.student_id
    WHERE u.email IN ('student1@portal67.test', 'student2@portal67.test')
);
DELETE FROM document_requests WHERE student_id IN (
    SELECT id FROM users WHERE email IN ('student1@portal67.test', 'student2@portal67.test')
);
