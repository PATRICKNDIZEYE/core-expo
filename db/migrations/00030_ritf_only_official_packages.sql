-- +goose Up
-- RITF is the only public fair for the 2026 launch.
UPDATE expos
SET active = false, updated_at = now()
WHERE id = 'agrishow';

UPDATE expos
SET fee_rwf = 1000000, updated_at = now()
WHERE id = 'ritf';

-- Keep successful historical collections untouched. Any unfinished Starter
-- attempt must use the new official package amount before it can be retried.
UPDATE payments
SET amount = 1000000, updated_at = now()
WHERE expo_id = 'ritf'
  AND package_code = 'starter'
  AND amount = 50000
  AND status IN ('PENDING', 'FAILED');

-- +goose Down
UPDATE payments
SET amount = 50000, updated_at = now()
WHERE expo_id = 'ritf'
  AND package_code = 'starter'
  AND amount = 1000000
  AND status IN ('PENDING', 'FAILED');

UPDATE expos
SET fee_rwf = 50000, updated_at = now()
WHERE id = 'ritf';

UPDATE expos
SET active = true, updated_at = now()
WHERE id = 'agrishow';
