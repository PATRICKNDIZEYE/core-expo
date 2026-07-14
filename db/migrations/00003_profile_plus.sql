-- +goose Up
-- Business profile upgrades: social media links on exhibitors, and uploads
-- moved out of the static tree (/static/uploads/... -> /uploads/...).

ALTER TABLE exhibitors
    ADD COLUMN instagram TEXT NOT NULL DEFAULT '',
    ADD COLUMN facebook  TEXT NOT NULL DEFAULT '',
    ADD COLUMN x         TEXT NOT NULL DEFAULT '',
    ADD COLUMN tiktok    TEXT NOT NULL DEFAULT '',
    ADD COLUMN whatsapp  TEXT NOT NULL DEFAULT '';

UPDATE exhibitors
   SET logo_url = replace(logo_url, '/static/uploads/', '/uploads/')
 WHERE logo_url LIKE '/static/uploads/%';

UPDATE exhibitor_images
   SET url = replace(url, '/static/uploads/', '/uploads/')
 WHERE url LIKE '/static/uploads/%';

UPDATE products
   SET image_url = replace(image_url, '/static/uploads/', '/uploads/')
 WHERE image_url LIKE '/static/uploads/%';

-- +goose Down
UPDATE products
   SET image_url = replace(image_url, '/uploads/', '/static/uploads/')
 WHERE image_url LIKE '/uploads/%';

UPDATE exhibitor_images
   SET url = replace(url, '/uploads/', '/static/uploads/')
 WHERE url LIKE '/uploads/%';

UPDATE exhibitors
   SET logo_url = replace(logo_url, '/uploads/', '/static/uploads/')
 WHERE logo_url LIKE '/uploads/%';

ALTER TABLE exhibitors
    DROP COLUMN instagram,
    DROP COLUMN facebook,
    DROP COLUMN x,
    DROP COLUMN tiktok,
    DROP COLUMN whatsapp;
