-- +goose Up
UPDATE draw_campaigns
SET title = 'Expo 2026 Visitor Draw',
    title_rw = 'Tombola ya Expo 2026',
    description = 'Verify your contact details, complete one verified sharing task, and receive your official Expo 2026 draw ticket.',
    description_rw = 'Emeza amakuru yawe, ukore kimwe mu bikorwa byo gusangiza abandi kandi kigenzurwe, maze ubone itike ya tombola ya Expo 2026.',
    prize = 'Expo 2026 prize — details will be announced by the organisers',
    prize_rw = 'Igihembo cya Expo 2026 — abategura bazatangaza ibisobanuro birambuye',
    share_message = 'Join me at Expo 2026. Open my personal link and verify your entry:'
WHERE expo_id = 'ritf';

UPDATE draw_tasks
SET title_rw = CASE code
        WHEN 'whatsapp_referral' THEN 'Sangiza inshuti kuri WhatsApp'
        WHEN 'instagram_post' THEN 'Sangiza kuri Instagram'
        WHEN 'sms_referral' THEN 'Sangiza inshuti ukoresheje SMS'
        ELSE title_rw
    END,
    instructions_rw = CASE code
        WHEN 'whatsapp_referral' THEN 'Ohereza link yawe bwite. Ibi byemezwa ari uko undi muntu ayifunguye, akiyandikisha kandi akemeza email ye.'
        WHEN 'instagram_post' THEN 'Shyira link cyangwa kode yawe muri post cyangwa reel ibonwa na bose, hanyuma wohereze URL yayo kugira ngo abategura bayigenzure.'
        WHEN 'sms_referral' THEN 'Ohereza link yawe bwite muri SMS. Itike ibarwa ari uko uwo wayoherereje yiyandikishije kandi akemeza email ye.'
        ELSE instructions_rw
    END
WHERE campaign_id IN (SELECT id FROM draw_campaigns WHERE expo_id = 'ritf');

UPDATE draw_tickets
SET ticket_code = regexp_replace(ticket_code, '^RITF-', 'EXPO-')
WHERE campaign_id IN (SELECT id FROM draw_campaigns WHERE expo_id = 'ritf')
  AND ticket_code LIKE 'RITF-%';

-- +goose Down
UPDATE draw_campaigns
SET title = 'RITF 2026 Visitor Draw',
    title_rw = 'Tombola ya RITF 2026',
    description = 'Verify your contact details, complete one verified sharing task, and receive your official draw ticket.',
    description_rw = 'Emeza amakuru yawe, ukore nibura kimwe mu bisabwa cyo gusangiza abandi, maze ubone itike yawe ya tombola.',
    prize = 'RITF visitor prize — details announced by the organiser',
    prize_rw = 'Igihembo cya RITF — ibisobanuro bizatangazwa n’abategura',
    share_message = 'Join me at RITF 2026. Open this personal link and verify your entry:'
WHERE expo_id = 'ritf';

UPDATE draw_tasks
SET title_rw = CASE code
        WHEN 'whatsapp_referral' THEN 'Tumira umuntu kuri WhatsApp'
        WHEN 'instagram_post' THEN 'Sangiza kuri Instagram'
        WHEN 'sms_referral' THEN 'Tumira umuntu ukoresheje SMS'
        ELSE title_rw
    END,
    instructions_rw = CASE code
        WHEN 'whatsapp_referral' THEN 'Ohereza undi muntu link yawe. Byemezwa gusa iyo ayifunguye akemeza amakuru ye.'
        WHEN 'instagram_post' THEN 'Shyira link cyangwa kode yawe mu nyandiko ya Instagram ibonwa na bose, maze wohereze URL yayo isuzumwe.'
        WHEN 'sms_referral' THEN 'Ohereza link yawe muri SMS. Byemezwa gusa iyo undi muntu arangije kwemezwa.'
        ELSE instructions_rw
    END
WHERE campaign_id IN (SELECT id FROM draw_campaigns WHERE expo_id = 'ritf');

UPDATE draw_tickets
SET ticket_code = regexp_replace(ticket_code, '^EXPO-', 'RITF-')
WHERE campaign_id IN (SELECT id FROM draw_campaigns WHERE expo_id = 'ritf')
  AND ticket_code LIKE 'EXPO-%';
