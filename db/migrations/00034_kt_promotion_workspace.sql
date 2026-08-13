-- +goose Up
-- Kigali Today has a deliberately narrow account role: it can operate paid
-- media requests without receiving organiser or exhibitor privileges.
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_role_check;
ALTER TABLE users
ADD CONSTRAINT users_role_check CHECK (role IN ('admin', 'exhibitor', 'kt'));

-- Public deal drafts retain their cropped artwork through account claim.
ALTER TABLE deal_drafts
ADD COLUMN image_url TEXT NOT NULL DEFAULT '';

-- KT can schedule work, keep an internal hand-off note and return proof of
-- publication without maintaining a separate spreadsheet.
ALTER TABLE deal_boost_orders
ADD COLUMN scheduled_for TIMESTAMPTZ,
ADD COLUMN internal_note TEXT NOT NULL DEFAULT '',
ADD COLUMN publication_url TEXT NOT NULL DEFAULT '',
ADD COLUMN last_handled_by UUID REFERENCES users(id) ON DELETE SET NULL;

CREATE TABLE deal_boost_events (
    id              BIGSERIAL PRIMARY KEY,
    order_id        UUID NOT NULL REFERENCES deal_boost_orders(id) ON DELETE CASCADE,
    actor_user_id   UUID REFERENCES users(id) ON DELETE SET NULL,
    from_status     TEXT NOT NULL,
    to_status       TEXT NOT NULL CHECK (to_status IN ('ready','scheduled','completed','cancelled')),
    note            TEXT NOT NULL DEFAULT '',
    publication_url TEXT NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX deal_boost_events_order_idx
ON deal_boost_events (order_id, created_at DESC);

CREATE INDEX deal_boost_orders_kt_queue_idx
ON deal_boost_orders (expo_id, payment_status, fulfilment_status, paid_at DESC);

-- +goose Down
DROP INDEX deal_boost_orders_kt_queue_idx;
DROP TABLE deal_boost_events;
ALTER TABLE deal_boost_orders
DROP COLUMN last_handled_by,
DROP COLUMN publication_url,
DROP COLUMN internal_note,
DROP COLUMN scheduled_for;
ALTER TABLE deal_drafts DROP COLUMN image_url;
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_role_check;
ALTER TABLE users
ADD CONSTRAINT users_role_check CHECK (role IN ('admin', 'exhibitor'));
