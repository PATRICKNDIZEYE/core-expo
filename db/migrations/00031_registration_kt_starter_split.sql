-- +goose Up
-- Registration Starter remains RWF 50,000. RWF 1,000,000 belongs to the
-- separate Kigali Today Starter visibility package.
UPDATE expos
SET fee_rwf = 50000, updated_at = now()
WHERE id = 'ritf';

-- Preserve any collection created during the short period when the RWF
-- 1,000,000 KT offer used the generic Starter code.
UPDATE payments
SET package_code = 'kt_starter', updated_at = now()
WHERE expo_id = 'ritf'
  AND package_code = 'starter'
  AND amount = 1000000;

-- +goose Down
UPDATE payments
SET package_code = 'starter', updated_at = now()
WHERE expo_id = 'ritf'
  AND package_code = 'kt_starter'
  AND amount = 1000000;

UPDATE expos
SET fee_rwf = 1000000, updated_at = now()
WHERE id = 'ritf';
