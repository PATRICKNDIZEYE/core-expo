-- +goose Up
CREATE TABLE yoinfo_business_cards (
    number INTEGER PRIMARY KEY CHECK (number BETWEEN 50001 AND 99999),
    merchant_code TEXT NOT NULL DEFAULT '' CHECK (merchant_code = '' OR merchant_code ~ '^[0-9]{1,8}$'),
    merchant_name TEXT NOT NULL DEFAULT '',
    printed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO yoinfo_business_cards (number, merchant_name)
SELECT yoinfo_business_number, name
FROM exhibitors
WHERE yoinfo_business_number IS NOT NULL
ON CONFLICT (number) DO NOTHING;

-- +goose Down
DROP TABLE IF EXISTS yoinfo_business_cards;
