-- +goose Up
-- New YoExpoGuide Visibility Starter invoice:
--   service price  RWF 55,000
--   VAT (18%)      RWF  9,900
--   payable total  RWF 64,900
-- Historical payment rows are intentionally immutable. The server-side
-- package catalogue enforces RWF 64,900 for every new Starter attempt.
UPDATE expos
SET fee_rwf = 64900, updated_at = now()
WHERE id = 'ritf';

-- +goose Down
UPDATE expos
SET fee_rwf = 50000, updated_at = now()
WHERE id = 'ritf';
