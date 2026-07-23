-- +goose Up
ALTER TABLE offers ADD COLUMN image_url   TEXT NOT NULL DEFAULT '';
ALTER TABLE offers ADD COLUMN badge       TEXT NOT NULL DEFAULT '';
ALTER TABLE offers ADD COLUMN accent      TEXT NOT NULL DEFAULT '';
ALTER TABLE offers ADD COLUMN valid_until DATE;
ALTER TABLE offers ADD COLUMN hidden_at   TIMESTAMPTZ;

-- +goose Down
ALTER TABLE offers DROP COLUMN hidden_at;
ALTER TABLE offers DROP COLUMN valid_until;
ALTER TABLE offers DROP COLUMN accent;
ALTER TABLE offers DROP COLUMN badge;
ALTER TABLE offers DROP COLUMN image_url;
