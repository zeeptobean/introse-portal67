-- Demo accounts. Every account's password is "portal67".
-- Apply with: goose -dir db/seeds -no-versioning up
-- +goose Up
INSERT INTO users (email, password_hash, institutional_id, full_name, date_of_birth, role)
VALUES
    ('student1@portal67.test', '$argon2id$v=19$m=65536,t=3,p=2$pYtOseM9zozjiVyMkJkYhQ$VCHFKWAEJkvdwJ90pMQMCW6xdut3Qqe33Ud528y1E6I',
        '24120001', 'Nguyen Van An', '2006-03-14', 'student'),
    ('student2@portal67.test', '$argon2id$v=19$m=65536,t=3,p=2$pYtOseM9zozjiVyMkJkYhQ$VCHFKWAEJkvdwJ90pMQMCW6xdut3Qqe33Ud528y1E6I',
        '24120002', 'Tran Thi Binh', '2006-07-02', 'student'),
    ('lecturer1@portal67.test', '$argon2id$v=19$m=65536,t=3,p=2$pYtOseM9zozjiVyMkJkYhQ$VCHFKWAEJkvdwJ90pMQMCW6xdut3Qqe33Ud528y1E6I',
        'GV0001', 'Le Hoang Cuong', '1985-11-20', 'lecturer'),
    ('lecturer2@portal67.test', '$argon2id$v=19$m=65536,t=3,p=2$pYtOseM9zozjiVyMkJkYhQ$VCHFKWAEJkvdwJ90pMQMCW6xdut3Qqe33Ud528y1E6I',
        'GV0002', 'Pham Minh Dung', '1979-05-08', 'lecturer'),
    ('staff1@portal67.test', '$argon2id$v=19$m=65536,t=3,p=2$pYtOseM9zozjiVyMkJkYhQ$VCHFKWAEJkvdwJ90pMQMCW6xdut3Qqe33Ud528y1E6I',
        'NV0001', 'Vo Thi Em', '1990-01-25', 'staff')
ON CONFLICT DO NOTHING;

-- +goose Down
DELETE FROM users WHERE email IN (
    'student1@portal67.test', 'student2@portal67.test',
    'lecturer1@portal67.test', 'lecturer2@portal67.test', 'staff1@portal67.test'
);
