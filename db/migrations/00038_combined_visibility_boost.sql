-- +goose Up
-- A visibility checkout may include one frozen deal-boost order. The package
-- payment remains the gateway receipt while the linked order keeps the exact
-- boost price, channels and KT fulfilment trail independently auditable.
ALTER TABLE payments
ADD COLUMN boost_order_id UUID REFERENCES deal_boost_orders(id) ON DELETE SET NULL;

CREATE INDEX payments_boost_order_idx
ON payments (boost_order_id)
WHERE boost_order_id IS NOT NULL;

-- +goose Down
DROP INDEX payments_boost_order_idx;
ALTER TABLE payments DROP COLUMN boost_order_id;
