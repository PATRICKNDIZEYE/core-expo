-- +goose Up
-- ------------------------------------------------------------
-- Phone-first registration: email becomes optional (phone-only
-- accounts sign in with their number and skip the email OTP), and
-- users carry a country of origin (ISO 3166-1 alpha-2, default RW).
-- ------------------------------------------------------------
ALTER TABLE users ALTER COLUMN email DROP NOT NULL;
ALTER TABLE users ADD COLUMN country TEXT NOT NULL DEFAULT 'RW';
-- Existing rows may share a phone (test accounts registered with the same
-- number): keep it on the newest account and clear the rest so the unique
-- index can build. Phone login did not exist before this migration, so
-- clearing a duplicate costs nothing.
UPDATE users u SET phone = NULL
FROM (SELECT id, row_number() OVER (PARTITION BY phone ORDER BY created_at DESC) AS rn
      FROM users WHERE phone IS NOT NULL) d
WHERE u.id = d.id AND d.rn > 1;
CREATE UNIQUE INDEX users_phone_uniq ON users (phone) WHERE phone IS NOT NULL;

-- +goose Down
DROP INDEX users_phone_uniq;
ALTER TABLE users DROP COLUMN country;
ALTER TABLE users ALTER COLUMN email SET NOT NULL;
