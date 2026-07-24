-- +goose Up
-- Paid distribution orders for deals composed through the public QR funnel.
-- Prices are snapshotted on the order so catalogue price changes never alter
-- an existing customer's bill or receipt.
CREATE TABLE deal_boost_orders (
    id                       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    draft_token              UUID NOT NULL UNIQUE REFERENCES deal_drafts(token) ON DELETE CASCADE,
    expo_id                  TEXT NOT NULL REFERENCES expos(id) ON DELETE CASCADE,
    subscriber_user_id       UUID REFERENCES users(id) ON DELETE SET NULL,
    offer_id                 INT UNIQUE REFERENCES offers(id) ON DELETE SET NULL,
    channels                 TEXT[] NOT NULL,
    subtotal_rwf             BIGINT NOT NULL CHECK (subtotal_rwf > 0),
    discount_percent         INT NOT NULL DEFAULT 0 CHECK (discount_percent IN (0, 30)),
    discount_rwf             BIGINT NOT NULL DEFAULT 0 CHECK (discount_rwf >= 0),
    total_rwf                BIGINT NOT NULL CHECK (total_rwf > 0),
    payment_status           TEXT NOT NULL DEFAULT 'UNPAID'
                             CHECK (payment_status IN ('UNPAID','PENDING','SUCCESS','FAILED')),
    fulfilment_status        TEXT NOT NULL DEFAULT 'awaiting_payment'
                             CHECK (fulfilment_status IN ('awaiting_payment','ready','scheduled','completed','cancelled')),
    created_at               TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at               TIMESTAMPTZ NOT NULL DEFAULT now(),
    paid_at                  TIMESTAMPTZ,
    CHECK (cardinality(channels) > 0),
    CHECK (discount_rwf = (subtotal_rwf * discount_percent) / 100),
    CHECK (total_rwf = subtotal_rwf - discount_rwf),
    CHECK ((payment_status = 'SUCCESS') = (paid_at IS NOT NULL))
);

CREATE TABLE deal_boost_payments (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id       UUID NOT NULL REFERENCES deal_boost_orders(id) ON DELETE CASCADE,
    amount_rwf     BIGINT NOT NULL CHECK (amount_rwf > 0),
    currency       TEXT NOT NULL DEFAULT 'RWF',
    method         TEXT NOT NULL CHECK (method IN ('momo','cc')),
    payer_name     TEXT NOT NULL,
    payer_email    TEXT NOT NULL DEFAULT '',
    msisdn         TEXT NOT NULL,
    refid          TEXT NOT NULL DEFAULT '',
    tid            TEXT NOT NULL DEFAULT '',
    customer_ref   TEXT NOT NULL UNIQUE,
    status         TEXT NOT NULL DEFAULT 'PENDING'
                   CHECK (status IN ('PENDING','SUCCESS','FAILED')),
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX deal_boost_orders_admin_idx
ON deal_boost_orders (expo_id, payment_status, created_at DESC);

CREATE INDEX deal_boost_payments_pending_idx
ON deal_boost_payments (created_at)
WHERE status = 'PENDING';

CREATE UNIQUE INDEX deal_boost_one_pending_attempt_idx
ON deal_boost_payments (order_id)
WHERE status = 'PENDING';

CREATE UNIQUE INDEX deal_boost_one_success_attempt_idx
ON deal_boost_payments (order_id)
WHERE status = 'SUCCESS';

-- +goose Down
DROP TABLE deal_boost_payments;
DROP TABLE deal_boost_orders;
