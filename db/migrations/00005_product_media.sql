-- +goose Up
CREATE TABLE product_images (
    id         SERIAL PRIMARY KEY,
    product_id INT NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    url        TEXT NOT NULL,
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX product_images_product_idx ON product_images (product_id, sort_order);

CREATE TABLE product_variants (
    id          SERIAL PRIMARY KEY,
    product_id  INT NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    label       TEXT NOT NULL,
    price_cents BIGINT,
    sort_order  INT NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX product_variants_product_idx ON product_variants (product_id, sort_order);

INSERT INTO product_images (product_id, url, sort_order)
SELECT id, image_url, 0 FROM products WHERE image_url <> '';

ALTER TABLE products DROP COLUMN image_url;

-- +goose Down
ALTER TABLE products ADD COLUMN image_url TEXT NOT NULL DEFAULT '';
UPDATE products p SET image_url = COALESCE(
    (SELECT url FROM product_images pi WHERE pi.product_id = p.id ORDER BY pi.sort_order, pi.id LIMIT 1), '');
DROP TABLE product_variants;
DROP TABLE product_images;
