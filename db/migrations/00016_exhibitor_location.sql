-- +goose Up
ALTER TABLE exhibitors
ADD COLUMN location TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE exhibitors
DROP COLUMN location;
