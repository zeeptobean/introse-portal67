-- +goose Up
ALTER TABLE users ADD COLUMN public_id UUID NOT NULL UNIQUE DEFAULT uuidv7();
ALTER TABLE sections ADD COLUMN public_id UUID NOT NULL UNIQUE DEFAULT uuidv7();
ALTER TABLE enrollments ADD COLUMN public_id UUID NOT NULL UNIQUE DEFAULT uuidv7();
ALTER TABLE document_requests ADD COLUMN public_id UUID NOT NULL UNIQUE DEFAULT uuidv7();

-- +goose Down
ALTER TABLE document_requests DROP COLUMN public_id;
ALTER TABLE enrollments DROP COLUMN public_id;
ALTER TABLE sections DROP COLUMN public_id;
ALTER TABLE users DROP COLUMN public_id;
