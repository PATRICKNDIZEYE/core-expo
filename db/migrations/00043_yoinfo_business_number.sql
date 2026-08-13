-- +goose Up
ALTER TABLE exhibitors
ADD COLUMN yoinfo_business_number INTEGER;

ALTER TABLE exhibitors
ADD CONSTRAINT exhibitors_yoinfo_business_number_range
CHECK (yoinfo_business_number IS NULL OR yoinfo_business_number BETWEEN 50001 AND 99999);

CREATE UNIQUE INDEX exhibitors_yoinfo_business_number_unique
ON exhibitors (yoinfo_business_number)
WHERE yoinfo_business_number IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS exhibitors_yoinfo_business_number_unique;
ALTER TABLE exhibitors DROP CONSTRAINT IF EXISTS exhibitors_yoinfo_business_number_range;
ALTER TABLE exhibitors DROP COLUMN IF EXISTS yoinfo_business_number;
