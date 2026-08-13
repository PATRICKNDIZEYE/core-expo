-- +goose Up
ALTER TABLE yoinfo_business_cards
    ADD COLUMN salutation TEXT NOT NULL DEFAULT 'Dear Exhibitor,',
    ADD COLUMN headline TEXT NOT NULL DEFAULT 'Post your offer now and get more customers today.',
    ADD COLUMN body_copy TEXT NOT NULL DEFAULT 'Visitors are using the expo guide app to find stalls and see today''s offers. If you''re not in it, you are missing out big!',
    ADD COLUMN instruction_one TEXT NOT NULL DEFAULT 'Scan the QR code below.',
    ADD COLUMN instruction_two TEXT NOT NULL DEFAULT 'Type your offer—a discount, free gift, or anything that grabs attention.',
    ADD COLUMN instruction_three TEXT NOT NULL DEFAULT 'Post it.',
    ADD COLUMN footer_copy TEXT NOT NULL DEFAULT 'Your offer goes live instantly and can be promoted across our selected media pages.';

-- +goose Down
ALTER TABLE yoinfo_business_cards
    DROP COLUMN IF EXISTS footer_copy,
    DROP COLUMN IF EXISTS instruction_three,
    DROP COLUMN IF EXISTS instruction_two,
    DROP COLUMN IF EXISTS instruction_one,
    DROP COLUMN IF EXISTS body_copy,
    DROP COLUMN IF EXISTS headline,
    DROP COLUMN IF EXISTS salutation;
