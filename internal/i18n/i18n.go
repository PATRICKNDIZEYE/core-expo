// Package i18n provides the trilingual message catalogue for the visitor-facing
// site. Kinyarwanda is the default language; French and English are selectable
// via ?lang= (persisted in a cookie).
package i18n

import "net/http"

const (
	CookieName = "ritf_lang"
	Default    = "rw"
)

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
	"site.tagline": {"en": "Rwanda International Trade Fair", "rw": "Imurikagurisha Mpuzamahanga ry'u Rwanda", "fr": "Foire Commerciale Internationale du Rwanda"},
	"Home":         {"en": "Home", "rw": "Ahabanza", "fr": "Accueil"},
	"Stands":       {"en": "Stands", "rw": "Sitandi", "fr": "Stands"},
	"Sponsors":     {"en": "Sponsors", "rw": "Abaterankunga", "fr": "Sponsors"},
	"Live":         {"en": "Happening now", "rw": "Ibiri kuba", "fr": "En ce moment"},
	"Log in":       {"en": "Log in", "rw": "Injira", "fr": "Connexion"},
	"Register":     {"en": "Register", "rw": "Iyandikishe", "fr": "Inscription"},
	"Verify your account": {"en": "Verify your account", "rw": "Emeza konti yawe", "fr": "Vérifiez votre compte"},

	// ---- nav ----
	"nav.exhibitors": {"en": "Exhibitors", "rw": "Abamurikabikorwa", "fr": "Exposants"},
	"nav.map":        {"en": "Floor map", "rw": "Ikarita", "fr": "Plan"},
	"nav.sponsors":   {"en": "Sponsors", "rw": "Abaterankunga", "fr": "Sponsors"},
	"nav.live":       {"en": "Happening now", "rw": "Ibiri kuba", "fr": "En ce moment"},
	"nav.login":      {"en": "Log in", "rw": "Injira", "fr": "Connexion"},
	"nav.logout":     {"en": "Log out", "rw": "Sohoka", "fr": "Déconnexion"},
	"nav.book":       {"en": "Book a stand", "rw": "Fata sitandi", "fr": "Réserver un stand"},
	"nav.mystand":    {"en": "My stand", "rw": "Sitandi yanjye", "fr": "Mon stand"},
	"nav.console":    {"en": "Console", "rw": "Ubuyobozi", "fr": "Console"},

	// ---- home hero ----
	"home.badge": {"en": "28 July – 17 August 2026 · Gikondo, Kigali", "rw": "28 Nyakanga – 17 Kanama 2026 · Gikondo, Kigali", "fr": "28 juillet – 17 août 2026 · Gikondo, Kigali"},
	"home.h1":    {"en": "The 29<sup>th</sup> Rwanda<br/>International Trade Fair.", "rw": "Imurikagurisha Mpuzamahanga<br/>ry'u Rwanda —rya 29.", "fr": "La 29<sup>e</sup> Foire Commerciale<br/>Internationale du Rwanda."},
	"home.sub": {
		"en": "Three weeks. Seven zones. Over 500 exhibitors from more than 20 countries. Find any stand, follow what's trending, and plan your day on the grounds.",
		"rw": "Ibyumweru bitatu. Uduce turindwi. Abamurikabikorwa barenga 500 baturutse mu bihugu birenga 20. Shakisha sitandi iyo ari yo yose, ukurikirane ibikunzwe, kandi utegure umunsi wawe mu kibuga.",
		"fr": "Trois semaines. Sept zones. Plus de 500 exposants venus de plus de 20 pays. Trouvez chaque stand, suivez les tendances et planifiez votre journée sur le site.",
	},
	"cta.find":          {"en": "Find an exhibitor", "rw": "Shaka umumurikabikorwa", "fr": "Trouver un exposant"},
	"cta.live":          {"en": "What's happening now", "rw": "Reba ibiri kuba", "fr": "Ce qui se passe en ce moment"},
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
	"sectors.sub": {"en": "Fourteen sectors across seven zones of the Gikondo grounds.", "rw": "Ibyiciro cumi na bine mu duce turindwi tw'ikibuga cya Gikondo.", "fr": "Quatorze secteurs répartis sur sept zones du site de Gikondo."},
	"sectors.all": {"en": "See all exhibitors →", "rw": "Reba abamurikabikorwa bose →", "fr": "Voir tous les exposants →"},
	"grounds.h":   {"en": "On the grounds", "rw": "Mu kibuga", "fr": "Sur le site"},
	"grounds.sub": {"en": "A taste of who's exhibiting this year.", "rw": "Bamwe mu bamurika uyu mwaka.", "fr": "Un aperçu des exposants de cette année."},
	"grounds.all": {"en": "Browse everything →", "rw": "Reba byose →", "fr": "Tout parcourir →"},

	"plan.h":           {"en": "Plan your visit", "rw": "Tegura uruzinduko rwawe", "fr": "Préparez votre visite"},
	"plan.when":        {"en": "When", "rw": "Igihe", "fr": "Quand"},
	"plan.when_v":      {"en": "28 July – 17 August 2026", "rw": "28 Nyakanga – 17 Kanama 2026", "fr": "28 juillet – 17 août 2026"},
	"plan.when_sub":    {"en": "Open every day of the fair, 9:00 – 22:00. Evenings are liveliest.", "rw": "Rifunguye buri munsi, kuva 9:00 kugeza 22:00. Nimugoroba ni ho hasusurutse cyane.", "fr": "Ouverte tous les jours de 9h00 à 22h00. Les soirées sont les plus animées."},
	"plan.where":       {"en": "Where", "rw": "Aho riberera", "fr": "Où"},
	"plan.where_v":     {"en": "Gikondo Expo Grounds, Kigali", "rw": "Ikibuga cy'Imurikagurisha, Gikondo, Kigali", "fr": "Terrain d'exposition de Gikondo, Kigali"},
	"plan.where_sub":   {"en": "On the KK 15 Rd, ten minutes from the city centre. Parking on site.", "rw": "Ku muhanda KK 15, iminota icumi uvuye mu mujyi rwagati. Hari aho guparika imodoka.", "fr": "Sur la route KK 15, à dix minutes du centre-ville. Parking sur place."},
	"plan.exhibit":     {"en": "Exhibiting?", "rw": "Urashaka kumurika?", "fr": "Vous exposez ?"},
	"plan.exhibit_v":   {"en": "Book your stand online", "rw": "Fata sitandi kuri interineti", "fr": "Réservez votre stand en ligne"},
	"plan.exhibit_sub": {"en": "Register your business and get a public storefront in the directory.", "rw": "Andikisha ubucuruzi bwawe, uhabwe urubuga rugaragara ku rutonde rw'abamurikabikorwa.", "fr": "Inscrivez votre entreprise et obtenez une vitrine publique dans l'annuaire."},
	"plan.exhibit_cta": {"en": "Start here →", "rw": "Tangirira hano →", "fr": "Commencez ici →"},

	// ---- map ----
	"map.h":    {"en": "Find us", "rw": "Aho turi", "fr": "Nous trouver"},
	"map.addr": {"en": "Gikondo Expo Grounds · KK 15 Rd, Kigali", "rw": "Ikibuga cy'Imurikagurisha · KK 15 Rd, Gikondo, Kigali", "fr": "Terrain d'exposition de Gikondo · KK 15 Rd, Kigali"},
	"map.dir":  {"en": "Get directions →", "rw": "Reba inzira →", "fr": "Itinéraire →"},
	"map.book": {"en": "Your stand will be here — Gikondo Expo Grounds, KK 15 Rd, Kigali.", "rw": "Sitandi yawe izaba hano — Ikibuga cy'Imurikagurisha, KK 15 Rd, Gikondo, Kigali.", "fr": "Votre stand sera ici — Terrain d'exposition de Gikondo, KK 15 Rd, Kigali."},

	// ---- countdown ----
	"cd.open":     {"en": "Gates open in", "rw": "Hasigaye ngo ritangire", "fr": "Ouverture des portes dans"},
	"cd.on":       {"en": "Day {d} of 21 · closes in", "rw": "Umunsi wa {d} kuri 21 · hasigaye", "fr": "Jour {d} sur 21 · fermeture dans"},
	"cd.days":     {"en": "days", "rw": "iminsi", "fr": "jours"},
	"cd.hrs":      {"en": "hours", "rw": "amasaha", "fr": "heures"},
	"cd.min":      {"en": "min", "rw": "iminota", "fr": "min"},
	"cd.sec":      {"en": "sec", "rw": "amasegonda", "fr": "sec"},
	"cd.plan_btn": {"en": "Plan your visit", "rw": "Tegura uruzinduko", "fr": "Préparez votre visite"},
	"cd.enter":    {"en": "Enter the fair →", "rw": "Injira mu murikagurisha →", "fr": "Entrer dans la foire →"},
	"splash.date": {"en": "28 July – 17 August 2026 · Gikondo Expo Grounds, Kigali", "rw": "28 Nyakanga – 17 Kanama 2026 · Ikibuga cy'Imurikagurisha, Gikondo, Kigali", "fr": "28 juillet – 17 août 2026 · Terrain d'exposition de Gikondo, Kigali"},

	// ---- cookie consent ----
	"cookie.title": {"en": "Cookies at RITF 2026", "rw": "Cookies kuri RITF 2026", "fr": "Cookies sur RITF 2026"},
	"cookie.body": {
		"en": "We use a session cookie to keep exhibitors signed in, and anonymous first-party counts of stand visits so organisers can see what's popular. No ads, no third-party trackers.",
		"rw": "Dukoresha cookie ituma abamurikabikorwa baguma binjiye, n'imibare rusange itaranga umuntu ku giti cye ifasha abateguye kumenya ibikunzwe. Nta kwamamaza, nta bandi badukurikirana.",
		"fr": "Nous utilisons un cookie de session pour garder les exposants connectés, ainsi que des comptages anonymes des visites de stands pour aider les organisateurs. Pas de publicité, pas de traceurs tiers.",
	},
	"cookie.accept":    {"en": "Accept", "rw": "Emera", "fr": "Accepter"},
	"cookie.essential": {"en": "Essential only", "rw": "Ibikenewe gusa", "fr": "Essentiels uniquement"},

	// ---- footer ----
	"footer.desc": {
		"en": "The 29th Rwanda International Trade Fair. Rwanda's largest annual exhibition, bringing together more than 500 exhibitors from over 20 countries since 1998.",
		"rw": "Imurikagurisha Mpuzamahanga ry'u Rwanda rya 29. Ni ryo murikagurisha rinini rikorwa buri mwaka mu Rwanda, rihuza abamurikabikorwa barenga 500 baturutse mu bihugu birenga 20 kuva mu 1998.",
		"fr": "La 29e Foire Commerciale Internationale du Rwanda. La plus grande exposition annuelle du pays, réunissant plus de 500 exposants de plus de 20 pays depuis 1998.",
	},
	"footer.visit": {"en": "Visit", "rw": "Uruzinduko", "fr": "Visiter"},
	"footer.hours": {"en": "Open daily, 9:00 – 22:00", "rw": "Rifunguye buri munsi, 9:00 – 22:00", "fr": "Ouvert tous les jours, 9h00 – 22h00"},
	"footer.dir":   {"en": "Directory", "rw": "Urutonde", "fr": "Annuaire"},
	"footer.all":   {"en": "All exhibitors", "rw": "Abamurikabikorwa bose", "fr": "Tous les exposants"},
	"footer.login": {"en": "Exhibitor login", "rw": "Kwinjira kw'abamurika", "fr": "Connexion exposant"},
	"footer.copy":  {"en": "© 2026 Private Sector Federation (PSF) · Rwanda International Trade Fair", "rw": "© 2026 Urugaga rw'Abikorera (PSF) · Imurikagurisha Mpuzamahanga ry'u Rwanda", "fr": "© 2026 Fédération du Secteur Privé (PSF) · Foire Commerciale Internationale du Rwanda"},
	"footer.addr":  {"en": "Gikondo Expo Grounds · Kigali, Rwanda", "rw": "Ikibuga cya Gikondo · Kigali, u Rwanda", "fr": "Site d'exposition de Gikondo · Kigali, Rwanda"},

	// ---- auth: shared brand panel ----
	"st.exhibitors": {"en": "Exhibitors", "rw": "Abamurika", "fr": "Exposants"},
	"st.countries":  {"en": "Countries", "rw": "Ibihugu", "fr": "Pays"},
	"st.days":       {"en": "Fair days", "rw": "Iminsi", "fr": "Jours"},

	// ---- login ----
	"login.h1":        {"en": "The 29th Rwanda International Trade Fair.", "rw": "Imurikagurisha Mpuzamahanga ry'u Rwanda rya 29.", "fr": "La 29e Foire Commerciale Internationale du Rwanda."},
	"login.brand_sub": {"en": "Manage your stand, publish your products, and reach the thousands of visitors walking the grounds every day.", "rw": "Genzura sitandi yawe, utangaze ibicuruzwa byawe, ugere ku bashyitsi ibihumbi basura ikibuga buri munsi.", "fr": "Gérez votre stand, publiez vos produits et touchez les milliers de visiteurs qui parcourent le site chaque jour."},
	"login.orgline":   {"en": "Organised by the Private Sector Federation (PSF) with the Ministry of Trade and Industry.", "rw": "Ryateguwe n'Urugaga rw'Abikorera (PSF) ku bufatanye na Minisiteri y'Ubucuruzi n'Inganda.", "fr": "Organisée par la Fédération du Secteur Privé (PSF) avec le Ministère du Commerce et de l'Industrie."},
	"login.kicker":    {"en": "Sign in", "rw": "Kwinjira", "fr": "Connexion"},
	"login.h":         {"en": "Welcome back", "rw": "Murakaza neza", "fr": "Bon retour"},
	"login.sub":       {"en": "Exhibitors and organisers use the same login.", "rw": "Abamurikabikorwa n'abateguye bakoresha uburyo bumwe bwo kwinjira.", "fr": "Exposants et organisateurs utilisent la même connexion."},
	"login.email":     {"en": "Email address", "rw": "Aderesi imeyili", "fr": "Adresse e-mail"},
	"login.password":  {"en": "Password", "rw": "Ijambo ry'ibanga", "fr": "Mot de passe"},
	"login.submit":    {"en": "Sign in", "rw": "Injira", "fr": "Se connecter"},
	"login.noacct":    {"en": "No account yet?", "rw": "Nta konti urafite?", "fr": "Pas encore de compte ?"},
	"login.reg":       {"en": "Register your stand →", "rw": "Andikisha sitandi yawe →", "fr": "Inscrivez votre stand →"},
	"login.sessions":  {"en": "Sessions expire after 30 days.", "rw": "Igihe cyo kwinjira kirangira nyuma y'iminsi 30.", "fr": "Les sessions expirent après 30 jours."},
	"login.back":      {"en": "← Back to the fair", "rw": "← Subira ku murikagurisha", "fr": "← Retour à la foire"},

	// ---- register ----
	"reg.brand_kicker": {"en": "Exhibit at the fair", "rw": "Murika mu imurikagurisha", "fr": "Exposez à la foire"},
	"reg.brand_h":      {"en": "Put your business in front of 300,000 visitors.", "rw": "Menyekanisha ubucuruzi bwawe ku bashyitsi 300.000.", "fr": "Présentez votre entreprise à 300 000 visiteurs."},
	"reg.brand_sub":    {"en": "Register your business, publish products and offers, and get discovered by visitors browsing the grounds all three weeks.", "rw": "Andikisha ubucuruzi bwawe, utangaze ibicuruzwa n'ibiciro byihariye, umenyekane ku bashyitsi mu byumweru byose bitatu.", "fr": "Inscrivez votre entreprise, publiez produits et offres, et faites-vous découvrir par les visiteurs pendant les trois semaines."},
	"reg.review":       {"en": "Listings are reviewed by the organisers before going public.", "rw": "Ibyatanzwe bisuzumwa n'abateguye mbere yo kugaragara ku rubuga.", "fr": "Les inscriptions sont vérifiées par les organisateurs avant publication."},
	"reg.kicker":       {"en": "Register", "rw": "Iyandikishe", "fr": "Inscription"},
	"reg.h":            {"en": "Create your account", "rw": "Fungura konti yawe", "fr": "Créez votre compte"},
	"reg.sub":          {"en": "For businesses exhibiting at RITF 2026.", "rw": "Ku bucuruzi bumurika muri RITF 2026.", "fr": "Pour les entreprises exposant à la RITF 2026."},
	"reg.business":     {"en": "Business name", "rw": "Izina ry'ubucuruzi", "fr": "Nom de l'entreprise"},
	"reg.business_ph":  {"en": "e.g. Question Coffee", "rw": "urugero: Question Coffee", "fr": "ex. Question Coffee"},
	"reg.contact":      {"en": "Contact name", "rw": "Izina ry'uhagarariye", "fr": "Nom du contact"},
	"reg.contact_ph":   {"en": "Who runs the stand", "rw": "Ukurikirana sitandi", "fr": "Qui gère le stand"},
	"reg.password_ph":  {"en": "Min 8 characters, letters + digits", "rw": "Byibuze inyuguti 8, inyuguti n'imibare", "fr": "Min. 8 caractères, lettres + chiffres"},
	"reg.submit":       {"en": "Create account", "rw": "Fungura konti", "fr": "Créer le compte"},
	"reg.have":         {"en": "Already have an account?", "rw": "Usanzwe ufite konti?", "fr": "Vous avez déjà un compte ?"},
	"reg.signin":       {"en": "Sign in →", "rw": "Injira →", "fr": "Se connecter →"},
	"reg.phone":        {"en": "WhatsApp / phone number", "rw": "Nimero ya WhatsApp / telefoni", "fr": "Numéro WhatsApp / téléphone"},
	"reg.phone_ph":     {"en": "e.g. 078x xxx xxx", "rw": "urugero: 078x xxx xxx", "fr": "ex. 078x xxx xxx"},
	"reg.channel":      {"en": "Where should we send your verification code?", "rw": "Kode yo kwemeza konti tuyikohereze he?", "fr": "Où devons-nous envoyer votre code de vérification ?"},
	"reg.via_email":    {"en": "By email", "rw": "Kuri imeyili", "fr": "Par e-mail"},
	"reg.via_wa":       {"en": "On WhatsApp", "rw": "Kuri WhatsApp", "fr": "Sur WhatsApp"},

	// ---- OTP verification ----
	"otp.kicker":       {"en": "Verification", "rw": "Kwemeza", "fr": "Vérification"},
	"otp.h":            {"en": "Enter your code", "rw": "Andika kode yawe", "fr": "Saisissez votre code"},
	"otp.sub":          {"en": "We sent a 6-digit code to", "rw": "Twohereje kode y'imibare 6 kuri", "fr": "Nous avons envoyé un code à 6 chiffres à"},
	"otp.sub_generic":  {"en": "We sent you a 6-digit code.", "rw": "Twaguhaye kode y'imibare 6.", "fr": "Nous vous avons envoyé un code à 6 chiffres."},
	"otp.code":         {"en": "Verification code", "rw": "Kode yo kwemeza", "fr": "Code de vérification"},
	"otp.submit":       {"en": "Verify & continue", "rw": "Emeza ukomeze", "fr": "Vérifier et continuer"},
	"otp.resend":       {"en": "Resend code", "rw": "Ongera unyohereze kode", "fr": "Renvoyer le code"},
	"otp.resend_email": {"en": "Send by email instead", "rw": "Yinyohereze kuri imeyili", "fr": "Envoyer par e-mail plutôt"},
	"otp.resend_wa":    {"en": "Send on WhatsApp instead", "rw": "Yinyohereze kuri WhatsApp", "fr": "Envoyer sur WhatsApp plutôt"},
	"otp.expires":      {"en": "The code expires after 10 minutes.", "rw": "Kode irangira nyuma y'iminota 10.", "fr": "Le code expire après 10 minutes."},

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
	"sp.kicker":   {"en": "Partners", "rw": "Abafatanyabikorwa", "fr": "Partenaires"},
	"sp.h":        {"en": "Sponsors of RITF 2026", "rw": "Abaterankunga ba RITF 2026", "fr": "Les sponsors de la RITF 2026"},
	"sp.sub":      {"en": "The organisations backing this year's fair — open a card to visit their stand.", "rw": "Imiryango itera inkunga imurikagurisha ry'uyu mwaka — kanda ku ikarita usure sitandi yabo.", "fr": "Les organisations qui soutiennent la foire cette année — ouvrez une carte pour visiter leur stand."},
	"sp.none":     {"en": "No sponsors published yet", "rw": "Nta baterankunga baratangazwa", "fr": "Aucun sponsor publié pour le moment"},
	"sp.none_sub": {"en": "Sponsors appear here once organisers approve them.", "rw": "Abaterankunga bazagaragara hano abateguye nibabemeza.", "fr": "Les sponsors apparaîtront ici une fois approuvés par les organisateurs."},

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
	"map.title":     {"en": "Floor map", "rw": "Ikarita y'ikibuga", "fr": "Plan du site"},
	"map.kicker":    {"en": "Gikondo Expo Grounds", "rw": "Ikibuga cy'imurikagurisha — Gikondo", "fr": "Site de l'expo — Gikondo"},
	"map.sub":       {"en": "Find any stand, zoom in, and tap a booth to see who's there.", "rw": "Shakisha sitandi iyo ari yo yose, wegereze, ukande kuri sitandi urebe uwariho.", "fr": "Trouvez chaque stand, zoomez et touchez un stand pour voir qui s'y trouve."},
	"map.search_ph": {"en": "Search exhibitor or booth code…", "rw": "Shakisha umumurikabikorwa cyangwa kode ya sitandi…", "fr": "Chercher un exposant ou un code de stand…"},
	"map.results":   {"en": "stands match", "rw": "sitandi zibonetse", "fr": "stands trouvés"},
	"map.no_results": {"en": "No stand matches", "rw": "Nta sitandi ibonetse", "fr": "Aucun stand trouvé"},
	"map.all_zones": {"en": "All zones", "rw": "Uduce twose", "fr": "Toutes les zones"},
	"map.occupied":  {"en": "Exhibitor", "rw": "Umumurikabikorwa", "fr": "Exposant"},
	"map.available": {"en": "Free", "rw": "Irahari", "fr": "Libre"},
	"map.reserved":  {"en": "Reserved", "rw": "Yafashwe", "fr": "Réservé"},
	"map.hint_title": {"en": "Tap a booth", "rw": "Kanda kuri sitandi", "fr": "Touchez un stand"},
	"map.hint_body": {"en": "Its exhibitor, size, and zone appear here. Pinch or scroll to zoom.", "rw": "Umumurikabikorwa wayo, ingano n'agace bizagaragara hano. Fyonda cyangwa uzunguze urebe hafi.", "fr": "L'exposant, la taille et la zone s'affichent ici. Pincez ou faites défiler pour zoomer."},
	"map.free_title": {"en": "This stand is free", "rw": "Iyi sitandi irahari", "fr": "Ce stand est libre"},
	"map.free_body": {"en": "Exhibiting at RITF 2026? Book your stand today.", "rw": "Urashaka kumurika muri RITF 2026? Fata sitandi yawe uyu munsi.", "fr": "Vous exposez à la RITF 2026 ? Réservez votre stand dès aujourd'hui."},
	"map.reserved_title": {"en": "Reserved", "rw": "Yarafashwe", "fr": "Réservé"},
	"map.reserved_body":  {"en": "This stand is being finalised. The exhibitor appears here soon.", "rw": "Iyi sitandi iri gusozwa. Umumurikabikorwa azagaragara hano vuba.", "fr": "Ce stand est en cours d'attribution. L'exposant apparaîtra ici bientôt."},
	"map.visit":     {"en": "Visit stand →", "rw": "Sura sitandi →", "fr": "Voir le stand →"},
	"map.size":      {"en": "Size", "rw": "Ingano", "fr": "Taille"},
	"map.legend_hint": {"en": "Scroll or pinch to zoom · drag to pan · tap a booth for details.", "rw": "Zunguza cyangwa ufyonde wegereze · kurura wimuke · kanda kuri sitandi urebe ibisobanuro.", "fr": "Défilez ou pincez pour zoomer · glissez pour déplacer · touchez un stand pour les détails."},
	"map.stat":       {"en": "stands on the grounds", "rw": "sitandi mu kibuga", "fr": "stands sur le site"},
	"map.stat_taken": {"en": "taken", "rw": "zafashwe", "fr": "occupés"},

	// ---- console: page titles (keys match what handlers pass) ----
	"My stand":       {"en": "My stand", "rw": "Sitandi yanjye", "fr": "Mon stand"},
	"Profile":        {"en": "Profile", "rw": "Umwirondoro", "fr": "Profil"},
	"Products":       {"en": "Products", "rw": "Ibicuruzwa", "fr": "Produits"},
	"Offers":         {"en": "Offers", "rw": "Ibiciro byihariye", "fr": "Offres"},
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
	"nav.offers":     {"en": "Offers", "rw": "Ibiciro byihariye", "fr": "Offres"},
	"nav.analytics":  {"en": "Analytics", "rw": "Imibare", "fr": "Statistiques"},
	"nav.account":    {"en": "Account", "rw": "Konti", "fr": "Compte"},
	"nav.directory":  {"en": "Directory", "rw": "Urutonde", "fr": "Annuaire"},
	"nav.programme":  {"en": "Programme", "rw": "Gahunda", "fr": "Programme"},
	"nav.overview":   {"en": "Overview", "rw": "Incamake", "fr": "Vue d'ensemble"},
	"nav.booths":     {"en": "Booths", "rw": "Sitandi", "fr": "Stands"},
	"nav.floorplan":  {"en": "Floor plan", "rw": "Igishushanyo cy'ikibuga", "fr": "Plan du site"},

	// ---- console: dashboard ----
	"dash.stand":        {"en": "Stand", "rw": "Sitandi", "fr": "Stand"},
	"dash.approved":     {"en": "Approved · visible publicly", "rw": "Byemejwe · bigaragara ku rubuga", "fr": "Approuvé · visible publiquement"},
	"dash.pending":      {"en": "Pending organiser review", "rw": "Bitegereje kwemezwa n'umuteguzi", "fr": "En attente de validation"},
	"dash.views":        {"en": "Storefront views", "rw": "Inshuro urubuga rwarebwe", "fr": "Vues de la vitrine"},
	"dash.sessions":     {"en": "Unique sessions", "rw": "Abashyitsi batandukanye", "fr": "Sessions uniques"},
	"dash.directions":   {"en": "Directions started", "rw": "Inzira zabajijwe", "fr": "Itinéraires demandés"},
	"dash.events":       {"en": "Total events", "rw": "Ibikorwa byose", "fr": "Total des interactions"},
	"dash.days30":       {"en": "30 days", "rw": "iminsi 30", "fr": "30 jours"},
	"dash.checklist":    {"en": "Setup checklist", "rw": "Intambwe zo gutangira", "fr": "Étapes de configuration"},
	"dash.checklist_sub": {"en": "Complete these to get maximum visibility", "rw": "Uzuza ibi kugira ngo ugaragare cyane", "fr": "Complétez ces étapes pour une visibilité maximale"},
	"dash.progress":     {"en": "done", "rw": "byakozwe", "fr": "terminées"},
	"dash.open":         {"en": "Open →", "rw": "Fungura →", "fr": "Ouvrir →"},
	"dash.c_tagline":    {"en": "Add a tagline", "rw": "Shyiraho interuro ngufi", "fr": "Ajoutez un slogan"},
	"dash.c_desc":       {"en": "Write a description", "rw": "Andika ibisobanuro", "fr": "Rédigez une description"},
	"dash.c_phone":      {"en": "Add a contact phone", "rw": "Shyiraho telefoni", "fr": "Ajoutez un téléphone"},
	"dash.c_logo":       {"en": "Upload your logo", "rw": "Shyiraho ikirango (logo)", "fr": "Téléversez votre logo"},
	"dash.c_socials":    {"en": "Link your social media", "rw": "Huza imbuga nkoranyambaga", "fr": "Liez vos réseaux sociaux"},
	"dash.c_products":   {"en": "Add products with prices", "rw": "Shyiraho ibicuruzwa n'ibiciro", "fr": "Ajoutez des produits avec prix"},
	"dash.c_offer":      {"en": "Publish an expo offer", "rw": "Tangaza igiciro cyihariye", "fr": "Publiez une offre"},
	"dash.c_photos":     {"en": "Add photos of your stand", "rw": "Shyiraho amafoto ya sitandi", "fr": "Ajoutez des photos de votre stand"},

	// ---- console: profile ----
	"pf.kicker":       {"en": "Public storefront", "rw": "Urubuga rwawe rusange", "fr": "Vitrine publique"},
	"pf.sub":          {"en": "These details appear on your public stand page.", "rw": "Ibi bisobanuro bigaragara ku rubuga rwa sitandi yawe.", "fr": "Ces informations apparaissent sur votre page de stand."},
	"pf.identity":     {"en": "Identity", "rw": "Umwirondoro", "fr": "Identité"},
	"pf.name":         {"en": "Business name", "rw": "Izina ry'ubucuruzi", "fr": "Nom de l'entreprise"},
	"pf.tagline":      {"en": "Tagline", "rw": "Interuro ngufi", "fr": "Slogan"},
	"pf.tagline_ph":   {"en": "One line — what makes you great", "rw": "Umurongo umwe — ikigutandukanya n'abandi", "fr": "Une ligne — ce qui vous distingue"},
	"pf.desc":         {"en": "Description", "rw": "Ibisobanuro", "fr": "Description"},
	"pf.desc_hint":    {"en": "Shown under your name on the storefront. Plain text.", "rw": "Bigaragara munsi y'izina ryawe ku rubuga. Inyandiko isanzwe.", "fr": "Affiché sous votre nom sur la vitrine. Texte simple."},
	"pf.contact":      {"en": "Contact & hours", "rw": "Aho babona n'amasaha", "fr": "Contact et horaires"},
	"pf.phone":        {"en": "Phone", "rw": "Telefoni", "fr": "Téléphone"},
	"pf.website":      {"en": "Website", "rw": "Urubuga", "fr": "Site web"},
	"pf.hours":        {"en": "Opening hours", "rw": "Amasaha y'akazi", "fr": "Heures d'ouverture"},
	"pf.hours_ph":     {"en": "Open daily 08:00–20:00", "rw": "Dufungura buri munsi 08:00–20:00", "fr": "Ouvert tous les jours 08h–20h"},
	"pf.logo":         {"en": "Logo", "rw": "Ikirango (logo)", "fr": "Logo"},
	"pf.logo_hint":    {"en": "JPG, PNG or WebP. Square works best.", "rw": "JPG, PNG cyangwa WebP. Kare ni byo byiza.", "fr": "JPG, PNG ou WebP. Le format carré est idéal."},
	"pf.logo_none":    {"en": "No logo yet", "rw": "Nta kirango kirashyirwaho", "fr": "Pas encore de logo"},
	"pf.socials":      {"en": "Social media", "rw": "Imbuga nkoranyambaga", "fr": "Réseaux sociaux"},
	"pf.socials_hint": {"en": "Paste full links (https://…). For WhatsApp, the number is enough.", "rw": "Shyiramo ihuza ryuzuye (https://…). Kuri WhatsApp, nimero irahagije.", "fr": "Collez des liens complets (https://…). Pour WhatsApp, le numéro suffit."},
	"pf.zone":         {"en": "Sub-category (zone)", "rw": "Icyiciro (agace)", "fr": "Sous-catégorie (zone)"},
	"pf.none":         {"en": "— none yet —", "rw": "— ntacyo —", "fr": "— aucune —"},
	"pf.live_note":    {"en": "Changes go live immediately after saving.", "rw": "Impinduka zihita zigaragara umaze kubika.", "fr": "Les modifications sont publiées immédiatement."},
	"pf.save":         {"en": "Save profile", "rw": "Bika umwirondoro", "fr": "Enregistrer le profil"},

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
	"of.kicker":   {"en": "Expo weeks", "rw": "Ibyumweru by'imurikagurisha", "fr": "Semaines de la foire"},
	"of.sub":      {"en": "Short lines visitors see on your storefront — a discount, a sample, a raffle.", "rw": "Interuro ngufi abashyitsi babona — igabanywa ry'igiciro, icyitegererezo, tombola.", "fr": "Phrases courtes vues par les visiteurs — une remise, un échantillon, une tombola."},
	"of.add":      {"en": "Add an offer", "rw": "Ongeraho igiciro cyihariye", "fr": "Ajouter une offre"},
	"of.ph":       {"en": "15% off all coffee this week", "rw": "Igabanywa rya 15% ku ikawa iki cyumweru", "fr": "-15 % sur le café cette semaine"},
	"of.addbtn":   {"en": "Add offer", "rw": "Ongeraho", "fr": "Ajouter"},
	"of.none":     {"en": "No offers yet", "rw": "Nta biciro byihariye birashyirwaho", "fr": "Pas encore d'offres"},
	"of.none_sub": {"en": "Add one above — offers pull passers-by to your stand.", "rw": "Ongeraho hejuru — ibiciro byihariye bikurura abashyitsi kuri sitandi yawe.", "fr": "Ajoutez-en une — les offres attirent les visiteurs vers votre stand."},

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
	"ac.del_sub":   {"en": "This permanently removes your stand, products, offers and photos. It cannot be undone.", "rw": "Ibi bisiba burundu sitandi yawe, ibicuruzwa, ibiciro byihariye n'amafoto. Ntibisubirwaho.", "fr": "Cela supprime définitivement votre stand, vos produits, offres et photos. Irréversible."},
	"ac.del_pw":    {"en": "Enter your password to continue", "rw": "Andika ijambobanga ryawe ukomeze", "fr": "Saisissez votre mot de passe pour continuer"},
	"ac.del_btn":   {"en": "Continue to verification", "rw": "Komeza ku kwemeza", "fr": "Continuer vers la vérification"},
	"ac.del_h":     {"en": "Confirm deletion", "rw": "Emeza gusiba", "fr": "Confirmer la suppression"},
	"ac.del_final": {"en": "Delete my account permanently", "rw": "Siba konti yanjye burundu", "fr": "Supprimer définitivement mon compte"},
	"ac.cancel":    {"en": "Cancel — keep my account", "rw": "Reka — ntusibe konti", "fr": "Annuler — conserver mon compte"},

	// ---- console: shared ----
	"c.delete":      {"en": "Delete", "rw": "Siba", "fr": "Supprimer"},
	"c.confirm_del": {"en": "Delete this item?", "rw": "Gusiba iki burundu?", "fr": "Supprimer cet élément ?"},
	"c.edit":        {"en": "Edit", "rw": "Hindura", "fr": "Modifier"},
	"c.save":        {"en": "Save", "rw": "Bika", "fr": "Enregistrer"},
	"c.cancel":      {"en": "Cancel", "rw": "Reka", "fr": "Annuler"},
	"c.more":        {"en": "Add more details (optional)", "rw": "Ongeraho ibisobanuro (si itegeko)", "fr": "Ajouter plus de détails (facultatif)"},
	"pr.desc":       {"en": "Description", "rw": "Ibisobanuro", "fr": "Description"},
	"pr.desc_ph":    {"en": "Sizes, materials, how it's made, delivery…", "rw": "Ingano, ibikoresho, uko bikorwa, uko bigezwa ku muguzi…", "fr": "Tailles, matériaux, fabrication, livraison…"},
	"pr.new_photo":  {"en": "Replace photo", "rw": "Simbuza ifoto", "fr": "Remplacer la photo"},
	"pr.photos":      {"en": "Photos (you can pick several)", "rw": "Amafoto (ushobora guhitamo menshi)", "fr": "Photos (plusieurs possibles)"},
	"pr.add_photos":  {"en": "Add photos", "rw": "Ongeraho amafoto", "fr": "Ajouter des photos"},
	"pr.del_photo":   {"en": "Tick a photo to remove it when you save", "rw": "Kanda ku ifoto uyisibe igihe ubitse", "fr": "Cochez une photo pour la retirer à l'enregistrement"},
	"pr.variants":    {"en": "Variations", "rw": "Ubwoko butandukanye", "fr": "Variantes"},
	"pr.variant_ph":  {"en": "Small / Red / 1kg…", "rw": "Ntoya / Umutuku / 1kg…", "fr": "Petit / Rouge / 1 kg…"},
	"pr.add_variant": {"en": "Add a variation", "rw": "Ongeraho ubwoko", "fr": "Ajouter une variante"},
	"of.details":    {"en": "More details", "rw": "Ibisobanuro birambuye", "fr": "Plus de détails"},
	"of.details_ph": {"en": "Conditions, dates, quantities…", "rw": "Amabwiriza, amatariki, ingano…", "fr": "Conditions, dates, quantités…"},

	// ---- flash messages (handlers pass the English text as the key) ----
	"Profile saved":                {"en": "Profile saved", "rw": "Umwirondoro wabitswe", "fr": "Profil enregistré"},
	"Uploaded":                     {"en": "Uploaded", "rw": "Ifoto yoherejwe", "fr": "Téléversé"},
	"Please choose a file":         {"en": "Please choose a file", "rw": "Hitamo dosiye", "fr": "Choisissez un fichier"},
	"Only JPG, PNG or WebP images": {"en": "Only JPG, PNG or WebP images", "rw": "JPG, PNG cyangwa WebP gusa", "fr": "Uniquement des images JPG, PNG ou WebP"},
	"Product name required":        {"en": "Product name required", "rw": "Izina ry'igicuruzwa rirakenewe", "fr": "Le nom du produit est requis"},
	"Password changed":             {"en": "Password changed", "rw": "Ijambobanga ryahinduwe", "fr": "Mot de passe modifié"},
	"Current password is incorrect": {"en": "Current password is incorrect", "rw": "Ijambobanga risanzwe si ryo", "fr": "Mot de passe actuel incorrect"},
	"Passwords do not match":       {"en": "Passwords do not match", "rw": "Amajambobanga ntahura", "fr": "Les mots de passe ne correspondent pas"},
	"Password must be at least 8 characters with letters and numbers": {"en": "Password must be at least 8 characters with letters and numbers", "rw": "Ijambobanga rigomba kuba nibura inyuguti 8 ririmo inyuguti n'imibare", "fr": "Le mot de passe doit contenir au moins 8 caractères, avec lettres et chiffres"},
	"Incorrect password":           {"en": "Incorrect password", "rw": "Ijambobanga si ryo", "fr": "Mot de passe incorrect"},
	"Please complete your profile": {"en": "Please complete your profile", "rw": "Uzuza umwirondoro wawe", "fr": "Veuillez compléter votre profil"},
	"Code expired — we sent a new one": {"en": "Code expired — we sent a new one", "rw": "Kode yarangiye — twakoherereje indi", "fr": "Code expiré — nous en avons renvoyé un nouveau"},
	"Wrong code":                   {"en": "Wrong code", "rw": "Kode si yo", "fr": "Code incorrect"},
	"Your account has been deleted": {"en": "Your account has been deleted", "rw": "Konti yawe yasibwe", "fr": "Votre compte a été supprimé"},
	"Saved":                        {"en": "Saved", "rw": "Byabitswe", "fr": "Enregistré"},
}
