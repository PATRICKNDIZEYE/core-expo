-- +goose Up
-- Record the server-priced exhibitor visibility package on every collection.
ALTER TABLE payments ADD COLUMN package_code TEXT NOT NULL DEFAULT 'standard';

UPDATE payments
SET package_code = CASE
    WHEN expo_id <> 'ritf' THEN 'standard'
    WHEN amount = 20000 THEN 'legacy_weekly'
    WHEN amount = 50000 THEN 'starter'
    WHEN amount = 1500000 THEN 'bronze'
    WHEN amount = 2500000 THEN 'silver'
    WHEN amount = 3500000 THEN 'gold'
    WHEN amount = 5000000 THEN 'platinum'
    WHEN amount = 8000000 THEN 'title'
    ELSE 'standard'
END;

CREATE INDEX payments_package_idx ON payments (expo_id, package_code, status);

-- +goose Down
DROP INDEX payments_package_idx;
ALTER TABLE payments DROP COLUMN package_code;
