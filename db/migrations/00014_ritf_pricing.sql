-- +goose Up
UPDATE expos SET fee_rwf = 50000, updated_at = now() WHERE id = 'ritf';

-- +goose Down
UPDATE expos SET fee_rwf = 90000, updated_at = now() WHERE id = 'ritf';
