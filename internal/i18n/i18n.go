// Package i18n provides the trilingual message catalogue for the visitor-facing
// site. Kinyarwanda is the default language; French and English are selectable
// via ?lang= (persisted in a cookie).
package i18n

import (
	"fmt"
	"net/http"
	"time"
)

const (
	CookieName = "ritf_lang"
	Default    = "rw"
)

// kigaliTZ: all fair times are shown in Kigali time (UTC+02, no DST).
var kigaliTZ = time.FixedZone("CAT", 2*3600)

var weekdayNames = map[string][7]string{
	"en": {"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"},
	"rw": {"Ku cyumweru", "Kuwa mbere", "Kuwa kabiri", "Kuwa gatatu", "Kuwa kane", "Kuwa gatanu", "Kuwa gatandatu"},
	"fr": {"Dimanche", "Lundi", "Mardi", "Mercredi", "Jeudi", "Vendredi", "Samedi"},
}

var monthNames = map[string][12]string{
	"en": {"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"},
	"rw": {"Mutarama", "Gashyantare", "Werurwe", "Mata", "Gicurasi", "Kamena", "Nyakanga", "Kanama", "Nzeri", "Ukwakira", "Ugushyingo", "Ukuboza"},
	"fr": {"janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août", "septembre", "octobre", "novembre", "décembre"},
}

// FormatDay renders a localized "Tuesday 28 July" style date in Kigali time.
func FormatDay(lang string, t time.Time) string {
	lt := t.In(kigaliTZ)
	wd, ok := weekdayNames[lang]
	if !ok {
		wd = weekdayNames["en"]
	}
	mo, ok := monthNames[lang]
	if !ok {
		mo = monthNames["en"]
	}
	return fmt.Sprintf("%s %d %s", wd[lt.Weekday()], lt.Day(), mo[lt.Month()-1])
}

// FormatRange renders a localized "28 July – 17 August 2026" style date range
// in Kigali time. Collapses the month when both dates share it.
func FormatRange(lang string, a, b time.Time) string {
	la, lb := a.In(kigaliTZ), b.In(kigaliTZ)
	mo, ok := monthNames[lang]
	if !ok {
		mo = monthNames["en"]
	}
	if la.Year() != lb.Year() {
		return fmt.Sprintf("%d %s %d – %d %s %d", la.Day(), mo[la.Month()-1], la.Year(), lb.Day(), mo[lb.Month()-1], lb.Year())
	}
	if la.Month() == lb.Month() {
		if la.Day() == lb.Day() {
			return fmt.Sprintf("%d %s %d", la.Day(), mo[la.Month()-1], la.Year())
		}
		return fmt.Sprintf("%d – %d %s %d", la.Day(), lb.Day(), mo[la.Month()-1], la.Year())
	}
	return fmt.Sprintf("%d %s – %d %s %d", la.Day(), mo[la.Month()-1], lb.Day(), mo[lb.Month()-1], la.Year())
}

// FormatClock renders the local wall-clock time ("14:30") in Kigali time.
func FormatClock(t time.Time) string {
	return t.In(kigaliTZ).Format("15:04")
}

// FormatDTLocal renders t for <input type="datetime-local"> values, in Kigali time.
func FormatDTLocal(t time.Time) string {
	return t.In(kigaliTZ).Format("2006-01-02T15:04")
}

func Supported(l string) bool {
	switch l {
	case "rw", "fr", "en":
		return true
	}
	return false
}

// Resolve picks the request language: explicit ?lang= wins, then the cookie,
// then the Kinyarwanda default.
func Resolve(r *http.Request) string {
	if q := r.URL.Query().Get("lang"); Supported(q) {
		return q
	}
	if c, err := r.Cookie(CookieName); err == nil && Supported(c.Value) {
		return c.Value
	}
	return Default
}

// T returns the message for key in lang, falling back to English, then to the
// key itself (so untranslated strings degrade gracefully instead of erroring).
func T(lang, key string) string {
	if m, ok := messages[key]; ok {
		if v, ok := m[lang]; ok && v != "" {
			return v
		}
		if v, ok := m["en"]; ok {
			return v
		}
	}
	return key
}

var messages = map[string]map[string]string{
	// ---- site & page titles (keys match the titles handlers pass) ----
	"site.tagline":          {"en": "Rwanda International Trade Fair", "rw": "Imurikagurisha Mpuzamahanga ry'u Rwanda", "fr": "Foire Commerciale Internationale du Rwanda"},
	"Home":                  {"en": "Home", "rw": "Ahabanza", "fr": "Accueil"},
	"Stands":                {"en": "Stands", "rw": "Sitandi", "fr": "Stands"},
	"Sponsors":              {"en": "Sponsors", "rw": "Abaterankunga", "fr": "Sponsors"},
	"Live":                  {"en": "Happening now", "rw": "Ibiri kuba", "fr": "En ce moment"},
	"Log in":                {"en": "Log in", "rw": "Injira", "fr": "Connexion"},
	"Register":              {"en": "Register", "rw": "Iyandikishe", "fr": "Inscription"},
	"Verify your account":   {"en": "Verify your account", "rw": "Emeza konti yawe", "fr": "Vérifiez votre compte"},
	"Create your RITF deal": {"en": "Create your RITF deal", "rw": "Tangaza poromosiyo yawe muri RITF", "fr": "Créez votre offre RITF"},
	"Your deal is ready":    {"en": "Your deal is ready", "rw": "Poromosiyo yawe iriteguye", "fr": "Votre offre est prête"},

	// ---- nav ----
	"nav.exhibitors": {"en": "Exhibitors", "rw": "Abamurikabikorwa", "fr": "Exposants"},
	"nav.map":        {"en": "Floor map", "rw": "Ikarita", "fr": "Plan"},
	"nav.sponsors":   {"en": "Sponsors", "rw": "Abaterankunga", "fr": "Sponsors"},
	"nav.events":     {"en": "Programme", "rw": "Gahunda", "fr": "Programme"},
	"nav.promotions": {"en": "Promotions", "rw": "Kwamamaza", "fr": "Promotions"},
	"nav.productday": {"en": "Product of the day", "rw": "Igicuruzwa cy'umunsi", "fr": "Produit du jour"},
	"nav.live":       {"en": "Happening now", "rw": "Ibiri kuba", "fr": "En ce moment"},
	"nav.login":      {"en": "Log in", "rw": "Injira", "fr": "Connexion"},
	"nav.logout":     {"en": "Log out", "rw": "Sohoka", "fr": "Déconnexion"},
	"nav.book":       {"en": "Register your stand", "rw": "Andikisha sitandi yawe", "fr": "Inscrivez votre stand"},
	"nav.pricing":    {"en": "Pricing", "rw": "Ibiciro", "fr": "Tarifs"},
	"nav.mystand":    {"en": "My stand", "rw": "Sitandi yanjye", "fr": "Mon stand"},
	"nav.console":    {"en": "Console", "rw": "Ubuyobozi", "fr": "Console"},
	"nav.settings":   {"en": "Settings", "rw": "Igenamiterere", "fr": "Paramètres"},
	"my.switch":      {"en": "Switch fair", "rw": "Hindura imurikagurisha", "fr": "Changer de foire"},
	"my.join_h":      {"en": "Also exhibiting at this fair?", "rw": "Urimurika no muri iri murikagurisha?", "fr": "Vous exposez aussi à cette foire ?"},
	"my.join_sub": {
		"en": "Set up your listing for it — its own storefront, product catalogue and map location.",
		"rw": "Fungura urutonde rwawe kuri ryo — iduka, katalogi y'ibicuruzwa n'aho uherereye ku ikarita byihariye.",
		"fr": "Créez votre inscription pour celle-ci — sa propre vitrine, son catalogue produits et son emplacement sur le plan.",
	},
	"my.join_cta": {"en": "Join this fair", "rw": "Injira muri iri murikagurisha", "fr": "Rejoindre cette foire"},

	// ---- expo chooser landing ----
	"chooser.title": {"en": "Choose your fair", "rw": "Hitamo imurikagurisha", "fr": "Choisissez votre foire"},
	"chooser.sub": {
		"en": "yoExpoGuide powers Rwanda's major exhibitions. Pick the fair you're visiting or exhibiting at.",
		"rw": "yoExpoGuide ikoreshwa n'imurikagurisha akomeye yo mu Rwanda. Hitamo iryo ugiye gusura cyangwa kumurikamo.",
		"fr": "yoExpoGuide propulse les grandes expositions du Rwanda. Choisissez la foire que vous visitez ou où vous exposez.",
	},
	"chooser.enter": {"en": "Enter the fair →", "rw": "Injira mu murikagurisha →", "fr": "Entrer dans la foire →"},

	// ---- home hero ----
	"home.h1": {"en": "The fair, online —<br/>all year round.", "rw": "Imurikagurisha kuri interineti —<br/>umwaka wose.", "fr": "La foire en ligne —<br/>toute l'année."},
	"home.sub": {
		"en": "yoExpoGuide gives every exhibitor a digital storefront, an interactive booth on the exhibition map and customer enquiries that keep coming — until the next edition.",
		"rw": "yoExpoGuide iha buri umurikabikorwa urubuga rwe rwa digitale, sitandi igaragara ku ikarita y'imurikagurisha, n'abakiriya bakomeza kumubaza — kugeza ku murikagurisha rikurikira.",
		"fr": "yoExpoGuide offre à chaque exposant une vitrine numérique, un stand interactif sur le plan de l'exposition et des demandes clients qui continuent d'arriver — jusqu'à l'édition suivante.",
	},
	"plan.tba":           {"en": "Dates to be announced", "rw": "Amatariki azatangazwa", "fr": "Dates à annoncer"},
	"cta.find":           {"en": "Find an exhibitor", "rw": "Shaka umumurikabikorwa", "fr": "Trouver un exposant"},
	"cta.live":           {"en": "What's happening now", "rw": "Reba ibiri kuba", "fr": "Ce qui se passe en ce moment"},
	"cta.register":       {"en": "Register your stand", "rw": "Andikisha sitandi yawe", "fr": "Inscrivez votre stand"},
	"cta.pricing":        {"en": "See pricing & what's included", "rw": "Reba ibiciro n'ibikubiyemo", "fr": "Voir les tarifs et le contenu"},
	"home.sponsors_link": {"en": "This year's sponsors →", "rw": "Abaterankunga b'uyu mwaka →", "fr": "Les sponsors de cette année →"},

	// ---- organiser / partner lockups ----
	"org.by":          {"en": "Organised by", "rw": "Ryateguwe na", "fr": "Organisée par"},
	"org.with":        {"en": "In partnership with", "rw": "Ku bufatanye na", "fr": "En partenariat avec"},
	"org.psf":         {"en": "Private Sector Federation", "rw": "Urugaga rw'Abikorera", "fr": "Fédération du Secteur Privé"},
	"org.psf_sub":     {"en": "Urugaga rw'Abikorera · PSF Rwanda", "rw": "PSF Rwanda", "fr": "PSF Rwanda"},
	"org.minicom":     {"en": "Ministry of Trade and Industry", "rw": "Minisiteri y'Ubucuruzi n'Inganda", "fr": "Ministère du Commerce et de l'Industrie"},
	"org.minicom_sub": {"en": "Republic of Rwanda · MINICOM", "rw": "Repubulika y'u Rwanda · MINICOM", "fr": "République du Rwanda · MINICOM"},

	// ---- fair facts strip ----
	"facts.exhibitors": {"en": "exhibitors on the grounds", "rw": "abamurikabikorwa mu kibuga", "fr": "exposants sur le site"},
	"facts.countries":  {"en": "countries represented", "rw": "ibihugu bihagarariwe", "fr": "pays représentés"},
	"facts.days":       {"en": "days of the fair", "rw": "iminsi y'imurikagurisha", "fr": "jours de foire"},
	"facts.since":      {"en": "running every year since", "rw": "rikorwa buri mwaka kuva", "fr": "organisée chaque année depuis"},

	// ---- home sections ----
	"sectors.h":   {"en": "Browse by sector", "rw": "Reba ku byiciro", "fr": "Parcourir par secteur"},
	"sectors.sub": {"en": "Every sector and zone of the exhibition grounds, in one directory.", "rw": "Ibyiciro byose n'uduce twose tw'ikibuga, ku rutonde rumwe.", "fr": "Tous les secteurs et zones du site de l'exposition, dans un seul annuaire."},
	"sectors.all": {"en": "See all exhibitors →", "rw": "Reba abamurikabikorwa bose →", "fr": "Voir tous les exposants →"},
	"grounds.h":   {"en": "On the grounds", "rw": "Mu kibuga", "fr": "Sur le site"},
	"grounds.sub": {"en": "A taste of who's exhibiting this year.", "rw": "Bamwe mu bamurika uyu mwaka.", "fr": "Un aperçu des exposants de cette année."},
	"grounds.all": {"en": "Browse everything →", "rw": "Reba byose →", "fr": "Tout parcourir →"},

	"plan.h":           {"en": "Plan your visit", "rw": "Tegura uruzinduko rwawe", "fr": "Préparez votre visite"},
	"plan.when":        {"en": "When", "rw": "Igihe", "fr": "Quand"},
	"plan.when_sub":    {"en": "Open every day of the fair, 9:00 – 22:00. Evenings are liveliest.", "rw": "Rifunguye buri munsi, kuva 9:00 kugeza 22:00. Nimugoroba ni ho hasusurutse cyane.", "fr": "Ouverte tous les jours de 9h00 à 22h00. Les soirées sont les plus animées."},
	"plan.where":       {"en": "Where", "rw": "Aho riberera", "fr": "Où"},
	"plan.where_sub":   {"en": "Easy to reach from the city centre. Parking on site.", "rw": "Biroroshye kuhagera uvuye mu mujyi rwagati. Hari aho guparika imodoka.", "fr": "Facile d'accès depuis le centre-ville. Parking sur place."},
	"plan.exhibit":     {"en": "Exhibiting?", "rw": "Urashaka kumurika?", "fr": "Vous exposez ?"},
	"plan.exhibit_v":   {"en": "Book your stand online", "rw": "Fata sitandi kuri interineti", "fr": "Réservez votre stand en ligne"},
	"plan.exhibit_sub": {"en": "Register your business and get a public storefront in the directory.", "rw": "Andikisha ubucuruzi bwawe, uhabwe urubuga rugaragara ku rutonde rw'abamurikabikorwa.", "fr": "Inscrivez votre entreprise et obtenez une vitrine publique dans l'annuaire."},
	"plan.exhibit_cta": {"en": "Start here →", "rw": "Tangirira hano →", "fr": "Commencez ici →"},

	// ---- map ----
	"map.h":    {"en": "Find us", "rw": "Aho turi", "fr": "Nous trouver"},
	"map.dir":  {"en": "Get directions →", "rw": "Reba inzira →", "fr": "Itinéraire →"},
	"map.book": {"en": "Your stand will be right here on the grounds.", "rw": "Sitandi yawe izaba hano mu kibuga.", "fr": "Votre stand sera ici, sur le site."},

	// ---- pricing (yoExpoGuide subscription) ----
	"price.kicker": {"en": "Pricing", "rw": "Ibiciro", "fr": "Tarifs"},
	"price.h":      {"en": "One fee. Visibility until the next edition.", "rw": "Ubwishyu bumwe. Kugaragara kugeza ku murikagurisha rikurikira.", "fr": "Un seul paiement. Une visibilité jusqu'à la prochaine édition."},
	"price.sub": {
		"en": "The yoExpoGuide subscription is a one-time fee paid for a specific exhibition. It stays active throughout the fair and keeps delivering post-event digital marketing, product listings, customer enquiries and online visibility until the next edition — typically a full year — at no additional cost.",
		"rw": "Ifatabuguzi rya yoExpoGuide ni ubwishyu bwishyurwa rimwe ku imurikagurisha rimwe. Rikomeza gukora mu gihe cyose cy'imurikagurisha, rigakomeza kukugezaho kwamamaza kwa digitale, urutonde rw'ibicuruzwa, ibibazo by'abakiriya no kugaragara kuri interineti kugeza ku murikagurisha rikurikira — nta kindi wishyura.",
		"fr": "L'abonnement yoExpoGuide est un paiement unique pour une exposition donnée. Il reste actif pendant toute la foire et continue d'assurer marketing digital, catalogue produits, demandes clients et visibilité en ligne jusqu'à l'édition suivante — en général une année complète — sans frais supplémentaires.",
	},
	"price.per":         {"en": "per exhibitor · one-time, per exhibition", "rw": "kuri buri umurika · rimwe gusa, ku imurikagurisha", "fr": "par exposant · paiement unique, par exposition"},
	"price.daily_badge": {"en": "That's about RWF 30,000 a week", "rw": "Ni nka RWF 30,000 ku cyumweru", "fr": "Soit environ 30 000 RWF par semaine"},
	"price.daily": {
		"en": "Roughly RWF 30,000 a week of the fair — a small amount, and your digital storefront and catalogue keep working until the next edition at no extra cost.",
		"rw": "Nka RWF 30,000 ku cyumweru cy'imurikagurisha — amafaranga make, kandi iduka ryawe rya digitale na katalogi bikomeza gukora kugeza ku murikagurisha rikurikira nta yandi wongeyeho.",
		"fr": "Environ 30 000 RWF par semaine de foire — un petit montant, et votre vitrine numérique et votre catalogue restent actifs jusqu'à la prochaine édition sans frais supplémentaires.",
	},
	"price.included_h":   {"en": "What's included", "rw": "Ibikubiyemo", "fr": "Ce qui est inclus"},
	"price.included_sub": {"en": "Every subscribed exhibitor receives:", "rw": "Buri umurika wiyandikishije ahabwa:", "fr": "Chaque exposant abonné reçoit :"},
	"inc.1":              {"en": "Digital exhibitor profile", "rw": "Umwirondoro wa digitale w'umurika", "fr": "Profil exposant numérique"},
	"inc.2":              {"en": "Interactive exhibitor listing on the yoExpoGuide platform", "rw": "Kugaragara ku rutonde rw'urubuga rwa yoExpoGuide", "fr": "Listing exposant interactif sur la plateforme yoExpoGuide"},
	"inc.3":              {"en": "Digital product and services catalogue", "rw": "Katalogi ya digitale y'ibicuruzwa na serivisi", "fr": "Catalogue numérique des produits et services"},
	"inc.4":              {"en": "Interactive booth location on the digital exhibition map", "rw": "Aho sitandi yawe iherereye ku ikarita ya digitale y'imurikagurisha", "fr": "Emplacement interactif du stand sur le plan numérique de l'exposition"},
	"inc.5":              {"en": "Digital storefront for product and service promotion", "rw": "Urubuga rwa digitale rwo kwamamaza ibicuruzwa na serivisi", "fr": "Vitrine numérique pour la promotion des produits et services"},
	"inc.6":              {"en": "Visitor favourites and bookmarking", "rw": "Abashyitsi baguhitamo mu byo bakunda", "fr": "Favoris et enregistrements des visiteurs"},
	"inc.7":              {"en": "Visitor analytics and engagement reports", "rw": "Raporo z'imibare y'abashyitsi n'uko bagukurikira", "fr": "Statistiques visiteurs et rapports d'engagement"},
	"inc.8":              {"en": "Company contact information and social media links", "rw": "Aderesi z'ikigo n'imbuga nkoranyambaga zacyo", "fr": "Coordonnées de l'entreprise et liens réseaux sociaux"},
	"inc.9":              {"en": "Appointment and meeting requests", "rw": "Gusabwa gahunda n'inama n'abakiriya", "fr": "Demandes de rendez-vous et de réunions"},
	"inc.10":             {"en": "Continuous digital presence until the next edition of the exhibition", "rw": "Gukomeza kugaragara kuri digitale kugeza ku murikagurisha rikurikira", "fr": "Présence numérique continue jusqu'à la prochaine édition de l'exposition"},
	"inc.11":             {"en": "Future updates and announcements from the exhibition community", "rw": "Amakuru n'amatangazo bizakurikira by'umuryango w'imurikagurisha", "fr": "Mises à jour et annonces futures de la communauté de l'exposition"},
	"push.h":             {"en": "Push notification campaign", "rw": "Ubutumwa bwamamaza bugera ku bashyitsi", "fr": "Campagne de notifications push"},
	"push.sub": {
		"en": "Send targeted promotional notifications to visitors during the exhibition — product launches, special offers, booth activities, giveaways and meeting invitations.",
		"rw": "Ohereza ubutumwa bwamamaza bugenewe abashyitsi mu gihe cy'imurikagurisha — ibicuruzwa bishya, ibiciro byihariye, ibikorwa kuri sitandi, impano no gutumira mu nama.",
		"fr": "Envoyez des notifications promotionnelles ciblées aux visiteurs pendant l'exposition — lancements de produits, offres spéciales, animations du stand, cadeaux et invitations à des rendez-vous.",
	},
	"roi.h": {"en": "Return on investment", "rw": "Inyungu ku ishoramari", "fr": "Retour sur investissement"},
	"roi.sub": {
		"en": "A typical exhibition lasts only a few days. With yoExpoGuide, enquiries, product views, customer engagement and sales opportunities continue long after the fair ends — up to the next edition. Your participation becomes a year-round marketing asset, not a short-term activity.",
		"rw": "Imurikagurisha risanzwe rimara iminsi mike gusa. Hamwe na yoExpoGuide, ibibazo by'abakiriya, kureba ibicuruzwa n'amahirwe yo kugurisha bikomeza no nyuma y'imurikagurisha — kugeza ku rikurikira. Kwitabira imurikagurisha bihinduka igikorwa cyo kwamamaza umwaka wose.",
		"fr": "Une exposition ne dure que quelques jours. Avec yoExpoGuide, les demandes, les vues produits et les opportunités de vente continuent bien après la foire — jusqu'à l'édition suivante. Votre participation devient un atout marketing permanent, pas une action ponctuelle.",
	},

	// ---- add-on services ----
	"addons.h":     {"en": "Optional add-on services", "rw": "Serivisi z'inyongera", "fr": "Services optionnels"},
	"addons.sub":   {"en": "Combine any of these to increase your visibility and visitor engagement.", "rw": "Hitamo izo ushaka kugira ngo urusheho kugaragara no gukurura abashyitsi.", "fr": "Combinez-les librement pour augmenter votre visibilité et l'engagement des visiteurs."},
	"addon1.name":  {"en": "Featured Sponsor Package", "rw": "Paki y'Umuterankunga Wihariye", "fr": "Pack Sponsor Premium"},
	"addon1.badge": {"en": "only 10 slots available", "rw": "imyanya 10 gusa", "fr": "seulement 10 places"},
	"addon1.i1":    {"en": "Premium sponsor status", "rw": "Umwanya w'umuterankunga wihariye", "fr": "Statut de sponsor premium"},
	"addon1.i2":    {"en": "Logo displayed prominently on the yoExpoGuide web and mobile apps", "rw": "Ikirango cyawe kigaragara cyane ku rubuga no kuri porogaramu za yoExpoGuide", "fr": "Logo mis en avant sur les applications web et mobile yoExpoGuide"},
	"addon1.i3":    {"en": "Featured placement on the home page and sponsor banner placement", "rw": "Umwanya wihariye ku ipaji y'itangiriro n'ibendera ry'umuterankunga", "fr": "Placement en vedette sur la page d'accueil et bannière sponsor"},
	"addon1.i4":    {"en": "Priority visibility in visitor searches", "rw": "Kuza imbere mu bisubizo by'ubushakashatsi bw'abashyitsi", "fr": "Visibilité prioritaire dans les recherches des visiteurs"},
	"addon1.i5":    {"en": "Recognition across official event communications", "rw": "Kuvugwa mu butumwa bwemewe bw'imurikagurisha", "fr": "Mention dans les communications officielles de l'événement"},
	"addon1.i6":    {"en": "Featured sponsor status throughout the exhibition period", "rw": "Kugaragara nk'umuterankunga wihariye mu gihe cyose cy'imurikagurisha", "fr": "Statut de sponsor en vedette pendant toute la durée de l'exposition"},
	"addon2.name":  {"en": "Digital Business Card, Guest Registration & Payment Table Tent", "rw": "Ikarita y'Ubucuruzi ya Digitale, Kwandikisha Abashyitsi no Kwakira Ubwishyu (Table Tent)", "fr": "Carte de visite numérique, enregistrement des visiteurs et paiement (chevalet de table)"},
	"addon2.sub": {
		"en": "A branded QR table tent at your booth doubles as a digital business card and a guest registration tool. Visitors scan it to:",
		"rw": "Akamenyetso ka QR gashyirwa kuri sitandi yawe gakora nk'ikarita y'ubucuruzi ya digitale n'igikoresho cyo kwandikisha abashyitsi. Abashyitsi bagasikana kugira ngo:",
		"fr": "Un chevalet QR à votre stand sert à la fois de carte de visite numérique et d'outil d'enregistrement des visiteurs. Les visiteurs le scannent pour :",
	},
	"addon2.i1":    {"en": "Register and pick up your contacts", "rw": "Biyandikishe kandi bafate aderesi zawe", "fr": "S'enregistrer et récupérer vos coordonnées"},
	"addon2.i2":    {"en": "Request quotations and schedule meetings", "rw": "Basabe ibiciro kandi bafate gahunda y'inama", "fr": "Demander des devis et planifier des réunions"},
	"addon2.i3":    {"en": "Pay by US dollar card — you receive the funds instantly in Rwandan francs", "rw": "Bishyure n'ikarita y'amadolari — ubwishyu bukugeraho ako kanya mu mafaranga y'u Rwanda", "fr": "Payer par carte en dollars US — fonds reçus instantanément en francs rwandais"},
	"addon2.i4":    {"en": "Follow you online and receive your future updates and promotions", "rw": "Bagukurikire kuri interineti kandi babone amakuru n'amatangazo yawe", "fr": "Vous suivre en ligne et recevoir vos actualités et promotions"},
	"addon3.name":  {"en": "Promotional Media Services", "rw": "Serivisi zo Gukora Ibyamamaza", "fr": "Services de production média"},
	"addon3.badge": {"en": "on quotation", "rw": "ku giciro cyumvikanyweho", "fr": "sur devis"},
	"addon3.i1":    {"en": "Promotional video placement on your exhibitor profile", "rw": "Videwo yo kwamamaza ishyirwa ku mwirondoro wawe", "fr": "Vidéo promotionnelle sur votre profil exposant"},
	"addon3.i2":    {"en": "Company introduction and product demonstration videos", "rw": "Videwo zerekana ikigo cyawe n'ibicuruzwa byawe", "fr": "Vidéos de présentation de l'entreprise et de démonstration produit"},
	"addon3.i3":    {"en": "Professional product photography and showcase videos", "rw": "Amafoto y'umwuga y'ibicuruzwa na videwo zibyerekana", "fr": "Photographie professionnelle des produits et vidéos de mise en valeur"},
	"addon3.i4":    {"en": "Marketing materials for the yoExpoGuide platform and other channels", "rw": "Ibikoresho byo kwamamaza kuri yoExpoGuide no ku yandi mayira", "fr": "Supports marketing pour la plateforme yoExpoGuide et d'autres canaux"},
	"cta2.h":       {"en": "Ready to grow beyond the fair days?", "rw": "Witeguye kwaguka kurenza iminsi y'imurikagurisha?", "fr": "Prêt à aller au-delà des jours de foire ?"},
	"cta2.sub":     {"en": "Register your stand now — your digital storefront is live before the gates open.", "rw": "Andikisha sitandi yawe nonaha — urubuga rwawe rwa digitale ruba rukora mbere y'uko imurikagurisha ritangira.", "fr": "Inscrivez votre stand dès maintenant — votre vitrine numérique est en ligne avant l'ouverture des portes."},

	// ---- countdown ----
	"cd.open":     {"en": "Gates open in", "rw": "Hasigaye ngo ritangire", "fr": "Ouverture des portes dans"},
	"cd.on":       {"en": "Day {d} of {n} · closes in", "rw": "Umunsi wa {d} kuri {n} · hasigaye", "fr": "Jour {d} sur {n} · fermeture dans"},
	"cd.days":     {"en": "days", "rw": "iminsi", "fr": "jours"},
	"cd.hrs":      {"en": "hours", "rw": "amasaha", "fr": "heures"},
	"cd.min":      {"en": "min", "rw": "iminota", "fr": "min"},
	"cd.sec":      {"en": "sec", "rw": "amasegonda", "fr": "sec"},
	"cd.plan_btn": {"en": "Plan your visit", "rw": "Tegura uruzinduko", "fr": "Préparez votre visite"},
	"cd.enter":    {"en": "Enter the fair →", "rw": "Injira mu murikagurisha →", "fr": "Entrer dans la foire →"},
	// ---- cookie consent ----
	"cookie.title": {"en": "Cookies on yoExpoGuide", "rw": "Cookies kuri yoExpoGuide", "fr": "Cookies sur yoExpoGuide"},
	"cookie.body": {
		"en": "We use a session cookie to keep exhibitors signed in, and anonymous first-party counts of stand visits so organisers can see what's popular. No ads, no third-party trackers.",
		"rw": "Dukoresha cookie ituma abamurikabikorwa baguma binjiye, n'imibare rusange itaranga umuntu ku giti cye ifasha abateguye kumenya ibikunzwe. Nta kwamamaza, nta bandi badukurikirana.",
		"fr": "Nous utilisons un cookie de session pour garder les exposants connectés, ainsi que des comptages anonymes des visites de stands pour aider les organisateurs. Pas de publicité, pas de traceurs tiers.",
	},
	"cookie.accept":    {"en": "Accept", "rw": "Emera", "fr": "Accepter"},
	"cookie.essential": {"en": "Essential only", "rw": "Ibikenewe gusa", "fr": "Essentiels uniquement"},

	// ---- about page ----
	"about.title":  {"en": "About", "rw": "Ibyerekeye", "fr": "À propos"},
	"about.kicker": {"en": "About yoExpoGuide", "rw": "Ibyerekeye yoExpoGuide", "fr": "À propos de yoExpoGuide"},
	"about.h1":     {"en": "The fair, online — all year round.", "rw": "Imurikagurisha kuri interineti — umwaka wose.", "fr": "La foire en ligne — toute l'année."},
	"about.intro1": {
		"en": "Trade fairs, exhibitions, conferences and expos remain among the most effective platforms for businesses to showcase products, generate leads, launch innovations and build strategic partnerships. Yet many exhibitions still rely on printed catalogues, static floor plans, manual information desks and temporary interactions that end when the event closes.",
		"rw": "Imurikagurisha, inama n'imbuga z'ubucuruzi bikomeje kuba uburyo bunoze cyane ubucuruzi bwerekanamo ibicuruzwa, bubona abakiriya bashya, bwerekana udushya kandi bukubaka ubufatanye. Nyamara imurikagurisha menshi aracyakoresha udutabo twacapwe, amakarita adahinduka, ibiro by'amakuru bikorwa n'abantu, n'imikoranire irangirana n'igitaramo.",
		"fr": "Foires commerciales, expositions, conférences et salons restent parmi les plateformes les plus efficaces pour présenter des produits, générer des contacts, lancer des innovations et bâtir des partenariats stratégiques. Pourtant, beaucoup d'expositions reposent encore sur des catalogues imprimés, des plans statiques, des comptoirs d'information manuels et des interactions éphémères qui s'arrêtent à la fermeture de l'événement.",
	},
	"about.intro2": {
		"en": "Visitors often struggle to locate exhibitors, discover relevant products, schedule meetings or revisit exhibitors after the event. Exhibitors have limited opportunities to keep engaging visitors once the exhibition has ended, while organisers lack meaningful data about visitor movement, engagement and exhibitor performance.",
		"rw": "Abashyitsi bakunze kugorwa no kubona abamurikabikorwa, kubona ibicuruzwa bibareba, gufata gahunda z'inama cyangwa kongera kugera ku bamurikabikorwa nyuma y'igitaramo. Abamurikabikorwa na bo ntibabona uburyo bwo gukomeza kuvugana n'abashyitsi imurikagurisha rirangiye, mu gihe abateguye batabona imibare ifatika ku byerekeye ingendo z'abashyitsi n'imikorere ya sitandi.",
		"fr": "Les visiteurs peinent souvent à localiser les exposants, à découvrir les produits pertinents, à planifier des rendez-vous ou à recontacter les exposants après l'événement. Les exposants ont peu de moyens de garder le lien avec les visiteurs une fois l'exposition terminée, et les organisateurs manquent de données sur les déplacements, l'engagement et la performance des stands.",
	},
	"about.intro3": {
		"en": "To address these challenges, Edupoto Rwanda Ltd has developed yoExpoGuide — an intelligent digital platform that transforms exhibitions into interactive, data-driven, year-round business ecosystems.",
		"rw": "Kugira ngo ibyo bibazo bikemuke, Edupoto Rwanda Ltd yakoze yoExpoGuide — urubuga rwa digitale ruhindura imurikagurisha ahantu h'ubucuruzi hakora umwaka wose, hashingiye ku mibare kandi hafite imikoranire.",
		"fr": "Pour répondre à ces défis, Edupoto Rwanda Ltd a développé yoExpoGuide — une plateforme numérique intelligente qui transforme les expositions en écosystèmes d'affaires interactifs, pilotés par les données et actifs toute l'année.",
	},
	"about.what_h": {"en": "What is yoExpoGuide?", "rw": "yoExpoGuide ni iki?", "fr": "Qu'est-ce que yoExpoGuide ?"},
	"about.what_p1": {
		"en": "yoExpoGuide is a Smart Event platform that combines an interactive digital exhibition catalogue, indoor navigation, an exhibitor marketplace, visitor engagement tools and business intelligence in one integrated solution.",
		"rw": "yoExpoGuide ni urubuga rw'ibitaramo bigezweho ruhuza katalogi ya digitale y'imurikagurisha, kuyobora imbere mu kibuga, isoko ry'abamurikabikorwa, ibikoresho bihuza abashyitsi n'ubucuruzi, n'isesengura ry'imibare — byose mu gisubizo kimwe.",
		"fr": "yoExpoGuide est une plateforme d'événements intelligents qui réunit catalogue numérique interactif, navigation intérieure, marketplace des exposants, outils d'engagement des visiteurs et intelligence d'affaires dans une seule solution intégrée.",
	},
	"about.what_p2": {
		"en": "Accessible through smartphones, QR codes, event websites, digital kiosks and mobile applications, it gives visitors everything they need to discover, navigate, interact and transact during and after an exhibition — a seamless digital layer connecting organisers, exhibitors, sponsors and visitors before, during and long after the event.",
		"rw": "Rugerwaho hifashishijwe telefoni, kode za QR, imbuga z'ibitaramo, ibyuma bya digitale na porogaramu za telefoni; ruha abashyitsi ibyo bakeneye byose byo kubona, kuyoborwa, gukorana no kugura mu gihe cy'imurikagurisha na nyuma yaryo — ruhuza abateguye, abamurikabikorwa, abaterankunga n'abashyitsi mbere, mu gihe cyaryo, na nyuma yaryo.",
		"fr": "Accessible via smartphones, codes QR, sites d'événements, bornes numériques et applications mobiles, elle donne aux visiteurs tout ce qu'il faut pour découvrir, se repérer, interagir et acheter pendant et après une exposition — une couche numérique fluide reliant organisateurs, exposants, sponsors et visiteurs avant, pendant et longtemps après l'événement.",
	},
	"about.prob_h":    {"en": "The problem", "rw": "Ikibazo", "fr": "Le problème"},
	"about.prob_lead": {"en": "Traditional exhibitions face several challenges:", "rw": "Imurikagurisha isanzwe ihura n'ibibazo byinshi:", "fr": "Les expositions traditionnelles font face à plusieurs défis :"},
	"about.prob1":     {"en": "Printed catalogues become outdated immediately after printing.", "rw": "Udutabo twacapwe duhita dutakaza agaciro tumaze gucapwa.", "fr": "Les catalogues imprimés sont obsolètes dès leur impression."},
	"about.prob2":     {"en": "Visitors struggle to locate exhibitors and products.", "rw": "Abashyitsi bagorwa no kubona abamurikabikorwa n'ibicuruzwa.", "fr": "Les visiteurs peinent à localiser exposants et produits."},
	"about.prob3":     {"en": "Valuable networking opportunities are often missed.", "rw": "Amahirwe y'ingenzi yo guhura n'abafatanyabikorwa akunze gutakara.", "fr": "De précieuses occasions de réseautage sont souvent manquées."},
	"about.prob4":     {"en": "Exhibitor engagement typically ends when the exhibition closes.", "rw": "Imikoranire n'abamurikabikorwa ikunze kurangirana n'imurikagurisha.", "fr": "L'engagement des exposants s'arrête généralement à la clôture."},
	"about.prob5":     {"en": "Organisers have limited visibility into visitor behaviour and booth performance.", "rw": "Abateguye ntibabona neza imyitwarire y'abashyitsi n'imikorere ya sitandi.", "fr": "Les organisateurs manquent de visibilité sur le comportement des visiteurs et la performance des stands."},
	"about.prob_out":  {"en": "These limitations reduce the return on investment for organisers, exhibitors and attendees alike.", "rw": "Izo mbogamizi zigabanya inyungu ku bateguye, ku bamurikabikorwa no ku bashyitsi.", "fr": "Ces limites réduisent le retour sur investissement des organisateurs, des exposants et des visiteurs."},
	"about.sol_h":     {"en": "The yoExpoGuide solution", "rw": "Igisubizo cya yoExpoGuide", "fr": "La solution yoExpoGuide"},
	"about.sol_p": {
		"en": "yoExpoGuide turns exhibition venues into intelligent digital environments where visitors easily navigate the venue, discover exhibitors, explore products, schedule meetings, receive personalised recommendations and keep purchasing long after the exhibition has ended — combining digital mapping, AI-powered discovery, exhibitor storefronts, event information, analytics and interactive engagement tools in a single digital ecosystem.",
		"rw": "yoExpoGuide ihindura ibibuga by'imurikagurisha ahantu ha digitale: abashyitsi bayoborwa mu kibuga byoroshye, bakabona abamurikabikorwa, bakareba ibicuruzwa, bagafata gahunda z'inama, bakabona ibyifuzo bibareba kandi bagakomeza kugura n'igihe imurikagurisha ryarangiye — ihuza amakarita ya digitale, ubushakashatsi bufashwa na AI, amaduka y'abamurikabikorwa, amakuru y'igitaramo n'isesengura mu rubuga rumwe.",
		"fr": "yoExpoGuide transforme les sites d'exposition en environnements numériques intelligents : les visiteurs s'orientent facilement, découvrent les exposants, explorent les produits, planifient des rendez-vous, reçoivent des recommandations personnalisées et continuent d'acheter bien après la fin de l'exposition — cartographie numérique, découverte par IA, vitrines d'exposants, informations d'événement, analytique et outils d'engagement réunis dans un seul écosystème.",
	},
	"about.obj_h":      {"en": "Objectives", "rw": "Intego", "fr": "Objectifs"},
	"about.obj1":       {"en": "Enhance visitor experience through intelligent navigation.", "rw": "Kunoza urugendo rw'abashyitsi hifashishijwe ubuyobozi bugezweho.", "fr": "Améliorer l'expérience visiteur grâce à une navigation intelligente."},
	"about.obj2":       {"en": "Increase visibility for exhibitors and sponsors.", "rw": "Kongera kugaragara kw'abamurikabikorwa n'abaterankunga.", "fr": "Accroître la visibilité des exposants et des sponsors."},
	"about.obj3":       {"en": "Extend business opportunities beyond exhibition days.", "rw": "Kwagura amahirwe y'ubucuruzi kurenza iminsi y'imurikagurisha.", "fr": "Étendre les opportunités d'affaires au-delà des jours d'exposition."},
	"about.obj4":       {"en": "Improve networking between buyers and exhibitors.", "rw": "Kunoza imikoranire hagati y'abaguzi n'abamurikabikorwa.", "fr": "Améliorer le réseautage entre acheteurs et exposants."},
	"about.obj5":       {"en": "Provide organisers with real-time operational insights.", "rw": "Guha abateguye amakuru y'imikorere ako kanya.", "fr": "Fournir aux organisateurs des informations opérationnelles en temps réel."},
	"about.obj6":       {"en": "Enable data-driven decision making for future events.", "rw": "Gushoboza gufata ibyemezo bishingiye ku mibare ku bitaramo bizaza.", "fr": "Permettre des décisions fondées sur les données pour les événements futurs."},
	"about.obj7":       {"en": "Support the digital transformation of exhibitions and trade fairs.", "rw": "Gushyigikira ihindurwa rya digitale ry'imurikagurisha.", "fr": "Soutenir la transformation numérique des expositions et foires."},
	"about.feat_h":     {"en": "Key features", "rw": "Ibiranga urubuga", "fr": "Fonctionnalités clés"},
	"about.f1.name":    {"en": "Interactive digital event catalogue", "rw": "Katalogi ya digitale y'igitaramo", "fr": "Catalogue numérique interactif"},
	"about.f1.desc":    {"en": "Browse exhibitors, products, services, schedules, speakers and sponsors in a catalogue that is updated in real time.", "rw": "Reba abamurikabikorwa, ibicuruzwa, serivisi, gahunda, abavuga n'abaterankunga muri katalogi ivugururwa ako kanya.", "fr": "Parcourez exposants, produits, services, programmes, intervenants et sponsors dans un catalogue mis à jour en temps réel."},
	"about.f2.name":    {"en": "Interactive indoor navigation", "rw": "Kuyoborwa imbere mu kibuga", "fr": "Navigation intérieure interactive"},
	"about.f2.desc":    {"en": "Turn-by-turn digital maps locate exhibitors, halls, meeting rooms, food courts, emergency services and exits — with QR access and optional Bluetooth, Wi-Fi, RFID or indoor positioning.", "rw": "Amakarita ya digitale akuyobora intambwe ku yindi ku bamurikabikorwa, amazu, ibyumba by'inama, aho kurira, serivisi z'ubutabazi n'imiryango — hifashishijwe QR, Bluetooth, Wi-Fi cyangwa RFID.", "fr": "Des cartes numériques guident pas à pas vers exposants, halls, salles de réunion, espaces restauration, services d'urgence et sorties — accès QR et Bluetooth, Wi-Fi, RFID ou positionnement intérieur en option."},
	"about.f3.name":    {"en": "Smart exhibitor profiles", "rw": "Imyirondoro igezweho y'abamurikabikorwa", "fr": "Profils d'exposants intelligents"},
	"about.f3.desc":    {"en": "Company overview, product catalogue, photos and videos, offers, contacts, social links, brochures, location, appointment booking and live enquiries.", "rw": "Incamake y'ikigo, katalogi y'ibicuruzwa, amafoto na videwo, ibiciro byihariye, aderesi, imbuga nkoranyambaga, udutabo, aho kiherereye, gufata gahunda n'ibibazo bihita bisubizwa.", "fr": "Présentation de l'entreprise, catalogue produits, photos et vidéos, offres, contacts, réseaux sociaux, brochures, localisation, prise de rendez-vous et demandes en direct."},
	"about.f4.name":    {"en": "Appointment scheduling", "rw": "Gufata gahunda z'inama", "fr": "Prise de rendez-vous"},
	"about.f4.desc":    {"en": "Visitors book meetings with exhibitors directly on the platform, cutting waiting times and improving business engagement.", "rw": "Abashyitsi bafata gahunda z'inama n'abamurikabikorwa bakoresheje urubuga, bikagabanya igihe cyo gutegereza.", "fr": "Les visiteurs réservent leurs rendez-vous directement sur la plateforme, réduisant l'attente et améliorant l'engagement."},
	"about.f5.name":    {"en": "Digital storefront", "rw": "Iduka rya digitale", "fr": "Vitrine numérique"},
	"about.f5.desc":    {"en": "Exhibitors keep selling online after the event: visitors buy products, request quotations, submit enquiries, save products and place future orders.", "rw": "Abamurikabikorwa bakomeza kugurisha kuri interineti nyuma y'igitaramo: abashyitsi bagura, basaba ibiciro, babaza, babika ibicuruzwa kandi bagatumiza.", "fr": "Les exposants continuent de vendre en ligne après l'événement : achats, demandes de devis, questions, produits enregistrés et commandes futures."},
	"about.f6.name":    {"en": "AI-powered discovery", "rw": "Ubushakashatsi bufashwa na AI", "fr": "Découverte assistée par IA"},
	"about.f6.desc":    {"en": "Recommends exhibitors, products, seminars and networking opportunities based on interests, searches, location and previous interactions.", "rw": "Ikwereka abamurikabikorwa, ibicuruzwa, amasomo n'amahirwe yo guhura bishingiye ku byo ukunda, ubushakashatsi bwawe n'aho uherereye.", "fr": "Recommande exposants, produits, séminaires et opportunités de réseautage selon les intérêts, recherches, localisation et interactions précédentes."},
	"about.f7.name":    {"en": "Smart search and filters", "rw": "Ubushakashatsi n'akayunguruzo bigezweho", "fr": "Recherche et filtres intelligents"},
	"about.f7.desc":    {"en": "Search by industry, product category, country, hall, booth number, keywords, featured products or special offers.", "rw": "Shakisha ukurikije urwego, icyiciro cy'ibicuruzwa, igihugu, inzu, nomero ya sitandi, amagambo, ibicuruzwa byatoranyijwe cyangwa ibiciro byihariye.", "fr": "Recherchez par secteur, catégorie de produit, pays, hall, numéro de stand, mots-clés, produits en vedette ou offres spéciales."},
	"about.f8.name":    {"en": "QR code integration", "rw": "Ikoreshwa rya kode za QR", "fr": "Intégration de codes QR"},
	"about.f8.desc":    {"en": "Each booth's QR code opens the exhibitor's profile, catalogue, promotions, contacts and online store instantly.", "rw": "Kode ya QR ya buri sitandi ihita ifungura umwirondoro w'umurika, katalogi, ibyamamaza, aderesi n'iduka rye rya interineti.", "fr": "Le code QR de chaque stand ouvre instantanément profil, catalogue, promotions, contacts et boutique en ligne de l'exposant."},
	"about.f9.name":    {"en": "Live event updates", "rw": "Amakuru y'igitaramo ako kanya", "fr": "Actualités en direct"},
	"about.f9.desc":    {"en": "Publish schedule changes, session reminders, emergency notices, product launches, announcements, promotions and giveaways in real time.", "rw": "Tangaza impinduka za gahunda, kwibutsa amasomo, amatangazo y'ubutabazi, ibicuruzwa bishya, ibyamamaza n'impano ako kanya.", "fr": "Publiez changements d'horaires, rappels de sessions, avis d'urgence, lancements de produits, annonces, promotions et cadeaux en temps réel."},
	"about.f10.name":   {"en": "Digital lead capture", "rw": "Gukusanya abakiriya mu buryo bwa digitale", "fr": "Capture numérique de contacts"},
	"about.f10.desc":   {"en": "Capture visitor information digitally, replacing business-card collection and simplifying post-event follow-up.", "rw": "Andika amakuru y'abashyitsi mu buryo bwa digitale, bisimbura gukusanya udukarita kandi byoroshya gukurikirana nyuma y'igitaramo.", "fr": "Capturez les coordonnées des visiteurs numériquement, remplaçant les cartes de visite et simplifiant le suivi après l'événement."},
	"about.f11.name":   {"en": "Visitor favourites", "rw": "Ibyatoranyijwe n'abashyitsi", "fr": "Favoris des visiteurs"},
	"about.f11.desc":   {"en": "Bookmark exhibitors, products and sessions into personal itineraries that remain accessible after the event.", "rw": "Bika abamurikabikorwa, ibicuruzwa n'amasomo mu rutonde rwawe bwite rukomeza kuboneka nyuma y'igitaramo.", "fr": "Enregistrez exposants, produits et sessions dans des itinéraires personnels accessibles après l'événement."},
	"about.f12.name":   {"en": "Analytics dashboard", "rw": "Ikibaho cy'isesengura", "fr": "Tableau de bord analytique"},
	"about.f12.desc":   {"en": "Visitor traffic, popular booths, heat maps, search trends, navigation patterns, session attendance, engagement, demographics and marketplace performance.", "rw": "Ingendo z'abashyitsi, sitandi zikunzwe, amakarita y'ubushyuhe, ibyashakishijwe, uko abantu bagenda, ubwitabire bw'amasomo n'imikorere y'isoko.", "fr": "Trafic visiteurs, stands populaires, cartes de chaleur, tendances de recherche, parcours, fréquentation des sessions, engagement, démographie et performance du marché."},
	"about.ben_h":      {"en": "Benefits", "rw": "Inyungu", "fr": "Bénéfices"},
	"about.ben1_h":     {"en": "For visitors", "rw": "Ku bashyitsi", "fr": "Pour les visiteurs"},
	"about.ben1_p":     {"en": "Less time searching, more time engaging: easy navigation, relevant exhibitors, personalised recommendations, meeting scheduling, product information and connections that last after the event.", "rw": "Igihe gito cyo gushakisha, igihe kinini cyo gukorana: kuyoborwa byoroshye, abamurikabikorwa babareba, ibyifuzo byihariye, gahunda z'inama n'imikoranire ikomeza nyuma y'igitaramo.", "fr": "Moins de temps à chercher, plus de temps à échanger : navigation facile, exposants pertinents, recommandations personnalisées, rendez-vous, informations produits et liens qui durent après l'événement."},
	"about.ben2_h":     {"en": "For exhibitors", "rw": "Ku bamurikabikorwa", "fr": "Pour les exposants"},
	"about.ben2_p":     {"en": "Greater visibility, richer digital branding, qualified leads, appointment management, online storefronts, visitor analytics and sales opportunities that outlast the exhibition.", "rw": "Kugaragara cyane, ikirango gikomeye kuri digitale, abakiriya nyabo, gucunga gahunda, amaduka ya interineti, isesengura ry'abashyitsi n'amahirwe yo kugurisha arenga imurikagurisha.", "fr": "Plus de visibilité, une image numérique enrichie, des contacts qualifiés, la gestion des rendez-vous, des vitrines en ligne, des statistiques visiteurs et des ventes qui dépassent l'exposition."},
	"about.ben3_h":     {"en": "For organisers", "rw": "Ku bateguye", "fr": "Pour les organisateurs"},
	"about.ben3_p":     {"en": "A modern event platform that improves visitor satisfaction, boosts sponsor value, delivers operational insight, cuts printing costs and measures event performance.", "rw": "Urubuga rugezweho rw'ibitaramo runoza uburambe bw'abashyitsi, rukongera agaciro k'abaterankunga, rutanga amakuru y'imikorere, rukagabanya ibiciro byo gucapa kandi rukapima imikorere y'igitaramo.", "fr": "Une plateforme moderne qui améliore la satisfaction des visiteurs, valorise les sponsors, fournit des informations opérationnelles, réduit les coûts d'impression et mesure la performance de l'événement."},
	"about.impact_h":   {"en": "Expected impact", "rw": "Ingaruka ziteganyijwe", "fr": "Impact attendu"},
	"about.imp1":       {"en": "Improve visitor satisfaction and engagement.", "rw": "Kunoza uburambe n'ubwitabire bw'abashyitsi.", "fr": "Améliorer la satisfaction et l'engagement des visiteurs."},
	"about.imp2":       {"en": "Increase exhibitor return on investment.", "rw": "Kongera inyungu ku ishoramari ry'abamurikabikorwa.", "fr": "Accroître le retour sur investissement des exposants."},
	"about.imp3":       {"en": "Enhance sponsor visibility and value.", "rw": "Kongera kugaragara n'agaciro k'abaterankunga.", "fr": "Renforcer la visibilité et la valeur des sponsors."},
	"about.imp4":       {"en": "Extend exhibition business opportunities year-round.", "rw": "Kwagura amahirwe y'ubucuruzi umwaka wose.", "fr": "Étendre les opportunités d'affaires toute l'année."},
	"about.imp5":       {"en": "Reduce reliance on printed materials.", "rw": "Kugabanya gukoresha ibicapwa.", "fr": "Réduire la dépendance aux supports imprimés."},
	"about.imp6":       {"en": "Improve operational efficiency for organisers.", "rw": "Kunoza imikorere y'abateguye.", "fr": "Améliorer l'efficacité opérationnelle des organisateurs."},
	"about.imp7":       {"en": "Generate valuable event intelligence through real-time analytics.", "rw": "Gutanga amakuru y'agaciro binyuze mu isesengura rikorwa ako kanya.", "fr": "Générer des informations précieuses grâce à l'analytique en temps réel."},
	"about.imp8":       {"en": "Position Rwanda and the region as leaders in smart, digitally enabled exhibitions.", "rw": "Gushyira u Rwanda n'akarere ku isonga mu murikagurisha rigezweho rya digitale.", "fr": "Positionner le Rwanda et la région comme leaders des expositions intelligentes et numériques."},
	"about.contact_h":  {"en": "For more information", "rw": "Ku bindi bisobanuro", "fr": "Pour plus d'informations"},
	"feat.more":        {"en": "See all features", "rw": "Reba ibiranga byose", "fr": "Voir toutes les fonctionnalités"},
	"about.product_of": {"en": "yoExpoGuide is a product of Edupoto Rwanda Ltd.", "rw": "yoExpoGuide ni igicuruzwa cya Edupoto Rwanda Ltd.", "fr": "yoExpoGuide est un produit d'Edupoto Rwanda Ltd."},

	// ---- footer ----
	"footer.desc": {
		"en": "yoExpoGuide — the fair, online, all year round. The official digital platform of Rwanda's major fairs and exhibitions, giving every exhibitor a storefront that works until the next edition.",
		"rw": "yoExpoGuide — imurikagurisha kuri interineti, umwaka wose. Urubuga rwemewe rwa digitale rw'imurikagurisha akomeye yo mu Rwanda, ruha buri wese umurika ubucuruzi bwe iduka rya digitale rikora kugeza ku murikagurisha rikurikira.",
		"fr": "yoExpoGuide — la foire en ligne, toute l'année. La plateforme numérique officielle des grandes foires et expositions du Rwanda, offrant à chaque exposant une vitrine active jusqu'à la prochaine édition.",
	},
	"footer.visit": {"en": "Visit", "rw": "Uruzinduko", "fr": "Visiter"},
	"footer.hours": {"en": "Open daily, 9:00 – 22:00", "rw": "Rifunguye buri munsi, 9:00 – 22:00", "fr": "Ouvert tous les jours, 9h00 – 22h00"},
	"footer.dir":   {"en": "Directory", "rw": "Urutonde", "fr": "Annuaire"},
	"footer.all":   {"en": "All exhibitors", "rw": "Abamurikabikorwa bose", "fr": "Tous les exposants"},
	"footer.login": {"en": "Exhibitor login", "rw": "Kwinjira kw'abamurika", "fr": "Connexion exposant"},
	"footer.copy":  {"en": "© 2026 yoExpoGuide · Edupoto Rwanda Ltd", "rw": "© 2026 yoExpoGuide · Edupoto Rwanda Ltd", "fr": "© 2026 yoExpoGuide · Edupoto Rwanda Ltd"},
	"footer.addr":  {"en": "Kigali, Rwanda", "rw": "Kigali, u Rwanda", "fr": "Kigali, Rwanda"},

	// ---- auth: shared brand panel ----
	"st.exhibitors": {"en": "Exhibitors", "rw": "Abamurika", "fr": "Exposants"},
	"st.countries":  {"en": "Countries", "rw": "Ibihugu", "fr": "Pays"},
	"st.days":       {"en": "Fair days", "rw": "Iminsi", "fr": "Jours"},
	"st.fairs":      {"en": "Fairs", "rw": "Imurikagurisha", "fr": "Foires"},

	// ---- login ----
	"login.h1":        {"en": "Rwanda's major fairs, online.", "rw": "Imurikagurisha akomeye yo mu Rwanda, kuri interineti.", "fr": "Les grandes foires du Rwanda, en ligne."},
	"login.brand_sub": {"en": "Manage your stand, publish your products, and reach the thousands of visitors walking the grounds every day.", "rw": "Genzura sitandi yawe, utangaze ibicuruzwa byawe, ugere ku bashyitsi ibihumbi basura ikibuga buri munsi.", "fr": "Gérez votre stand, publiez vos produits et touchez les milliers de visiteurs qui parcourent le site chaque jour."},
	"login.orgline":   {"en": "Home of the Rwanda International Trade Fair and the Rwanda AgriShow.", "rw": "Aho usanga Imurikagurisha Mpuzamahanga ry'u Rwanda na Rwanda AgriShow.", "fr": "La plateforme de la Foire Commerciale Internationale du Rwanda et du Rwanda AgriShow."},
	"login.kicker":    {"en": "Sign in", "rw": "Kwinjira", "fr": "Connexion"},
	"login.h":         {"en": "Welcome back", "rw": "Murakaza neza", "fr": "Bon retour"},
	"login.sub":       {"en": "Exhibitors and organisers use the same login.", "rw": "Abamurikabikorwa n'abateguye bakoresha uburyo bumwe bwo kwinjira.", "fr": "Exposants et organisateurs utilisent la même connexion."},
	"login.email":     {"en": "Email address", "rw": "Aderesi imeyili", "fr": "Adresse e-mail"},
	"login.id":        {"en": "Email or phone number", "rw": "Imeyili cyangwa nimero ya telefoni", "fr": "E-mail ou numéro de téléphone"},
	"login.password":  {"en": "Password", "rw": "Ijambo ry'ibanga", "fr": "Mot de passe"},
	"login.submit":    {"en": "Sign in", "rw": "Injira", "fr": "Se connecter"},
	"login.noacct":    {"en": "No account yet?", "rw": "Nta konti urafite?", "fr": "Pas encore de compte ?"},
	"login.reg":       {"en": "Register your stand →", "rw": "Andikisha sitandi yawe →", "fr": "Inscrivez votre stand →"},
	"login.sessions":  {"en": "Sessions expire after 30 days.", "rw": "Igihe cyo kwinjira kirangira nyuma y'iminsi 30.", "fr": "Les sessions expirent après 30 jours."},
	"login.back":      {"en": "← Back to the fair", "rw": "← Subira ku murikagurisha", "fr": "← Retour à la foire"},

	// ---- register ----
	"reg.brand_kicker":    {"en": "Exhibit at the fair", "rw": "Murika mu imurikagurisha", "fr": "Exposez à la foire"},
	"reg.brand_h":         {"en": "Put your business in front of thousands of visitors.", "rw": "Menyekanisha ubucuruzi bwawe ku bashyitsi ibihumbi.", "fr": "Présentez votre entreprise à des milliers de visiteurs."},
	"reg.brand_sub":       {"en": "Register your business, publish products and offers, and get discovered by visitors browsing the grounds throughout the fair.", "rw": "Andikisha ubucuruzi bwawe, utangaze ibicuruzwa n'ibiciro byihariye, umenyekane ku bashyitsi mu gihe cyose cy'imurikagurisha.", "fr": "Inscrivez votre entreprise, publiez produits et offres, et faites-vous découvrir par les visiteurs pendant toute la foire."},
	"reg.review":          {"en": "Listings are reviewed by the organisers before going public.", "rw": "Ibyatanzwe bisuzumwa n'abateguye mbere yo kugaragara ku rubuga.", "fr": "Les inscriptions sont vérifiées par les organisateurs avant publication."},
	"reg.kicker":          {"en": "Register", "rw": "Iyandikishe", "fr": "Inscription"},
	"reg.h":               {"en": "Create your account", "rw": "Fungura konti yawe", "fr": "Créez votre compte"},
	"reg.sub":             {"en": "For businesses exhibiting at the fair.", "rw": "Ku bucuruzi bumurika mu imurikagurisha.", "fr": "Pour les entreprises exposant à la foire."},
	"reg.claiming":        {"en": "You're claiming plot", "rw": "Urimo usaba sitandi", "fr": "Vous réservez le stand"},
	"reg.claim_note":      {"en": "It's held for you the moment you register — an organiser confirms it shortly after.", "rw": "Ifatirwa wowe ako kanya wiyandikishije — umutegura arayemeza nyuma gato.", "fr": "Il vous est réservé dès votre inscription — un organisateur le confirme peu après."},
	"reg.expo":            {"en": "Which fair are you exhibiting at?", "rw": "Ni irihe murikagurisha umurikamo?", "fr": "À quelle foire exposez-vous ?"},
	"reg.business":        {"en": "Business name", "rw": "Izina ry'ubucuruzi", "fr": "Nom de l'entreprise"},
	"reg.business_ph":     {"en": "e.g. Question Coffee", "rw": "urugero: Question Coffee", "fr": "ex. Question Coffee"},
	"reg.contact":         {"en": "Contact person name", "rw": "Amazina y'uhagarariye ikigo", "fr": "Nom de la personne de contact"},
	"reg.contact_ph":      {"en": "Full name", "rw": "Amazina yose", "fr": "Nom complet"},
	"reg.contact_role":    {"en": "Contact person role in company", "rw": "Inshingano ze mu kigo", "fr": "Fonction dans l'entreprise"},
	"reg.contact_role_ph": {"en": "e.g. Sales Manager", "rw": "Urugero: Ushinzwe ubucuruzi", "fr": "Ex. Responsable commercial"},
	"reg.password":        {"en": "Set a password", "rw": "Shyiraho ijambo ry'ibanga", "fr": "Définissez un mot de passe"},
	"reg.password_ph":     {"en": "At least 8 characters, with letters and numbers", "rw": "Byibuze inyuguti 8, harimo inyuguti n'imibare", "fr": "Au moins 8 caractères, avec lettres et nombres"},
	"reg.submit":          {"en": "Create account", "rw": "Fungura konti", "fr": "Créer le compte"},
	"reg.have":            {"en": "Already have an account?", "rw": "Usanzwe ufite konti?", "fr": "Vous avez déjà un compte ?"},
	"reg.signin":          {"en": "Sign in →", "rw": "Injira →", "fr": "Se connecter →"},
	"reg.phone":           {"en": "Phone number", "rw": "Nimero ya telefoni", "fr": "Numéro de téléphone"},
	"reg.phone_ph":        {"en": "e.g. 078x xxx xxx", "rw": "urugero: 078x xxx xxx", "fr": "ex. 078x xxx xxx"},
	"reg.sec1":            {"en": "Your business", "rw": "Ubucuruzi bwawe", "fr": "Votre entreprise"},
	"reg.sec2":            {"en": "Contact details", "rw": "Uko twakugeraho", "fr": "Coordonnées"},
	"reg.sec3":            {"en": "Account security", "rw": "Umutekano wa konti", "fr": "Sécurité du compte"},
	"reg.takes":           {"en": "Takes about 2 minutes", "rw": "Bifata nk'iminota 2", "fr": "Environ 2 minutes"},
	"reg.included_h":      {"en": "What you get", "rw": "Ibyo ubona", "fr": "Ce que vous obtenez"},
	"reg.otp_note":        {"en": "Add an email and we'll send a 6-digit code to verify your account. With a phone number only, you go straight to your account.", "rw": "Utanze imeyili tuzakoherereza kode y'imibare 6 yo kwemeza konti yawe. Utanze nimero ya telefoni gusa, uhita winjira muri konti yawe.", "fr": "Avec un e-mail, nous envoyons un code à 6 chiffres pour vérifier votre compte. Avec un numéro de téléphone seul, vous accédez directement à votre compte."},
	"reg.optional":        {"en": "optional", "rw": "si itegeko", "fr": "facultatif"},
	"reg.country":         {"en": "Country", "rw": "Igihugu", "fr": "Pays"},
	"reg.pw_show":         {"en": "Show password", "rw": "Erekana ijambo ry'ibanga", "fr": "Afficher le mot de passe"},

	// ---- OTP verification ----
	"otp.kicker":      {"en": "Verification", "rw": "Kwemeza", "fr": "Vérification"},
	"otp.h":           {"en": "Enter your code", "rw": "Andika kode yawe", "fr": "Saisissez votre code"},
	"otp.sub":         {"en": "We sent a 6-digit code to", "rw": "Twohereje kode y'imibare 6 kuri", "fr": "Nous avons envoyé un code à 6 chiffres à"},
	"otp.sub_generic": {"en": "We sent you a 6-digit code.", "rw": "Twaguhaye kode y'imibare 6.", "fr": "Nous vous avons envoyé un code à 6 chiffres."},
	"otp.code":        {"en": "Verification code", "rw": "Kode yo kwemeza", "fr": "Code de vérification"},
	"otp.submit":      {"en": "Verify & continue", "rw": "Emeza ukomeze", "fr": "Vérifier et continuer"},
	"otp.resend":      {"en": "Resend code", "rw": "Ongera unyohereze kode", "fr": "Renvoyer le code"},
	"otp.expires":     {"en": "The code expires after 10 minutes.", "rw": "Kode irangira nyuma y'iminota 10.", "fr": "Le code expire après 10 minutes."},

	// ---- stands directory ----
	"stands.kicker":  {"en": "Directory", "rw": "Urutonde", "fr": "Annuaire"},
	"stands.h":       {"en": "Stands", "rw": "Sitandi", "fr": "Stands"},
	"stands.sub":     {"en": "Search by brand, product or stand code. Results update as you type.", "rw": "Shakisha ukoresheje izina, igicuruzwa cyangwa kode ya sitandi. Ibisubizo bihita bihinduka uko wandika.", "fr": "Recherchez par marque, produit ou code de stand. Les résultats se mettent à jour pendant la saisie."},
	"stands.ph":      {"en": "Search stands, brands, products…", "rw": "Shakisha sitandi, ibirango, ibicuruzwa…", "fr": "Rechercher stands, marques, produits…"},
	"stands.allcats": {"en": "All categories", "rw": "Ibyiciro byose", "fr": "Toutes les catégories"},
	"stands.go":      {"en": "Search", "rw": "Shakisha", "fr": "Rechercher"},
	"sr.showing":     {"en": "Showing", "rw": "Herekanwa", "fr": "Affichage de"},
	"sr.of":          {"en": "of", "rw": "kuri", "fr": "sur"},
	"sr.stands":      {"en": "approved stands", "rw": "sitandi zemejwe", "fr": "stands approuvés"},
	"sr.none":        {"en": "No stands match", "rw": "Nta sitandi ihuye na", "fr": "Aucun stand ne correspond à"},
	"sr.try":         {"en": "Try a broader search, or clear the category filter.", "rw": "Gerageza gushakisha muri rusange, cyangwa ukureho akayunguruzo k'icyiciro.", "fr": "Essayez une recherche plus large ou retirez le filtre de catégorie."},
	"sr.reset":       {"en": "Reset filters →", "rw": "Kuraho utuyunguruzo →", "fr": "Réinitialiser les filtres →"},
	"pg.prev":        {"en": "← Prev", "rw": "← Inyuma", "fr": "← Précédent"},
	"pg.next":        {"en": "Next →", "rw": "Komeza →", "fr": "Suivant →"},

	// ---- sponsors page ----
	"sp.kicker":             {"en": "Partners", "rw": "Abafatanyabikorwa", "fr": "Partenaires"},
	"sp.h":                  {"en": "This year's sponsors", "rw": "Abaterankunga b'uyu mwaka", "fr": "Les sponsors de cette année"},
	"sp.sub":                {"en": "The organisations backing this year's fair — open a card to visit their stand.", "rw": "Imiryango itera inkunga imurikagurisha ry'uyu mwaka — kanda ku ikarita usure sitandi yabo.", "fr": "Les organisations qui soutiennent la foire cette année — ouvrez une carte pour visiter leur stand."},
	"sp.none":               {"en": "No sponsors published yet", "rw": "Nta baterankunga baratangazwa", "fr": "Aucun sponsor publié pour le moment"},
	"sp.none_sub":           {"en": "Sponsors appear here once organisers approve them.", "rw": "Abaterankunga bazagaragara hano abateguye nibabemeza.", "fr": "Les sponsors apparaîtront ici une fois approuvés par les organisateurs."},
	"sp.title":              {"en": "Sponsors", "rw": "Abaterankunga", "fr": "Sponsors"},
	"sp.website":            {"en": "Website →", "rw": "Urubuga →", "fr": "Site web →"},
	"sp.tier_title":         {"en": "Title sponsor", "rw": "Umuterankunga mukuru", "fr": "Sponsor titre"},
	"sp.tier_platinum":      {"en": "Platinum", "rw": "Platinum", "fr": "Platine"},
	"sp.tier_gold":          {"en": "Gold", "rw": "Zahabu", "fr": "Or"},
	"sp.tier_silver":        {"en": "Silver", "rw": "Ifeza", "fr": "Argent"},
	"sp.tier_partner":       {"en": "Partners", "rw": "Abafatanyabikorwa", "fr": "Partenaires"},
	"sp.tier_institutional": {"en": "Institutional partners", "rw": "Inzego zifatanyije n'imurikagurisha", "fr": "Partenaires institutionnels"},

	// ---- promoted stands ----
	"promo.badge": {"en": "Promoted", "rw": "Kwamamazwa", "fr": "Sponsorisé"},
	"promo.h":     {"en": "Promoted stands", "rw": "Sitandi zamamazwa", "fr": "Stands mis en avant"},
	"promo.sub":   {"en": "Exhibitors boosting their visibility this week.", "rw": "Abamurikabikorwa biyamamaza muri iki cyumweru.", "fr": "Exposants qui renforcent leur visibilité cette semaine."},

	// ---- programme / events ----
	"ev.title":              {"en": "Programme", "rw": "Gahunda", "fr": "Programme"},
	"ev.kicker":             {"en": "What's on", "rw": "Ibiteganyijwe", "fr": "Au programme"},
	"ev.h":                  {"en": "Fair programme", "rw": "Gahunda y'imurikagurisha", "fr": "Programme de la foire"},
	"ev.sub":                {"en": "Forums, product launches, workshops and B2B sessions throughout the fair.", "rw": "Inama, kumurika ibicuruzwa, amahugurwa n'amahuriro y'ubucuruzi mu gihe cyose cy'imurikagurisha.", "fr": "Forums, lancements de produits, ateliers et sessions B2B pendant toute la foire."},
	"ev.none":               {"en": "The programme is being finalised", "rw": "Gahunda iri gusozwa", "fr": "Le programme est en cours de finalisation"},
	"ev.none_sub":           {"en": "Sessions appear here as organisers publish them.", "rw": "Gahunda zizagaragara hano abateguye nibazitangaza.", "fr": "Les sessions apparaîtront ici dès leur publication."},
	"ev.sessions":           {"en": "sessions", "rw": "gahunda", "fr": "sessions"},
	"ev.when":               {"en": "When", "rw": "Igihe", "fr": "Quand"},
	"ev.venue":              {"en": "Venue", "rw": "Aho bizabera", "fr": "Lieu"},
	"ev.capacity":           {"en": "Capacity", "rw": "Umubare w'imyanya", "fr": "Capacité"},
	"ev.seats":              {"en": "seats", "rw": "imyanya", "fr": "places"},
	"ev.unlimited":          {"en": "Open entry — no registration cap", "rw": "Bifunguriwe bose — nta mubare ugarukira", "fr": "Entrée libre — sans limite d'inscription"},
	"ev.spots_left":         {"en": "spots left", "rw": "imyanya isigaye", "fr": "places restantes"},
	"ev.registered":         {"en": "registered", "rw": "banditswe", "fr": "inscrits"},
	"ev.full":               {"en": "Fully booked", "rw": "Imyanya yarangiye", "fr": "Complet"},
	"ev.past":               {"en": "This session has ended.", "rw": "Iyi gahunda yarangiye.", "fr": "Cette session est terminée."},
	"ev.free":               {"en": "Free with fair entry", "rw": "Ni ubuntu ku bafite itike y'imurikagurisha", "fr": "Gratuit avec l'entrée à la foire"},
	"ev.fee":                {"en": "Entry fee", "rw": "Amafaranga yo kwinjira", "fr": "Frais d'entrée"},
	"ev.register":           {"en": "Reserve a seat", "rw": "Fata umwanya", "fr": "Réserver une place"},
	"ev.details":            {"en": "Details →", "rw": "Ibisobanuro →", "fr": "Détails →"},
	"ev.back":               {"en": "← All sessions", "rw": "← Gahunda zose", "fr": "← Toutes les sessions"},
	"ev.form_name":          {"en": "Your name", "rw": "Amazina yawe", "fr": "Votre nom"},
	"ev.form_email":         {"en": "Email", "rw": "Imeyili", "fr": "E-mail"},
	"ev.flash_ok":           {"en": "You're registered — see you there!", "rw": "Wanditswe — tuzakubona!", "fr": "Inscription confirmée — à bientôt !"},
	"ev.flash_full":         {"en": "Sorry, this session is fully booked.", "rw": "Twihanganishije, imyanya yarangiye.", "fr": "Désolé, cette session est complète."},
	"ev.flash_dup":          {"en": "This email is already registered for this session.", "rw": "Iyi imeyili yamaze kwandikishwa kuri iyi gahunda.", "fr": "Cet e-mail est déjà inscrit à cette session."},
	"ev.flash_invalid":      {"en": "Please give your name and a valid email.", "rw": "Andika amazina yawe n'imeyili nyayo.", "fr": "Veuillez indiquer votre nom et un e-mail valide."},
	"ev.aud_all":            {"en": "Open to everyone", "rw": "Abantu bose", "fr": "Ouvert à tous"},
	"ev.aud_trade":          {"en": "Trade & business", "rw": "Abikorera n'abacuruzi", "fr": "Professionnels"},
	"ev.aud_vip":            {"en": "By invitation", "rw": "Abatumiwe", "fr": "Sur invitation"},
	"ev.aud_youth":          {"en": "Youth", "rw": "Urubyiruko", "fr": "Jeunesse"},
	"ev.kind_ceremony":      {"en": "Ceremony", "rw": "Umuhango", "fr": "Cérémonie"},
	"ev.kind_forum":         {"en": "Forum", "rw": "Inama", "fr": "Forum"},
	"ev.kind_workshop":      {"en": "Workshop", "rw": "Amahugurwa", "fr": "Atelier"},
	"ev.kind_launch":        {"en": "Launch", "rw": "Kumurika", "fr": "Lancement"},
	"ev.kind_b2b":           {"en": "B2B", "rw": "B2B", "fr": "B2B"},
	"ev.kind_entertainment": {"en": "Entertainment", "rw": "Imyidagaduro", "fr": "Divertissement"},

	// ---- live page ----
	"live.kicker":   {"en": "Programme", "rw": "Gahunda", "fr": "Programme"},
	"live.h":        {"en": "Happening now", "rw": "Ibiri kuba", "fr": "En ce moment"},
	"live.sub":      {"en": "What visitors across the Expo grounds are looking at — updated live from the last 24 hours.", "rw": "Ibyo abashyitsi bareba mu kibuga cy'imurikagurisha — bivugururwa ako kanya mu masaha 24 ashize.", "fr": "Ce que regardent les visiteurs sur le site — mis à jour en direct sur les dernières 24 heures."},
	"lb.visitors":   {"en": "Visitors (24h)", "rw": "Abashyitsi (24h)", "fr": "Visiteurs (24h)"},
	"lb.sessions":   {"en": "unique sessions", "rw": "abantu batandukanye", "fr": "sessions uniques"},
	"lb.standviews": {"en": "Stand views (24h)", "rw": "Sitandi zarebwe (24h)", "fr": "Vues de stands (24h)"},
	"lb.opened":     {"en": "storefronts opened", "rw": "izafunguwe", "fr": "vitrines ouvertes"},
	"lb.directions": {"en": "Directions asked", "rw": "Inzira zabajijwe", "fr": "Itinéraires demandés"},
	"lb.wayfinding": {"en": "wayfinding requests", "rw": "ubusabe bw'inzira", "fr": "demandes d'itinéraire"},
	"lb.searches":   {"en": "Searches", "rw": "Ibyashakishijwe", "fr": "Recherches"},
	"lb.queries":    {"en": "directory queries", "rw": "mu rutonde", "fr": "requêtes d'annuaire"},
	"lb.trending":   {"en": "Trending stands right now", "rw": "Sitandi zikunzwe ubu", "fr": "Stands en vogue en ce moment"},
	"lb.refresh":    {"en": "auto-refreshes", "rw": "bivugururwa byikora", "fr": "actualisation auto"},
	"lb.stand":      {"en": "Stand", "rw": "Sitandi", "fr": "Stand"},
	"lb.views":      {"en": "Views", "rw": "Inshuro", "fr": "Vues"},
	"lb.visitors2":  {"en": "Visitors", "rw": "Abashyitsi", "fr": "Visiteurs"},
	"lb.quiet":      {"en": "Quiet for now", "rw": "Hataraba ibikorwa", "fr": "Calme pour l'instant"},
	"lb.quiet_sub":  {"en": "Trending stands appear here as visitors browse the grounds.", "rw": "Sitandi zikunzwe zizagaragara hano uko abashyitsi bagenda basura.", "fr": "Les stands en vogue apparaîtront ici au fil des visites."},

	// ---- storefront ----
	"sf.all":      {"en": "← All stands", "rw": "← Sitandi zose", "fr": "← Tous les stands"},
	"sf.zone":     {"en": "Zone", "rw": "Agace", "fr": "Zone"},
	"sf.stand":    {"en": "Stand", "rw": "Sitandi", "fr": "Stand"},
	"sf.phone":    {"en": "Phone", "rw": "Telefoni", "fr": "Téléphone"},
	"sf.hours":    {"en": "Hours", "rw": "Amasaha", "fr": "Horaires"},
	"sf.website":  {"en": "Website", "rw": "Urubuga", "fr": "Site web"},
	"sf.offers":   {"en": "Expo offers", "rw": "Ibiciro byihariye by'imurikagurisha", "fr": "Offres de la foire"},
	"sf.products": {"en": "Products", "rw": "Ibicuruzwa", "fr": "Produits"},
	"sf.gallery":  {"en": "Gallery", "rw": "Amafoto", "fr": "Galerie"},
	"sf.follow":   {"en": "Follow us", "rw": "Dukurikire", "fr": "Suivez-nous"},
	"sf.tbd":      {"en": "Stand coming soon", "rw": "Sitandi iraza vuba", "fr": "Stand bientôt annoncé"},
	"sf.on_map":   {"en": "View on map", "rw": "Reba ku ikarita", "fr": "Voir sur le plan"},
	"card.view":   {"en": "View stand →", "rw": "Reba sitandi →", "fr": "Voir le stand →"},

	// ---- floor map ----
	"map.title":          {"en": "Floor map", "rw": "Ikarita y'ikibuga", "fr": "Plan du site"},
	"map.sub":            {"en": "Find any stand, zoom in, and tap a booth to see who's there.", "rw": "Shakisha sitandi iyo ari yo yose, wegereze, ukande kuri sitandi urebe uwariho.", "fr": "Trouvez chaque stand, zoomez et touchez un stand pour voir qui s'y trouve."},
	"map.search_ph":      {"en": "Search exhibitor or booth code…", "rw": "Shakisha umumurikabikorwa cyangwa kode ya sitandi…", "fr": "Chercher un exposant ou un code de stand…"},
	"map.results":        {"en": "stands match", "rw": "sitandi zibonetse", "fr": "stands trouvés"},
	"map.no_results":     {"en": "No stand matches", "rw": "Nta sitandi ibonetse", "fr": "Aucun stand trouvé"},
	"map.all_zones":      {"en": "All zones", "rw": "Uduce twose", "fr": "Toutes les zones"},
	"map.occupied":       {"en": "Exhibitor", "rw": "Umumurikabikorwa", "fr": "Exposant"},
	"map.available":      {"en": "Free", "rw": "Irahari", "fr": "Libre"},
	"map.reserved":       {"en": "Reserved", "rw": "Yafashwe", "fr": "Réservé"},
	"map.hint_title":     {"en": "Tap a booth", "rw": "Kanda kuri sitandi", "fr": "Touchez un stand"},
	"map.hint_body":      {"en": "Its exhibitor, size, and zone appear here. Pinch or scroll to zoom.", "rw": "Umumurikabikorwa wayo, ingano n'agace bizagaragara hano. Fyonda cyangwa uzunguze urebe hafi.", "fr": "L'exposant, la taille et la zone s'affichent ici. Pincez ou faites défiler pour zoomer."},
	"map.free_title":     {"en": "This stand is free", "rw": "Iyi sitandi irahari", "fr": "Ce stand est libre"},
	"map.free_body":      {"en": "Exhibiting at the fair? Book your stand today.", "rw": "Urashaka kumurika? Fata sitandi yawe uyu munsi.", "fr": "Vous exposez à la foire ? Réservez votre stand dès aujourd'hui."},
	"map.claim":          {"en": "Claim this plot", "rw": "Saba iyi sitandi", "fr": "Réserver ce stand"},
	"map.reserved_title": {"en": "Reserved", "rw": "Yarafashwe", "fr": "Réservé"},
	"map.reserved_body":  {"en": "This stand is being finalised. The exhibitor appears here soon.", "rw": "Iyi sitandi iri gusozwa. Umumurikabikorwa azagaragara hano vuba.", "fr": "Ce stand est en cours d'attribution. L'exposant apparaîtra ici bientôt."},
	"map.visit":          {"en": "Visit stand →", "rw": "Sura sitandi →", "fr": "Voir le stand →"},
	"map.size":           {"en": "Size", "rw": "Ingano", "fr": "Taille"},
	"map.legend_hint":    {"en": "Scroll or pinch to zoom · drag to pan · tap a booth for details.", "rw": "Zunguza cyangwa ufyonde wegereze · kurura wimuke · kanda kuri sitandi urebe ibisobanuro.", "fr": "Défilez ou pincez pour zoomer · glissez pour déplacer · touchez un stand pour les détails."},
	"map.stat":           {"en": "stands on the grounds", "rw": "sitandi mu kibuga", "fr": "stands sur le site"},
	"map.stat_taken":     {"en": "taken", "rw": "zafashwe", "fr": "occupés"},

	// ---- console: page titles (keys match what handlers pass) ----
	"My stand":       {"en": "My stand", "rw": "Sitandi yanjye", "fr": "Mon stand"},
	"Profile":        {"en": "Profile", "rw": "Umwirondoro", "fr": "Profil"},
	"Products":       {"en": "Products", "rw": "Ibicuruzwa", "fr": "Produits"},
	"Offers":         {"en": "Offers", "rw": "Promosiyo", "fr": "Offres"},
	"Analytics":      {"en": "Analytics", "rw": "Imibare", "fr": "Statistiques"},
	"Account":        {"en": "Account", "rw": "Konti", "fr": "Compte"},
	"Delete account": {"en": "Delete account", "rw": "Siba konti", "fr": "Supprimer le compte"},

	// ---- console: chrome & nav ----
	"app.console":    {"en": "Trade fair console", "rw": "Ubuyobozi bw'imurikagurisha", "fr": "Console de la foire"},
	"app.signedin":   {"en": "Signed in as", "rw": "Winjiye nka", "fr": "Connecté en tant que"},
	"app.signout":    {"en": "Sign out", "rw": "Sohoka", "fr": "Se déconnecter"},
	"app.sec_public": {"en": "Public site", "rw": "Urubuga rusange", "fr": "Site public"},
	"app.sec_org":    {"en": "Organiser", "rw": "Umuteguzi", "fr": "Organisateur"},
	"nav.dashboard":  {"en": "Dashboard", "rw": "Incamake", "fr": "Tableau de bord"},
	"nav.profile":    {"en": "Profile", "rw": "Umwirondoro", "fr": "Profil"},
	"nav.products":   {"en": "Products", "rw": "Ibicuruzwa", "fr": "Produits"},
	"nav.offers":     {"en": "Offers", "rw": "Promosiyo", "fr": "Offres"},
	"nav.analytics":  {"en": "Analytics", "rw": "Imibare", "fr": "Statistiques"},
	"nav.account":    {"en": "Account", "rw": "Konti", "fr": "Compte"},
	"nav.directory":  {"en": "Directory", "rw": "Urutonde", "fr": "Annuaire"},
	"nav.programme":  {"en": "Programme", "rw": "Gahunda", "fr": "Programme"},
	"nav.overview":   {"en": "Overview", "rw": "Incamake", "fr": "Vue d'ensemble"},
	"nav.booths":     {"en": "Booths", "rw": "Sitandi", "fr": "Stands"},
	"nav.floorplan":  {"en": "Floor plan", "rw": "Igishushanyo cy'ikibuga", "fr": "Plan du site"},
	"nav.planeditor": {"en": "Plan editor", "rw": "Guhindura igishushanyo", "fr": "Éditeur du plan"},
	"nav.payments":   {"en": "Payments", "rw": "Ubwishyu", "fr": "Paiements"},
	"nav.payment":    {"en": "Payment", "rw": "Kwishyura", "fr": "Paiement"},
	"nav.qr":         {"en": "My QR code", "rw": "QR code yanjye", "fr": "Mon code QR"},
	"nav.leads":      {"en": "Leads", "rw": "Abashyitsi banyandikishije", "fr": "Contacts recueillis"},

	// ---- console: business-card QR ----
	"qr.kicker":   {"en": "Share your business card", "rw": "Sangiza ikarita yawe y'ubucuruzi", "fr": "Partagez votre carte de visite"},
	"qr.sub":      {"en": "Anyone who scans this opens your digital business card — one screen with your logo, contacts and a save-to-phone button.", "rw": "Uwese usikana iyi QR afungura ikarita yawe y'ubucuruzi ya digitale — paji imwe irimo ikirango, aderesi zawe na buto yo kubika kuri telefoni.", "fr": "Quiconque scanne ce code ouvre votre carte de visite numérique — un seul écran avec votre logo, vos contacts et un bouton d'enregistrement."},
	"qr.stand":    {"en": "Stand", "rw": "Sitandi", "fr": "Stand"},
	"qr.copy":     {"en": "Copy link", "rw": "Koporora umurongo", "fr": "Copier le lien"},
	"qr.copied":   {"en": "Copied!", "rw": "Byakoporowe!", "fr": "Copié !"},
	"qr.print":    {"en": "Print sign", "rw": "Sohora icyapa", "fr": "Imprimer l'affiche"},
	"qr.hint":     {"en": "Print it for your stand, add it to flyers, or share the link on WhatsApp and social media.", "rw": "Yisohorere kuri sitandi yawe, uyishyire ku mafiliyeri, cyangwa usangize umurongo kuri WhatsApp n'imbuga nkoranyambaga.", "fr": "Imprimez-le pour votre stand, ajoutez-le à vos flyers ou partagez le lien sur WhatsApp et les réseaux sociaux."},
	"qr.none":     {"en": "No stand assigned yet", "rw": "Nta sitandi urahabwa", "fr": "Aucun stand attribué pour l'instant"},
	"qr.none_sub": {"en": "Your QR code appears here as soon as the organisers assign you a stand.", "rw": "QR code yawe izagaragara hano ako kanya abateguye bakugeneye sitandi.", "fr": "Votre code QR apparaîtra ici dès que les organisateurs vous auront attribué un stand."},

	// ---- public: digital business card ----
	"card.save":             {"en": "Save contact", "rw": "Bika aderesi", "fr": "Enregistrer le contact"},
	"card.call":             {"en": "Call", "rw": "Hamagara", "fr": "Appeler"},
	"card.email":            {"en": "Email", "rw": "Imeyili", "fr": "E-mail"},
	"card.website":          {"en": "Website", "rw": "Urubuga", "fr": "Site web"},
	"card.location":         {"en": "Location", "rw": "Aho uherereye", "fr": "Localisation"},
	"card.language":         {"en": "Choose language", "rw": "Hitamo ururimi", "fr": "Choisir la langue"},
	"card.share":            {"en": "Share", "rw": "Sangiza", "fr": "Partager"},
	"card.share_yours":      {"en": "Share yours", "rw": "Sangiza ibyawe", "fr": "Partager les vôtres"},
	"card.share_yours_sub":  {"en": "Send your contact details to this business", "rw": "Ohereza aderesi zawe kuri ubu bucuruzi", "fr": "Envoyez vos coordonnées à cette entreprise"},
	"card.your_details":     {"en": "Share your details", "rw": "Sangiza aderesi zawe", "fr": "Partagez vos coordonnées"},
	"card.your_name":        {"en": "Your name", "rw": "Izina ryawe", "fr": "Votre nom"},
	"card.your_phone":       {"en": "Your phone", "rw": "Telefoni yawe", "fr": "Votre téléphone"},
	"card.your_email":       {"en": "Your email", "rw": "Imeyili yawe", "fr": "Votre e-mail"},
	"card.your_note":        {"en": "Your message", "rw": "Ubutumwa bwawe", "fr": "Votre message"},
	"card.intent_question":  {"en": "What would you like next?", "rw": "Ni iki wifuza ko gikurikiraho?", "fr": "Quelle suite souhaitez-vous ?"},
	"card.intent_required":  {"en": "Choose what you would like us to do.", "rw": "Hitamo icyo wifuza ko dukora.", "fr": "Choisissez l'action souhaitée."},
	"card.other_required":   {"en": "Write your message for the Other option.", "rw": "Andika ubutumwa bwawe ku mahitamo y'Ikindi.", "fr": "Écrivez votre message pour l'option Autre."},
	"card.send_details":     {"en": "Send my details", "rw": "Ohereza aderesi zanjye", "fr": "Envoyer mes coordonnées"},
	"card.details_sent":     {"en": "Your details were shared!", "rw": "Aderesi zawe zoherejwe!", "fr": "Vos coordonnées ont été envoyées !"},
	"card.contact_required": {"en": "Add a phone number or email.", "rw": "Shyiramo telefoni cyangwa imeyili.", "fr": "Ajoutez un téléphone ou un e-mail."},
	"card.send_failed":      {"en": "Could not send. Please try again.", "rw": "Ntibyoherejwe. Ongera ugerageze.", "fr": "Échec de l'envoi. Réessayez."},
	"card.copied":           {"en": "Link copied!", "rw": "Umurongo wakoporowe!", "fr": "Lien copié !"},
	"card.qr":               {"en": "QR", "rw": "QR", "fr": "QR"},
	"card.scan":             {"en": "Scan to connect", "rw": "Sikana kode uhuze", "fr": "Scannez pour vous connecter"},
	"card.tapback":          {"en": "Tap to flip back", "rw": "Kanda usubire inyuma", "fr": "Touchez pour retourner"},
	"card.more":             {"en": "Read more", "rw": "Soma byinshi", "fr": "Lire plus"},
	"card.less":             {"en": "Show less", "rw": "Hisha", "fr": "Réduire"},
	"card.copy":             {"en": "Copy link", "rw": "Koporora umurongo", "fr": "Copier le lien"},
	"card.send_to":          {"en": "Share this card", "rw": "Sangiza iyi karita", "fr": "Partager cette carte"},
	"intent.call":           {"en": "Call me", "rw": "Mumpamagare", "fr": "Appelez-moi"},
	"intent.appointment":    {"en": "Book an appointment", "rw": "Dufate gahunda", "fr": "Prendre rendez-vous"},
	"intent.quote":          {"en": "Send me a quotation", "rw": "Mwohereze igiciro", "fr": "Envoyez-moi un devis"},
	"intent.catalogue":      {"en": "Send me your catalogue", "rw": "Mwohereze katalogi", "fr": "Envoyez-moi votre catalogue"},
	"intent.buy":            {"en": "I want to buy", "rw": "Ndashaka kugura", "fr": "Je souhaite acheter"},
	"intent.partnership":    {"en": "Discuss a partnership", "rw": "Tuganire ku bufatanye", "fr": "Discuter d'un partenariat"},
	"intent.other":          {"en": "Other", "rw": "Ikindi", "fr": "Autre"},

	// ---- console: leads ----
	"ld.kicker":      {"en": "Visitor contacts", "rw": "Aderesi z'abashyitsi", "fr": "Contacts visiteurs"},
	"ld.sub":         {"en": "People who shared their contact details and what they want from your business card.", "rw": "Abantu basangije aderesi zabo n'icyo bifuza bakoresheje ikarita yawe y'ubucuruzi.", "fr": "Les personnes ayant partagé leurs coordonnées et leur demande depuis votre carte de visite."},
	"ld.name":        {"en": "Name", "rw": "Izina", "fr": "Nom"},
	"ld.phone":       {"en": "Phone", "rw": "Telefoni", "fr": "Téléphone"},
	"ld.email":       {"en": "Email", "rw": "Imeyili", "fr": "E-mail"},
	"ld.note":        {"en": "Note", "rw": "Ubutumwa", "fr": "Message"},
	"ld.intent":      {"en": "Requested action", "rw": "Icyo yasabye", "fr": "Action demandée"},
	"ld.all_intents": {"en": "All requests", "rw": "Ibyasabwe byose", "fr": "Toutes les demandes"},
	"ld.filter":      {"en": "Filter by request", "rw": "Shungura ku cyasabwe", "fr": "Filtrer par demande"},
	"ld.sort":        {"en": "Sort", "rw": "Tondeka", "fr": "Trier"},
	"ld.newest":      {"en": "Newest first", "rw": "Ibishya mbere", "fr": "Plus récentes"},
	"ld.oldest":      {"en": "Oldest first", "rw": "Ibya kera mbere", "fr": "Plus anciennes"},
	"ld.by_intent":   {"en": "Group by request", "rw": "Tondeka ku cyasabwe", "fr": "Grouper par demande"},
	"ld.apply":       {"en": "Apply", "rw": "Emeza", "fr": "Appliquer"},
	"ld.showing":     {"en": "Showing", "rw": "Haragaragara", "fr": "Affichage"},
	"ld.of":          {"en": "of", "rw": "kuri", "fr": "sur"},
	"ld.when":        {"en": "When", "rw": "Igihe", "fr": "Date"},
	"ld.none":        {"en": "No leads yet", "rw": "Nta mushyitsi urakwandikira", "fr": "Aucun contact pour l'instant"},
	"ld.none_filter": {"en": "No leads match this filter", "rw": "Nta bakiriya bahuye n'iri shungura", "fr": "Aucun prospect ne correspond à ce filtre"},
	"ld.clear":       {"en": "Clear filters", "rw": "Kuraho amashungura", "fr": "Effacer les filtres"},
	"ld.none_sub":    {"en": "Share your QR code — visitors can leave you their name, phone and email in one tap.", "rw": "Sangiza QR code yawe — abashyitsi bashobora kugusigira izina, telefoni n'imeyili mu ikanda rimwe.", "fr": "Partagez votre code QR — les visiteurs peuvent vous laisser leur nom, téléphone et e-mail en un geste."},

	// ---- console: payments ----
	"pay.eyebrow":        {"en": "Digital catalogue", "rw": "Katalogi ya digitale", "fr": "Catalogue numérique"},
	"pay.h":              {"en": "Activate your listing", "rw": "Emeza urutonde rwawe", "fr": "Activez votre inscription"},
	"pay.sub":            {"en": "One payment publishes your storefront, product catalogue and map location for the whole fair.", "rw": "Ubwishyu bumwe butangaza iduka ryawe, katalogi y'ibicuruzwa n'aho uherereye ku ikarita mu gihe cyose cy'imurikagurisha.", "fr": "Un seul paiement publie votre vitrine, votre catalogue produits et votre emplacement pour toute la foire."},
	"pay.fee_label":      {"en": "Total due", "rw": "Igiteranyo", "fr": "Total à payer"},
	"pay.fee_hint":       {"en": "Covers your digital catalogue & expo-navigation listing until the next edition", "rw": "Ikubiyemo katalogi ya digitale no kuyobora mu murikagurisha kugeza ku rikurikira", "fr": "Comprend votre catalogue numérique et votre présence sur la navigation de l'expo jusqu'à la prochaine édition"},
	"pay.method":         {"en": "How would you like to pay?", "rw": "Wifuza kwishyura ute?", "fr": "Comment souhaitez-vous payer ?"},
	"pay.momo":           {"en": "MTN Mobile Money", "rw": "MTN Mobile Money", "fr": "MTN Mobile Money"},
	"pay.momo_d":         {"en": "Instant prompt on your phone", "rw": "Ubutumwa bwo kwemeza buhita buza kuri telefoni yawe", "fr": "Confirmation instantanée sur votre téléphone"},
	"pay.cc":             {"en": "Bank card", "rw": "Ikarita ya banki", "fr": "Carte bancaire"},
	"pay.cc_d":           {"en": "Visa or Mastercard via a secure page", "rw": "Visa cyangwa Mastercard binyuze ku rubuga rwizewe", "fr": "Visa ou Mastercard via une page sécurisée"},
	"pay.phone":          {"en": "Mobile Money number", "rw": "Numero ya Mobile Money", "fr": "Numéro Mobile Money"},
	"pay.phone_help":     {"en": "e.g. 078 830 2208", "rw": "urugero: 078 830 2208", "fr": "ex. 078 830 2208"},
	"pay.submit":         {"en": "Pay RWF", "rw": "Ishyura RWF", "fr": "Payer RWF"},
	"pay.waiting_h":      {"en": "Confirm on your phone", "rw": "Emeza kuri telefoni yawe", "fr": "Confirmez sur votre téléphone"},
	"pay.waiting_sub":    {"en": "Dial the code below to approve the pending payment — this page updates automatically.", "rw": "Kanda kode iri hano hepfo wemeze ubwishyu butegereje — iyi paji yivugurura yonyine.", "fr": "Composez le code ci-dessous pour approuver le paiement — cette page se met à jour automatiquement."},
	"pay.try_again":      {"en": "Didn't get the prompt? Start a new payment", "rw": "Ntabwo wabonye ubutumwa? Tangira ubwishyu bushya", "fr": "Pas de notification ? Recommencer le paiement"},
	"pay.success_h":      {"en": "Payment received — murakoze!", "rw": "Ubwishyu bwakiriwe — murakoze!", "fr": "Paiement reçu — merci !"},
	"pay.success_sub":    {"en": "Your listing is now active — your storefront, catalogue and map location are live for visitors. A record of this payment is kept on your account.", "rw": "Urutonde rwawe rukora nonaha — iduka ryawe, katalogi n'aho uherereye ku ikarita bimaze kugaragara ku bashyitsi. Inyandiko y'ubu bwishyu ibitswe kuri konti yawe.", "fr": "Votre inscription est maintenant active — votre vitrine, votre catalogue et votre emplacement sont visibles par les visiteurs. Une trace de ce paiement est conservée sur votre compte."},
	"pay.failed_h":       {"en": "Payment failed", "rw": "Ubwishyu ntibwakunze", "fr": "Paiement échoué"},
	"pay.failed_sub":     {"en": "The payment was not completed. Check your balance and try again; no money was recorded as paid.", "rw": "Ubwishyu ntibwarangiye. Reba amafaranga ari kuri konti yawe wongere ugerageze; nta bwishyu bwanditswe.", "fr": "Le paiement n'a pas abouti. Vérifiez votre solde et réessayez; aucun paiement n'a été enregistré."},
	"pay.retry":          {"en": "Try again", "rw": "Ongera ugerageze", "fr": "Réessayer"},
	"pay.ref":            {"en": "Reference", "rw": "Indango", "fr": "Référence"},
	"pay.when":           {"en": "Date", "rw": "Itariki", "fr": "Date"},
	"pay.view_receipt":   {"en": "View receipt", "rw": "Reba inyemezabwishyu", "fr": "Voir le reçu"},
	"pay.paid_badge":     {"en": "Paid", "rw": "Byishyuwe", "fr": "Payé"},
	"pay.not_configured": {"en": "Online payment is not available yet — please contact the organisers.", "rw": "Kwishyurira kuri interineti ntibirashoboka — hamagara abateguzi.", "fr": "Le paiement en ligne n'est pas encore disponible — contactez les organisateurs."},
	"pay.err_phone":      {"en": "Enter a valid Rwandan phone number", "rw": "Andika numero ya telefoni yo mu Rwanda yemewe", "fr": "Saisissez un numéro de téléphone rwandais valide"},
	"pay.err_start":      {"en": "The payment could not be started — please try again", "rw": "Ubwishyu ntibwatangiye — ongera ugerageze", "fr": "Le paiement n'a pas pu démarrer — veuillez réessayer"},
	"pay.due_h":          {"en": "Your listing isn't live yet", "rw": "Urutonde rwawe ntirurakora", "fr": "Votre inscription n'est pas encore active"},
	"pay.due_sub":        {"en": "Complete payment to publish your storefront, catalogue and map location to visitors.", "rw": "Uzuza ubwishyu kugira ngo utangaze iduka ryawe, katalogi n'aho uherereye ku ikarita ku bashyitsi.", "fr": "Effectuez le paiement pour publier votre vitrine, votre catalogue et votre emplacement pour les visiteurs."},
	"pay.due_cta":        {"en": "Pay now", "rw": "Ishyura nonaha", "fr": "Payer maintenant"},

	// ---- console: dashboard ----
	"dash.stand":         {"en": "Stand", "rw": "Sitandi", "fr": "Stand"},
	"dash.approved":      {"en": "Live · visible to visitors", "rw": "Irakora · igaragara ku bashyitsi", "fr": "En ligne · visible par les visiteurs"},
	"dash.pending":       {"en": "Not live yet · payment required", "rw": "Ntirakora · hakenewe ubwishyu", "fr": "Pas encore en ligne · paiement requis"},
	"dash.plot_h":        {"en": "Your plot", "rw": "Sitandi yawe", "fr": "Votre stand"},
	"dash.plot_reserved": {"en": "Reserved · pending approval", "rw": "Yafashwe · itegereje kwemezwa", "fr": "Réservé · en attente d'approbation"},
	"dash.plot_assigned": {"en": "Confirmed", "rw": "Byemejwe", "fr": "Confirmé"},
	"dash.views":         {"en": "Storefront views", "rw": "Inshuro urubuga rwarebwe", "fr": "Vues de la vitrine"},
	"dash.sessions":      {"en": "Unique sessions", "rw": "Abashyitsi batandukanye", "fr": "Sessions uniques"},
	"dash.directions":    {"en": "Directions started", "rw": "Inzira zabajijwe", "fr": "Itinéraires demandés"},
	"dash.events":        {"en": "Total events", "rw": "Ibikorwa byose", "fr": "Total des interactions"},
	"dash.leads":         {"en": "Leads", "rw": "Abakiriya bashya", "fr": "Prospects"},
	"dash.leads_30":      {"en": "in the last 30 days", "rw": "mu minsi 30 ishize", "fr": "ces 30 derniers jours"},
	"dash.days30":        {"en": "30 days", "rw": "iminsi 30", "fr": "30 jours"},
	"dash.checklist":     {"en": "Setup checklist", "rw": "Intambwe zo gutangira", "fr": "Étapes de configuration"},
	"dash.checklist_sub": {"en": "Complete these to get maximum visibility", "rw": "Uzuza ibi kugira ngo ugaragare cyane", "fr": "Complétez ces étapes pour une visibilité maximale"},
	"dash.progress":      {"en": "done", "rw": "byakozwe", "fr": "terminées"},
	"dash.open":          {"en": "Open →", "rw": "Fungura →", "fr": "Ouvrir →"},
	"dash.c_desc":        {"en": "Write a description", "rw": "Andika ibisobanuro", "fr": "Rédigez une description"},
	"dash.c_phone":       {"en": "Add a contact phone", "rw": "Shyiraho telefoni", "fr": "Ajoutez un téléphone"},
	"dash.c_location":    {"en": "Add your business location", "rw": "Shyiraho aho ubucuruzi buherereye", "fr": "Ajoutez l'adresse de votre entreprise"},
	"dash.c_logo":        {"en": "Upload your logo", "rw": "Shyiraho ikirango (logo)", "fr": "Téléversez votre logo"},
	"dash.c_products":    {"en": "Add products with prices", "rw": "Shyiraho ibicuruzwa n'ibiciro", "fr": "Ajoutez des produits avec prix"},
	"dash.c_offer":       {"en": "Publish an expo offer", "rw": "Tangaza promosiyo", "fr": "Publiez une offre"},
	"dash.c_photos":      {"en": "Add photos of your stand", "rw": "Shyiraho amafoto ya sitandi", "fr": "Ajoutez des photos de votre stand"},

	// ---- console: profile ----
	"pf.kicker":        {"en": "Public storefront", "rw": "Urubuga rwawe rusange", "fr": "Vitrine publique"},
	"pf.sub":           {"en": "These details appear on your public stand page.", "rw": "Ibi bisobanuro bigaragara ku rubuga rwa sitandi yawe.", "fr": "Ces informations apparaissent sur votre page de stand."},
	"pf.identity":      {"en": "Identity", "rw": "Umwirondoro", "fr": "Identité"},
	"pf.name":          {"en": "Business name", "rw": "Izina ry'ubucuruzi", "fr": "Nom de l'entreprise"},
	"pf.tagline":       {"en": "Tagline", "rw": "Interuro ngufi", "fr": "Slogan"},
	"pf.tagline_ph":    {"en": "One line — what makes you great", "rw": "Umurongo umwe — ikigutandukanya n'abandi", "fr": "Une ligne — ce qui vous distingue"},
	"pf.desc":          {"en": "Description", "rw": "Ibisobanuro", "fr": "Description"},
	"pf.desc_hint":     {"en": "Shown under your name on the storefront. Plain text.", "rw": "Bigaragara munsi y'izina ryawe ku rubuga. Inyandiko isanzwe.", "fr": "Affiché sous votre nom sur la vitrine. Texte simple."},
	"pf.contact":       {"en": "Contact & hours", "rw": "Aho babona n'amasaha", "fr": "Contact et horaires"},
	"pf.phone":         {"en": "Phone", "rw": "Telefoni", "fr": "Téléphone"},
	"pf.contact_role":  {"en": "Contact person's role", "rw": "Inshingano z'uhagarariye ikigo", "fr": "Fonction de la personne de contact"},
	"pf.website":       {"en": "Website", "rw": "Urubuga", "fr": "Site web"},
	"pf.hours":         {"en": "Opening hours", "rw": "Amasaha y'akazi", "fr": "Heures d'ouverture"},
	"pf.hours_ph":      {"en": "Open daily 08:00–20:00", "rw": "Dufungura buri munsi 08:00–20:00", "fr": "Ouvert tous les jours 08h–20h"},
	"pf.location":      {"en": "Business location", "rw": "Aho ubucuruzi buherereye", "fr": "Adresse de l'entreprise"},
	"pf.location_ph":   {"en": "Kigali Heights, KG 7 Ave, Kigali", "rw": "Kigali Heights, KG 7 Ave, Kigali", "fr": "Kigali Heights, KG 7 Ave, Kigali"},
	"pf.location_hint": {"en": "Required. Enter a physical address or paste a Google Maps link.", "rw": "Ni ngombwa. Andika aderesi cyangwa ushyiremo umurongo wa Google Maps.", "fr": "Obligatoire. Saisissez une adresse ou collez un lien Google Maps."},
	"pf.logo":          {"en": "Logo", "rw": "Ikirango (logo)", "fr": "Logo"},
	"pf.logo_hint":     {"en": "JPG, PNG or WebP. Square works best.", "rw": "JPG, PNG cyangwa WebP. Kare ni byo byiza.", "fr": "JPG, PNG ou WebP. Le format carré est idéal."},
	"pf.logo_none":     {"en": "No logo yet", "rw": "Nta kirango kirashyirwaho", "fr": "Pas encore de logo"},
	"pf.socials":       {"en": "Social media", "rw": "Imbuga nkoranyambaga", "fr": "Réseaux sociaux"},
	"pf.socials_hint":  {"en": "Paste full links (https://…). For WhatsApp, the number is enough.", "rw": "Shyiramo ihuza ryuzuye (https://…). Kuri WhatsApp, nimero irahagije.", "fr": "Collez des liens complets (https://…). Pour WhatsApp, le numéro suffit."},
	"pf.zone":          {"en": "Sub-category (zone)", "rw": "Icyiciro (agace)", "fr": "Sous-catégorie (zone)"},
	"pf.none":          {"en": "— none yet —", "rw": "— ntacyo —", "fr": "— aucune —"},
	"pf.live_note":     {"en": "Changes go live immediately after saving.", "rw": "Impinduka zihita zigaragara umaze kubika.", "fr": "Les modifications sont publiées immédiatement."},
	"pf.save":          {"en": "Save profile", "rw": "Bika umwirondoro", "fr": "Enregistrer le profil"},

	// ---- console: photos (inside profile) ----
	"ph.h":        {"en": "Stand photos", "rw": "Amafoto ya sitandi", "fr": "Photos du stand"},
	"ph.sub":      {"en": "JPG, PNG or WebP, up to 5 MB. Shown in your storefront gallery.", "rw": "JPG, PNG cyangwa WebP, kugeza kuri MB 5. Agaragara mu mafoto ya sitandi yawe.", "fr": "JPG, PNG ou WebP, jusqu'à 5 Mo. Affichées dans la galerie de votre vitrine."},
	"ph.file":     {"en": "Photo", "rw": "Ifoto", "fr": "Photo"},
	"ph.alt":      {"en": "Caption", "rw": "Ibisobanuro bigufi", "fr": "Légende"},
	"ph.alt_ph":   {"en": "Fresh Rwandan coffee", "rw": "Ikawa nziza y'u Rwanda", "fr": "Café rwandais frais"},
	"ph.upload":   {"en": "Upload", "rw": "Ohereza", "fr": "Téléverser"},
	"ph.none":     {"en": "No photos yet", "rw": "Nta mafoto arashyirwaho", "fr": "Pas encore de photos"},
	"ph.none_sub": {"en": "Photos pull visitors in — add your best three.", "rw": "Amafoto akurura abashyitsi — shyiraho atatu meza.", "fr": "Les photos attirent les visiteurs — ajoutez vos trois meilleures."},

	// ---- console: products ----
	"pr.kicker":   {"en": "Catalog", "rw": "Urutonde rw'ibicuruzwa", "fr": "Catalogue"},
	"pr.sub":      {"en": "What visitors see on your storefront.", "rw": "Ibyo abashyitsi babona ku rubuga rwawe.", "fr": "Ce que les visiteurs voient sur votre vitrine."},
	"pr.listed":   {"en": "listed", "rw": "biriho", "fr": "au catalogue"},
	"pr.add":      {"en": "Add a product", "rw": "Ongeraho igicuruzwa", "fr": "Ajouter un produit"},
	"pr.name":     {"en": "Name", "rw": "Izina", "fr": "Nom"},
	"pr.name_ph":  {"en": "Cement 50kg Bag", "rw": "Umufuka wa sima 50kg", "fr": "Sac de ciment 50 kg"},
	"pr.price":    {"en": "Price", "rw": "Igiciro", "fr": "Prix"},
	"pr.currency": {"en": "Currency", "rw": "Ifaranga", "fr": "Devise"},
	"pr.photo":    {"en": "Photo (optional)", "rw": "Ifoto (si itegeko)", "fr": "Photo (facultatif)"},
	"pr.addbtn":   {"en": "Add", "rw": "Ongeraho", "fr": "Ajouter"},
	"pr.none":     {"en": "No products yet", "rw": "Nta bicuruzwa birashyirwaho", "fr": "Pas encore de produits"},
	"pr.none_sub": {"en": "Add your first product above — it appears on your storefront instantly.", "rw": "Ongeraho igicuruzwa cyawe cya mbere haruguru — kihita kigaragara ku rubuga rwawe.", "fr": "Ajoutez votre premier produit ci-dessus — il apparaît immédiatement sur votre vitrine."},

	// ---- console: offers ----
	"of.kicker": {"en": "Expo weeks", "rw": "Promosiyo za Expo 2026", "fr": "Semaines de la foire"},
	// ---- public deal-first registration funnel ----
	"deal.kicker":                {"en": "Publish on yoInfo", "rw": "Tangaza kuri yoInfo", "fr": "Publiez sur yoInfo"},
	"deal.hero":                  {"en": "Turn your RITF offer into visitor traffic.", "rw": "Koresha poromosiyo yawe ukure abashyitsi muri RITF.", "fr": "Transformez votre offre RITF en visites."},
	"deal.hero_sub":              {"en": "Create the deal visitors will see in yoInfo. Start with the offer — your free exhibitor account comes last.", "rw": "Andika poromosiyo abashyitsi bazabona kuri yoInfo. Konti y'ubuntu uyifungura nyuma.", "fr": "Créez l'offre que les visiteurs verront dans yoInfo. Commencez par l'offre — le compte exposant vient ensuite."},
	"deal.step1":                 {"en": "Write your offer", "rw": "Andika poromosiyo", "fr": "Rédigez l'offre"},
	"deal.step2":                 {"en": "Preview the card", "rw": "Reba uko kagaragara", "fr": "Prévisualisez"},
	"deal.step3":                 {"en": "Create account to publish", "rw": "Fungura konti maze uyitangaze", "fr": "Créez le compte"},
	"deal.no_account":            {"en": "No account needed to start", "rw": "Tangira udafite konti", "fr": "Aucun compte requis pour commencer"},
	"deal.download_qr":           {"en": "Download campaign QR", "rw": "Kuramo QR yo kwamamaza", "fr": "Télécharger le QR"},
	"deal.form_kicker":           {"en": "Your visitor hook", "rw": "Icyo gukurura abashyitsi", "fr": "Votre accroche visiteur"},
	"deal.form_h":                {"en": "Publish your deal", "rw": "Tangaza poromosiyo yawe", "fr": "Publiez votre offre"},
	"deal.form_sub":              {"en": "Keep it specific, useful and easy to claim at your stand.", "rw": "Vuga neza icyo umukiriya ahabwa n'uko yakibona kuri sitandi yawe.", "fr": "Soyez précis, utile et simple à réclamer sur votre stand."},
	"deal.mobile_sub":            {"en": "Write the offer visitors will see on yoInfo. You will create your account after this step.", "rw": "Andika poromosiyo abashyitsi bazabona kuri yoInfo. Konti urayifungura ku ntambwe ikurikira.", "fr": "Rédigez l'offre visible sur yoInfo. Vous créerez votre compte à l'étape suivante."},
	"deal.progress":              {"en": "Publishing steps", "rw": "Intambwe zo gutangaza poromosiyo", "fr": "Étapes de publication"},
	"deal.step1_short":           {"en": "Deal", "rw": "Poromosiyo", "fr": "Offre"},
	"deal.step2_short":           {"en": "Account", "rw": "Konti", "fr": "Compte"},
	"deal.step3_short":           {"en": "Review", "rw": "Isuzuma", "fr": "Validation"},
	"deal.options":               {"en": "More options", "rw": "Andi mahitamo", "fr": "Plus d'options"},
	"deal.preview_link":          {"en": "Preview my deal", "rw": "Reba uko poromosiyo izagaragara", "fr": "Aperçu de mon offre"},
	"deal.live_preview":          {"en": "Updates live", "rw": "Ihinduka ako kanya", "fr": "Aperçu en direct"},
	"deal.continue_cta":          {"en": "Continue", "rw": "Komeza", "fr": "Continuer"},
	"deal.account_after":         {"en": "Create your exhibitor account on the next step.", "rw": "Konti y'umurikabikorwa uyifungura ku ntambwe ikurikira.", "fr": "Créez votre compte exposant à l'étape suivante."},
	"deal.save_cta":              {"en": "Save my deal", "rw": "Bika poromosiyo", "fr": "Enregistrer mon offre"},
	"deal.save_note":             {"en": "Your draft is saved first. Account creation comes next.", "rw": "Tubanza kubika poromosiyo. Konti uyifungura nyuma.", "fr": "Votre brouillon est d'abord enregistré. Le compte vient ensuite."},
	"deal.saved_kicker":          {"en": "Draft saved", "rw": "Poromosiyo yabitswe", "fr": "Brouillon enregistré"},
	"deal.saved_h":               {"en": "Your deal is ready", "rw": "Poromosiyo yawe iriteguye", "fr": "Votre offre est prête"},
	"deal.saved_sub":             {"en": "We kept everything exactly as you entered it. Finish the final step below — you will not have to type the offer again.", "rw": "Twabitse amakuru watanze. Uzuza intambwe ya nyuma; ntuzongera kwandika poromosiyo.", "fr": "Tout est conservé tel que saisi. Terminez l'étape ci-dessous — vous ne devrez rien retaper."},
	"deal.last_step":             {"en": "One last step", "rw": "Hasigaye intambwe imwe", "fr": "Une dernière étape"},
	"deal.register_h":            {"en": "Create your exhibitor account", "rw": "Fungura konti y'umurikabikorwa", "fr": "Créez votre compte exposant"},
	"deal.register_sub":          {"en": "Create an account so the organiser can review your business. Once your profile is approved, this deal can appear in yoInfo.", "rw": "Fungura konti kugira ngo abategura basuzume ubucuruzi bwawe. Nibabwemera, poromosiyo yawe izagaragara kuri yoInfo.", "fr": "Créez un compte pour permettre la validation de votre entreprise. Une fois le profil approuvé, l'offre pourra apparaître dans yoInfo."},
	"deal.boost_h":               {"en": "Boost this deal", "rw": "Menyesha abantu benshi iyi poromosiyo", "fr": "Booster cette offre"},
	"deal.boost_sub":             {"en": "Choose where you would like us to amplify your deal.", "rw": "Hitamo aho wifuza ko poromosiyo yawe inyuzwa.", "fr": "Choisissez où vous souhaitez amplifier votre offre."},
	"deal.boost_socials":         {"en": "All our social channels", "rw": "Imbuga nkoranyambaga zacu zose", "fr": "Tous nos réseaux sociaux"},
	"deal.boost_requested":       {"en": "Boost requested", "rw": "Aho poromosiyo izanyuzwa", "fr": "Boost demandé"},
	"deal.boost_pick_priced":     {"en": "Select any services you want. Every checked price is added to your total.", "rw": "Hitamo serivisi ushaka. Igiciro cya buri serivisi uhisemo cyiyongera ku mafaranga yose wishyura.", "fr": "Sélectionnez les services souhaités. Chaque prix coché s'ajoute au total."},
	"deal.member_price":          {"en": "Member price · 30% off", "rw": "Igiciro cy'abanyamuryango · Igabanywa rya 30%", "fr": "Tarif membre · 30 % de réduction"},
	"deal.member_signin":         {"en": "Subscribers save 30% · Sign in", "rw": "Abanyamuryango bagabanyirizwa 30% · Injira", "fr": "Abonnés : économisez 30 % · Connexion"},
	"deal.boost_press_desc":      {"en": "Article placement", "rw": "Kwamamaza inkuru kuri KT Press", "fr": "Publication d'un article"},
	"deal.boost_radio_desc":      {"en": "Radio promotion", "rw": "Kwamamaza kuri radiyo", "fr": "Promotion radio"},
	"deal.boost_web_desc":        {"en": "Website promotion", "rw": "Kwamamaza ku rubuga", "fr": "Promotion sur le site"},
	"deal.boost_social_desc":     {"en": "Social media distribution", "rw": "Kwamamaza ku mbuga nkoranyambaga", "fr": "Diffusion sur les réseaux sociaux"},
	"deal.services_subtotal":     {"en": "Services subtotal", "rw": "Igiteranyo cya serivisi", "fr": "Sous-total des services"},
	"deal.member_discount":       {"en": "Subscriber discount (30%)", "rw": "Igabanywa ry'umunyamuryango (30%)", "fr": "Réduction abonné (30 %)"},
	"deal.total_to_pay":          {"en": "Total to pay", "rw": "Amafaranga yose yo kwishyura", "fr": "Total à payer"},
	"deal.continue_payment":      {"en": "Continue to secure payment", "rw": "Komeza wishyure mu mutekano", "fr": "Continuer vers le paiement sécurisé"},
	"deal.price_saved":           {"en": "Your deal and exact price are saved before payment.", "rw": "Poromosiyo n'igiciro nyacyo birabikwa mbere yo kwishyura.", "fr": "Votre offre et son prix exact sont enregistrés avant le paiement."},
	"deal.promotion_order":       {"en": "Promotion order", "rw": "Serivisi zo kwamamaza", "fr": "Commande de promotion"},
	"deal.selected_boosts":       {"en": "Your selected boost services", "rw": "Serivisi wahisemo zo kwamamaza", "fr": "Vos services de promotion"},
	"deal.paid":                  {"en": "Paid", "rw": "Yishyuwe", "fr": "Payé"},
	"deal.processing":            {"en": "Processing", "rw": "Birimo kwishyurwa", "fr": "En traitement"},
	"deal.payment_required":      {"en": "Payment required", "rw": "Kwishyura birakenewe", "fr": "Paiement requis"},
	"deal.payment_confirmed":     {"en": "Payment confirmed", "rw": "Ubwishyu bwemejwe", "fr": "Paiement confirmé"},
	"deal.payment_confirmed_sub": {"en": "KT can now see the deal, paid amount and every service selected. Complete the account step below so the offer can be attached to your business.", "rw": "KT ubu ibona poromosiyo, amafaranga wishyuye na serivisi wahisemo. Uzuza konti hepfo kugira ngo poromosiyo ihuzwe n'ubucuruzi bwawe.", "fr": "KT voit maintenant l'offre, le montant payé et les services choisis. Terminez la création du compte pour rattacher l'offre à votre entreprise."},
	"deal.receipt":               {"en": "Receipt", "rw": "Inyemezabwishyu", "fr": "Reçu"},
	"deal.pay_unavailable":       {"en": "Online payment is temporarily unavailable. Your deal and price are saved—return to this private link to pay later.", "rw": "Kwishyura kuri interineti ntibiri gukora ubu. Poromosiyo n'igiciro byabitswe; garuka kuri iri huza ry'ibanga wishyure nyuma.", "fr": "Le paiement en ligne est temporairement indisponible. L'offre et son prix sont enregistrés ; revenez sur ce lien privé pour payer plus tard."},
	"deal.payer_name":            {"en": "Payer name", "rw": "Izina ry'uwishyura", "fr": "Nom du payeur"},
	"deal.email_optional":        {"en": "Email (optional)", "rw": "Imeyili (si ngombwa)", "fr": "E-mail (facultatif)"},
	"deal.mobile_number":         {"en": "Mobile number", "rw": "Nimero ya telefone", "fr": "Numéro de téléphone"},
	"deal.mobile_help":           {"en": "Used for Mobile Money confirmation and the KT payment record.", "rw": "Ikoreshwa mu kwemeza Mobile Money no kubika inyandiko y'ubwishyu kuri KT.", "fr": "Utilisé pour la confirmation Mobile Money et le registre de paiement KT."},
	"deal.payment_method":        {"en": "Payment method", "rw": "Uburyo bwo kwishyura", "fr": "Mode de paiement"},
	"deal.card":                  {"en": "Card", "rw": "Ikarita", "fr": "Carte"},
	"deal.pay_securely":          {"en": "Pay securely", "rw": "Ishyura mu mutekano", "fr": "Payer en toute sécurité"},
	"deal.payment_processor":     {"en": "Payment is processed by XentriPay. KT receives the request only after payment is confirmed.", "rw": "Ubwishyu bukorwa na XentriPay. KT ibona ubusabe ari uko ubwishyu bwemejwe.", "fr": "Le paiement est traité par XentriPay. KT reçoit la demande uniquement après confirmation du paiement."},
	"deal.account_after_pay":     {"en": "Account creation unlocks immediately after payment confirmation.", "rw": "Gufungura konti birahita biboneka ubwishyu bumaze kwemezwa.", "fr": "La création du compte se débloque dès la confirmation du paiement."},
	"deal.confirm_phone":         {"en": "Confirm the payment on your phone", "rw": "Emeza ubwishyu kuri telefone yawe", "fr": "Confirmez le paiement sur votre téléphone"},
	"deal.checking_payment":      {"en": "We are checking automatically. Keep this page open; your receipt and registration button will appear after XentriPay confirms.", "rw": "Turimo kugenzura ubwishyu. Gumana iyi paji ifunguye; inyemezabwishyu na buto yo kwiyandikisha birahita bigaragara XentriPay imaze kwemeza.", "fr": "La vérification est automatique. Gardez cette page ouverte ; le reçu et le bouton d'inscription apparaîtront après confirmation par XentriPay."},
	"deal.register_cta":          {"en": "Create account & attach deal", "rw": "Fungura konti", "fr": "Créer le compte et joindre l'offre"},
	"deal.have_account":          {"en": "Already registered?", "rw": "Usanzwe ufite konti?", "fr": "Déjà inscrit ?"},
	"deal.add_account":           {"en": "Add deal to my account", "rw": "Yongere kuri konti yanjye", "fr": "Ajouter l'offre à mon compte"},
	"deal.admin_note":            {"en": "Return to the admin panel", "rw": "Subira mu buyobozi", "fr": "Retour à l'administration"},
	"deal.expiry_note":           {"en": "This private draft is saved for 7 days and is not public yet. It becomes an offer only after you attach it to an exhibitor account.", "rw": "Iyi poromosiyo ibikwa mu ibanga iminsi 7. Izatangazwa ari uko uyihuje na konti y'umurikabikorwa.", "fr": "Ce brouillon privé est conservé 7 jours et n'est pas encore public. Il devient une offre après son association à un compte exposant."},
	"deal.registration_banner":   {"en": "Your deal is coming with you", "rw": "Poromosiyo yawe yarabitswe", "fr": "Votre offre vous accompagne"},
	"deal.registration_note":     {"en": "Complete this account and we will add the saved deal automatically.", "rw": "Uzuza iyi fomu; turahita twongera poromosiyo kuri konti yawe.", "fr": "Terminez ce compte et l'offre sera ajoutée automatiquement."},
	"Too many submissions from this connection. Please wait one minute and try again.": {"en": "Too many submissions from this connection. Please wait one minute and try again.", "rw": "Wohereje inshuro nyinshi. Tegereza umunota umwe wongere ugerageze.", "fr": "Trop d'envois depuis cette connexion. Attendez une minute et réessayez."},
	"Business name and deal headline are required.":                                    {"en": "Business name and deal headline are required.", "rw": "Izina ry'ubucuruzi n'umutwe wa poromosiyo birakenewe.", "fr": "Le nom de l'entreprise et le titre de l'offre sont obligatoires."},
	"Please shorten the business name, headline or details.":                           {"en": "Please shorten the business name, headline or details.", "rw": "Gabanya uburebure bw'izina, umutwe cyangwa ibisobanuro.", "fr": "Raccourcissez le nom, le titre ou les détails."},
	"The badge can contain at most 24 characters.":                                     {"en": "The badge can contain at most 24 characters.", "rw": "Akamenyetso ntikarenze inyuguti 24.", "fr": "Le badge ne peut pas dépasser 24 caractères."},
	"Choose an expiry date between today and one year from now.":                       {"en": "Choose an expiry date between today and one year from now.", "rw": "Hitamo itariki iri hagati y'uyu munsi n'umwaka umwe uhereye ubu.", "fr": "Choisissez une date entre aujourd'hui et dans un an."},
	"We could not save your deal. Please try again.":                                   {"en": "We could not save your deal. Please try again.", "rw": "Ntitwashoboye kubika poromosiyo. Ongera ugerageze.", "fr": "Impossible d'enregistrer l'offre. Réessayez."},
	"of.sub":      {"en": "Short lines visitors see on your storefront — a discount, a sample, a raffle.", "rw": "Andika promosiyo ngufi kandi yumvikana — nk'igabanywa, icyitegererezo cy'ubuntu cyangwa tombola.", "fr": "Phrases courtes vues par les visiteurs — une remise, un échantillon, une tombola."},
	"of.add":      {"en": "Add an offer", "rw": "Ongeraho promosiyo", "fr": "Ajouter une offre"},
	"of.ph":       {"en": "15% off all coffee this week", "rw": "Igabanywa rya 15% ku ikawa iki cyumweru", "fr": "-15 % sur le café cette semaine"},
	"of.addbtn":   {"en": "Add offer", "rw": "Ongeraho promosiyo", "fr": "Ajouter"},
	"of.none":     {"en": "No offers yet", "rw": "Nta promosiyo urashyiraho", "fr": "Pas encore d'offres"},
	"of.none_sub": {"en": "Add one above — offers pull passers-by to your stand.", "rw": "Ongeraho promosiyo ikurure abashyitsi kuri sitandi yawe.", "fr": "Ajoutez-en une — les offres attirent les visiteurs vers votre stand."},

	// ---- console: analytics ----
	"an.kicker":       {"en": "Last 30 days", "rw": "Iminsi 30 ishize", "fr": "30 derniers jours"},
	"an.h":            {"en": "Your analytics", "rw": "Imibare yawe", "fr": "Vos statistiques"},
	"an.sub":          {"en": "How visitors interact with your storefront.", "rw": "Uko abashyitsi bakoresha urubuga rwawe.", "fr": "Comment les visiteurs interagissent avec votre vitrine."},
	"an.views_sub":    {"en": "page opens", "rw": "inshuro rwafunguwe", "fr": "ouvertures de page"},
	"an.sessions_sub": {"en": "distinct visitors", "rw": "abashyitsi batandukanye", "fr": "visiteurs distincts"},
	"an.dir_sub":      {"en": "asked the way to you", "rw": "babajije inzira igana kuri wowe", "fr": "ont demandé l'itinéraire"},
	"an.events_sub":   {"en": "all interactions", "rw": "ibikorwa byose", "fr": "toutes les interactions"},
	"an.daily":        {"en": "Daily activity", "rw": "Ibikorwa bya buri munsi", "fr": "Activité quotidienne"},
	"an.day":          {"en": "Day", "rw": "Umunsi", "fr": "Jour"},
	"an.events":       {"en": "Events", "rw": "Ibikorwa", "fr": "Événements"},
	"an.sessions":     {"en": "Sessions", "rw": "Abashyitsi", "fr": "Sessions"},
	"an.none":         {"en": "No activity recorded yet. Share your stand link or QR code to start collecting data.", "rw": "Nta bikorwa byanditswe. Sangiza ihuza rya sitandi yawe cyangwa kode ya QR.", "fr": "Aucune activité enregistrée. Partagez le lien de votre stand ou son code QR."},

	// ---- console: account ----
	"ac.kicker":    {"en": "Settings", "rw": "Igenamiterere", "fr": "Paramètres"},
	"ac.sub":       {"en": "Your login and security.", "rw": "Uburyo winjira n'umutekano.", "fr": "Votre connexion et votre sécurité."},
	"ac.pw":        {"en": "Change password", "rw": "Hindura ijambobanga", "fr": "Changer le mot de passe"},
	"ac.pw_cur":    {"en": "Current password", "rw": "Ijambobanga risanzwe", "fr": "Mot de passe actuel"},
	"ac.pw_new":    {"en": "New password", "rw": "Ijambobanga rishya", "fr": "Nouveau mot de passe"},
	"ac.pw_new2":   {"en": "Repeat new password", "rw": "Subiramo ijambobanga rishya", "fr": "Répétez le nouveau mot de passe"},
	"ac.pw_hint":   {"en": "At least 8 characters, with letters and numbers.", "rw": "Byibura inyuguti 8, harimo inyuguti n'imibare.", "fr": "Au moins 8 caractères, avec lettres et chiffres."},
	"ac.pw_btn":    {"en": "Update password", "rw": "Hindura", "fr": "Mettre à jour"},
	"ac.danger":    {"en": "Danger zone", "rw": "Ahakomeye", "fr": "Zone de danger"},
	"ac.del_sub":   {"en": "This permanently removes your stand, products, offers and photos. It cannot be undone.", "rw": "Ibi bisiba burundu sitandi yawe, ibicuruzwa, promosiyo n'amafoto. Ntibisubirwaho.", "fr": "Cela supprime définitivement votre stand, vos produits, offres et photos. Irréversible."},
	"ac.del_pw":    {"en": "Enter your password to continue", "rw": "Andika ijambobanga ryawe ukomeze", "fr": "Saisissez votre mot de passe pour continuer"},
	"ac.del_btn":   {"en": "Continue to verification", "rw": "Komeza ku kwemeza", "fr": "Continuer vers la vérification"},
	"ac.del_h":     {"en": "Confirm deletion", "rw": "Emeza gusiba", "fr": "Confirmer la suppression"},
	"ac.del_final": {"en": "Delete my account permanently", "rw": "Siba konti yanjye burundu", "fr": "Supprimer définitivement mon compte"},
	"ac.cancel":    {"en": "Cancel — keep my account", "rw": "Reka — ntusibe konti", "fr": "Annuler — conserver mon compte"},

	// ---- console: shared ----
	"c.delete":       {"en": "Delete", "rw": "Siba", "fr": "Supprimer"},
	"c.confirm_del":  {"en": "Delete this item?", "rw": "Gusiba iki burundu?", "fr": "Supprimer cet élément ?"},
	"c.edit":         {"en": "Edit", "rw": "Hindura", "fr": "Modifier"},
	"c.save":         {"en": "Save", "rw": "Bika", "fr": "Enregistrer"},
	"c.cancel":       {"en": "Cancel", "rw": "Reka", "fr": "Annuler"},
	"c.more":         {"en": "Add more details (optional)", "rw": "Ongeraho ibisobanuro (si itegeko)", "fr": "Ajouter plus de détails (facultatif)"},
	"pr.desc":        {"en": "Description", "rw": "Ibisobanuro", "fr": "Description"},
	"pr.desc_ph":     {"en": "Sizes, materials, how it's made, delivery…", "rw": "Ingano, ibikoresho, uko bikorwa, uko bigezwa ku muguzi…", "fr": "Tailles, matériaux, fabrication, livraison…"},
	"pr.new_photo":   {"en": "Replace photo", "rw": "Simbuza ifoto", "fr": "Remplacer la photo"},
	"pr.photos":      {"en": "Photos (you can pick several)", "rw": "Amafoto (ushobora guhitamo menshi)", "fr": "Photos (plusieurs possibles)"},
	"pr.add_photos":  {"en": "Add photos", "rw": "Ongeraho amafoto", "fr": "Ajouter des photos"},
	"pr.del_photo":   {"en": "Tick a photo to remove it when you save", "rw": "Kanda ku ifoto uyisibe igihe ubitse", "fr": "Cochez une photo pour la retirer à l'enregistrement"},
	"pr.variants":    {"en": "Variations", "rw": "Ubwoko butandukanye", "fr": "Variantes"},
	"pr.variant_ph":  {"en": "Small / Red / 1kg…", "rw": "Ntoya / Umutuku / 1kg…", "fr": "Petit / Rouge / 1 kg…"},
	"pr.add_variant": {"en": "Add a variation", "rw": "Ongeraho ubwoko", "fr": "Ajouter une variante"},
	"of.details":     {"en": "More details", "rw": "Ibisobanuro birambuye", "fr": "Plus de détails"},
	"of.details_ph":  {"en": "Conditions, dates, quantities…", "rw": "Amabwiriza, amatariki, ingano…", "fr": "Conditions, dates, quantités…"},
	"of.headline":    {"en": "Deal headline", "rw": "Umutwe wa promosiyo", "fr": "Titre de l'offre"},
	"of.image":       {"en": "Deal photo", "rw": "Ifoto ya promosiyo", "fr": "Photo de l'offre"},
	"of.image_hint":  {"en": "Shown big on the visitor card. Without one, your gallery photo or logo is used.", "rw": "Igaragara nini ku ikarita y'abashyitsi. Iyo idahari, hakoreshwa ifoto yawe cyangwa ikirango.", "fr": "Affichée en grand sur la carte visiteur. Sinon, votre photo de galerie ou logo est utilisé."},
	"of.badge":       {"en": "Badge", "rw": "Akamenyetso", "fr": "Badge"},
	"of.badge_ph":    {"en": "e.g. -20% or 2 FOR 1", "rw": "urugero: -20% cyangwa 2 KURI 1", "fr": "ex. -20 % ou 2 POUR 1"},
	"of.accent":      {"en": "Card colour", "rw": "Ibara ry'ikarita", "fr": "Couleur de la carte"},
	"of.valid":       {"en": "Valid until", "rw": "Izarangira ku wa", "fr": "Valable jusqu'au"},
	"of.valid_hint":  {"en": "The deal leaves the guide after this date. Leave empty to keep it open.", "rw": "Promosiyo izavanwa kuri yoInfo nyuma y'iyi tariki. Siga ubusa niba idafite itariki izarangiriraho.", "fr": "L'offre quitte le guide après cette date. Laissez vide pour la garder."},
	"of.hidden":      {"en": "Hidden by the organiser", "rw": "Yahishwe n'umuteguzi", "fr": "Masquée par l'organisateur"},
	"of.expired":     {"en": "Expired", "rw": "Yarangiye", "fr": "Expirée"},
	"of.publish":     {"en": "Publish deal", "rw": "Tangaza promosiyo", "fr": "Publier l'offre"},
	"of.preview":     {"en": "Preview", "rw": "Uko bizagaragara", "fr": "Aperçu"},
	"of.deal_tag":    {"en": "Deal", "rw": "Promosiyo", "fr": "Offre"},
	"of.acc_default": {"en": "Default", "rw": "Isanzwe", "fr": "Par défaut"},
	"of.acc_sunset":  {"en": "Sunset", "rw": "Izuba rirenze", "fr": "Couchant"},
	"of.acc_forest":  {"en": "Forest", "rw": "Ishyamba", "fr": "Forêt"},
	"of.acc_royal":   {"en": "Royal", "rw": "Royal", "fr": "Royal"},
	"of.acc_berry":   {"en": "Berry", "rw": "Inkeri", "fr": "Baie"},
	"of.acc_gold":    {"en": "Gold", "rw": "Zahabu", "fr": "Or"},
	"of.acc_night":   {"en": "Night", "rw": "Ijoro", "fr": "Nuit"},
	"of.edit_title":  {"en": "Edit deal", "rw": "Hindura promosiyo", "fr": "Modifier l'offre"},
	"of.back":        {"en": "All deals", "rw": "Promosiyo zose", "fr": "Toutes les offres"},
	"of.published":   {"en": "Published", "rw": "Yatangajwe", "fr": "Publiée"},
	"of.live":        {"en": "Live in the visitor guide", "rw": "Igaragara kuri yoInfo", "fr": "Visible dans le guide visiteur"},
	"of.current_img": {"en": "Current photo", "rw": "Ifoto iriho", "fr": "Photo actuelle"},
	"of.img_keep":    {"en": "Choose a new photo to replace it — leave empty to keep the current one.", "rw": "Hitamo ifoto nshya kugira ngo uyisimbuze — siga ubusa kugira ngo igume uko iri.", "fr": "Choisissez une nouvelle photo pour la remplacer — laissez vide pour garder l'actuelle."},

	// ---- flash messages (handlers pass the English text as the key) ----
	"Deal published": {"en": "Deal published", "rw": "Promosiyo yatangajwe", "fr": "Offre publiée"},
	"Could not read the form — check the image type (JPEG, PNG or WebP).": {"en": "Could not read the form — check the image type (JPEG, PNG or WebP).", "rw": "Ntibyakunze — reba ubwoko bw'ifoto (JPEG, PNG cyangwa WebP).", "fr": "Formulaire illisible — vérifiez le type d'image (JPEG, PNG ou WebP)."},
	"Profile saved":                 {"en": "Profile saved", "rw": "Umwirondoro wabitswe", "fr": "Profil enregistré"},
	"Uploaded":                      {"en": "Uploaded", "rw": "Ifoto yoherejwe", "fr": "Téléversé"},
	"Please choose a file":          {"en": "Please choose a file", "rw": "Hitamo dosiye", "fr": "Choisissez un fichier"},
	"Only JPG, PNG or WebP images":  {"en": "Only JPG, PNG or WebP images", "rw": "JPG, PNG cyangwa WebP gusa", "fr": "Uniquement des images JPG, PNG ou WebP"},
	"Product name required":         {"en": "Product name required", "rw": "Izina ry'igicuruzwa rirakenewe", "fr": "Le nom du produit est requis"},
	"Password changed":              {"en": "Password changed", "rw": "Ijambobanga ryahinduwe", "fr": "Mot de passe modifié"},
	"Current password is incorrect": {"en": "Current password is incorrect", "rw": "Ijambobanga risanzwe si ryo", "fr": "Mot de passe actuel incorrect"},
	"Passwords do not match":        {"en": "Passwords do not match", "rw": "Amajambobanga ntahura", "fr": "Les mots de passe ne correspondent pas"},
	"Password must be at least 8 characters with letters and numbers": {"en": "Password must be at least 8 characters with letters and numbers", "rw": "Ijambobanga rigomba kuba nibura inyuguti 8 ririmo inyuguti n'imibare", "fr": "Le mot de passe doit contenir au moins 8 caractères, avec lettres et chiffres"},
	"Incorrect password":               {"en": "Incorrect password", "rw": "Ijambobanga si ryo", "fr": "Mot de passe incorrect"},
	"Please complete your profile":     {"en": "Please complete your profile", "rw": "Uzuza umwirondoro wawe", "fr": "Veuillez compléter votre profil"},
	"Code expired — we sent a new one": {"en": "Code expired — we sent a new one", "rw": "Kode yarangiye — twakoherereje indi", "fr": "Code expiré — nous en avons renvoyé un nouveau"},
	"Wrong code":                       {"en": "Wrong code", "rw": "Kode si yo", "fr": "Code incorrect"},
	"Your account has been deleted":    {"en": "Your account has been deleted", "rw": "Konti yawe yasibwe", "fr": "Votre compte a été supprimé"},
	"Saved":                            {"en": "Saved", "rw": "Byabitswe", "fr": "Enregistré"},
}
