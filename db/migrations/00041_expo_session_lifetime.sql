-- +goose Up
-- Keep every currently signed-in user active throughout the Expo season.
-- Newly issued sessions use the same 180-day lifetime in internal/auth.
UPDATE sessions
SET expires_at = GREATEST(expires_at, now() + interval '180 days')
WHERE expires_at > now();

-- +goose Down
-- Session expiry cannot be shortened safely after it has been issued.
