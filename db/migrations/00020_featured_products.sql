-- +goose Up
CREATE TABLE featured_products (
    id           BIGSERIAL PRIMARY KEY,
    expo_id      TEXT NOT NULL REFERENCES expos(id) ON DELETE CASCADE,
    product_id   INT NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    feature_date DATE NOT NULL,
    eyebrow      TEXT NOT NULL DEFAULT 'Product of the day',
    note         TEXT NOT NULL DEFAULT '',
    is_active    BOOLEAN NOT NULL DEFAULT TRUE,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (expo_id, feature_date)
);

CREATE INDEX featured_products_current_idx
    ON featured_products (expo_id, feature_date DESC)
    WHERE is_active;

-- +goose Down
DROP TABLE featured_products;
