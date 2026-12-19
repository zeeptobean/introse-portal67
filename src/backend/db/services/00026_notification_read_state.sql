-- +goose Up
ALTER TABLE notification.notifications ADD COLUMN read_at TIMESTAMPTZ;

-- +goose Down
ALTER TABLE notification.notifications DROP COLUMN read_at;
