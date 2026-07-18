-- +goose Up
-- ------------------------------------------------------------
-- Per-expo pricing for the digital catalogue & expo-navigation
-- listing (NOT a physical stand fee). AgriShow is a short show on
-- ~USD 100 stands, so its listing is 50,000 RWF; RITF/Gikondo runs
-- three weeks and is framed as 30,000 RWF/week = 90,000 RWF.
-- ------------------------------------------------------------
UPDATE expos SET fee_rwf = 50000, updated_at = now() WHERE id = 'agrishow';
UPDATE expos SET fee_rwf = 90000, updated_at = now() WHERE id = 'ritf';

-- +goose Down
UPDATE expos SET fee_rwf = 147000, updated_at = now() WHERE id IN ('agrishow', 'ritf');
