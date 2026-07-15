-- +goose Up
ALTER TABLE program_events ADD COLUMN image_url TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE program_events DROP COLUMN image_url;
