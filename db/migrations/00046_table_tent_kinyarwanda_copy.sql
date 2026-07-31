-- +goose Up
ALTER TABLE yoinfo_business_cards
    ALTER COLUMN salutation SET DEFAULT E'Mushyitsi Mwiza,\nMurakaza Neza',
    ALTER COLUMN body_copy SET DEFAULT 'Sikana QR Code kugira ngo ubone aho watubonera, utange aho twakubonera, usabe ibiciro, ubone katalogi yacu, ufate rendezvous, kandi dukomeze kuvugana na nyuma ya Expo.';

UPDATE yoinfo_business_cards
SET salutation = E'Mushyitsi Mwiza,\nMurakaza Neza',
    body_copy = 'Sikana QR Code kugira ngo ubone aho watubonera, utange aho twakubonera, usabe ibiciro, ubone katalogi yacu, ufate rendezvous, kandi dukomeze kuvugana na nyuma ya Expo.',
    updated_at = now()
WHERE salutation = 'Dear Exhibitor,'
  AND body_copy = 'Visitors are using the expo guide app to find stalls and see today''s offers. If you''re not in it, you are missing out big!';

-- +goose Down
ALTER TABLE yoinfo_business_cards
    ALTER COLUMN salutation SET DEFAULT 'Dear Exhibitor,',
    ALTER COLUMN body_copy SET DEFAULT 'Visitors are using the expo guide app to find stalls and see today''s offers. If you''re not in it, you are missing out big!';
