-- +goose Up
ALTER TABLE products ADD COLUMN description TEXT NOT NULL DEFAULT '';
ALTER TABLE offers   ADD COLUMN details     TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE products DROP COLUMN description;
ALTER TABLE offers   DROP COLUMN details;
