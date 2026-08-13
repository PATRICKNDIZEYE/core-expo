-- +goose Up
UPDATE draw_campaigns
SET share_message = $en$Check out this amazing offer from Expo 2026!
Get the Expo Guide and enjoy daily discounts and exclusive deals from exhibitors.
Share it with your contacts to enter a daily draw and win freebies.
Powered by Kigali Today and yoDeals.$en$,
    share_message_rw = $rw$Reba aya mahirwe adasanzwe ya Expo 2026!
Koresha Expo Guide, wishimire igabanyirizwa ry’ibiciro rya buri munsi n’amahirwe yihariye atangwa n’abamurika.
Yisangize abo muziranye kugira ngo winjire muri tombola ya buri munsi kandi utsindire impano.
Bigezwaho na Kigali Today na yoDeals.$rw$,
    share_message_fr = $fr$Découvrez cette offre exceptionnelle d’Expo 2026 !
Accédez à l’Expo Guide et profitez chaque jour de réductions et d’offres exclusives proposées par les exposants.
Partagez-le avec vos contacts pour participer à un tirage quotidien et gagner des cadeaux.
Propulsé par Kigali Today et yoDeals.$fr$
WHERE expo_id = 'ritf';

-- +goose Down
UPDATE draw_campaigns
SET share_message = $en$Check out this amazing offer from Expo 2026!
Get the Expo Guide web app and enjoy daily discounts and exclusive deals from exhibitors.
Share it with your contacts to enter a daily draw and win freebies.
Powered by Kigali Today and yoDeals.$en$,
    share_message_rw = $rw$Reba aya mahirwe adasanzwe ya Expo 2026!
Koresha porogaramu ya Expo Guide yo kuri interineti, wishimire igabanyirizwa ry’ibiciro rya buri munsi n’amahirwe yihariye atangwa n’abamurika.
Yisangize abo muziranye kugira ngo winjire muri tombola ya buri munsi kandi utsindire impano.
Bigezwaho na Kigali Today na yoDeals.$rw$,
    share_message_fr = $fr$Découvrez cette offre exceptionnelle d’Expo 2026 !
Accédez à l’application web Expo Guide et profitez chaque jour de réductions et d’offres exclusives proposées par les exposants.
Partagez-la avec vos contacts pour participer à un tirage quotidien et gagner des cadeaux.
Propulsé par Kigali Today et yoDeals.$fr$
WHERE expo_id = 'ritf';
