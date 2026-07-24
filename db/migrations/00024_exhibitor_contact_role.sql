-- +goose Up
ALTER TABLE exhibitors
ADD COLUMN contact_role TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE exhibitors
DROP COLUMN contact_role;
