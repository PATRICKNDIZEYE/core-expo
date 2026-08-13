-- +goose Up
UPDATE draw_campaigns
SET description = 'Verify your Mobile Money number, complete one verified sharing task, and receive your official Expo 2026 draw ticket.',
    description_rw = 'Emeza nimero yawe ya Mobile Money, ukore kimwe mu bikorwa byo gusangiza abandi kandi kigenzurwe, maze ubone itike ya tombola ya Expo 2026.'
WHERE expo_id = 'ritf';

UPDATE draw_tasks
SET instructions = CASE code
        WHEN 'whatsapp_referral' THEN 'Share your personal link. This task is verified only when a different person opens it, registers and verifies a unique Mobile Money number.'
        WHEN 'sms_referral' THEN 'Send your personal link by SMS. Credit is added only after a different person registers and verifies a unique Mobile Money number.'
        ELSE instructions
    END,
    instructions_rw = CASE code
        WHEN 'whatsapp_referral' THEN 'Ohereza link yawe bwite. Ibi byemezwa ari uko undi muntu ayifunguye, akiyandikisha kandi akemeza nimero ye ya Mobile Money.'
        WHEN 'sms_referral' THEN 'Ohereza link yawe bwite muri SMS. Itike ibarwa ari uko uwo wayoherereje yiyandikishije kandi akemeza nimero ye ya Mobile Money.'
        ELSE instructions_rw
    END
WHERE campaign_id IN (SELECT id FROM draw_campaigns WHERE expo_id = 'ritf');

-- +goose Down
UPDATE draw_campaigns
SET description = 'Verify your contact details, complete one verified sharing task, and receive your official Expo 2026 draw ticket.'
WHERE expo_id = 'ritf';
