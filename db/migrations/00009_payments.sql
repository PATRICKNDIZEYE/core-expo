-- +goose Up
-- ------------------------------------------------------------
-- Payments: XentriPay collection attempts for the exhibitor
-- registration fee. One row per attempt; the gateway lifecycle
-- is PENDING -> SUCCESS | FAILED (reconciled by a poller).
-- ------------------------------------------------------------
CREATE TABLE payments (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    exhibitor_id UUID REFERENCES exhibitors(id) ON DELETE SET NULL,
    amount       BIGINT NOT NULL CHECK (amount > 0),
    currency     TEXT NOT NULL DEFAULT 'RWF',
    method       TEXT NOT NULL CHECK (method IN ('momo','cc')),
    msisdn       TEXT NOT NULL DEFAULT '',
    refid        TEXT NOT NULL DEFAULT '',
    tid          TEXT NOT NULL DEFAULT '',
    customer_ref TEXT NOT NULL UNIQUE,
    status       TEXT NOT NULL DEFAULT 'PENDING'
                 CHECK (status IN ('PENDING','SUCCESS','FAILED')),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_payments_user ON payments(user_id, created_at DESC);
CREATE INDEX idx_payments_pending ON payments(created_at) WHERE status = 'PENDING';

-- +goose Down
DROP TABLE payments;
