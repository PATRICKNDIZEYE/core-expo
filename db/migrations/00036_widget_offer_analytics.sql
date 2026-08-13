-- +goose Up
-- KT reads engagement per promoted offer from the append-only event stream.
-- This partial expression index keeps that dashboard query bounded as traffic grows.
CREATE INDEX events_widget_offer_idx
ON events (expo_id, ((meta ->> 'id')), kind, occurred_at DESC)
WHERE kind IN ('widget_item_view', 'widget_item_engage', 'widget_click');

-- +goose Down
DROP INDEX events_widget_offer_idx;
