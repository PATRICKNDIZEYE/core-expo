-- +goose Up
-- ------------------------------------------------------------
-- Phone-first registration: email becomes optional (phone-only
-- accounts sign in with their number and skip the email OTP), and
-- users carry a country of origin (ISO 3166-1 alpha-2, default RW).
-- ------------------------------------------------------------
ALTER TABLE users ALTER COLUMN email DROP NOT NULL;
ALTER TABLE users ADD COLUMN country TEXT NOT NULL DEFAULT 'RW';
CREATE UNIQUE INDEX users_phone_uniq ON users (phone) WHERE phone IS NOT NULL;

-- +goose Down
DROP INDEX users_phone_uniq;
ALTER TABLE users DROP COLUMN country;
ALTER TABLE users ALTER COLUMN email SET NOT NULL;
