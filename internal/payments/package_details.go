package payments

type PackageDetails struct {
	Summary    string
	Foundation string
	Includes   []string
}

func packageDetails(en, rw, fr PackageDetails) map[string]PackageDetails {
	return map[string]PackageDetails{"en": en, "rw": rw, "fr": fr}
}

var packageDetailsByCode = map[string]map[string]PackageDetails{
	"starter": packageDetails(
		PackageDetails{
			Summary: "An optional printed Digital ID desk tent that lets visitors open and save your digital business card with one scan.",
			Includes: []string{
				"Branded QR desk tent for your exhibition stand",
				"Digital business card with your logo and contact details",
				"One-scan contact saving and sharing",
				"Guest registration and visitor contact capture",
				"RWF 20,000 production cost with no VAT",
			},
		},
		PackageDetails{
			Summary: "Icyapa cya Digital ID gishyirwa kuri sitandi, gifasha abashyitsi gufungura no kubika ikarita y’ubucuruzi yawe bakoresheje scan imwe.",
			Includes: []string{
				"Icyapa cya QR gifite ikirango cyawe gishyirwa kuri sitandi",
				"Ikarita y’ubucuruzi ya digitale irimo ikirango n’aderesi zawe",
				"Kubika no gusangira aderesi ukoresheje scan imwe",
				"Kwandikisha abashyitsi no kubika aderesi zabo",
				"RWF 20,000 y’ikiguzi cyo kugikora, nta TVA",
			},
		},
		PackageDetails{
			Summary: "Un chevalet Digital ID facultatif permettant aux visiteurs d’ouvrir et d’enregistrer votre carte de visite numérique en un scan.",
			Includes: []string{
				"Chevalet QR personnalisé pour votre stand",
				"Carte de visite numérique avec logo et coordonnées",
				"Enregistrement et partage des contacts en un scan",
				"Enregistrement des visiteurs et collecte de contacts",
				"Coût de production de 20 000 RWF, sans TVA",
			},
		},
	),
	"kt_starter": packageDetails(
		PackageDetails{
			Summary: "Core YoExpoGuide visibility combined with an introductory Kigali Today media campaign.",
			Includes: []string{
				"Digital profile, catalogue, storefront and interactive map pin",
				"Digital Business Card, Guest Registration Table Tent and analytics snapshot",
				"1 KT Radio mention, 1 × 30-second jingle and 1 KigaliToday.com announcement",
				"1 complimentary YoExpoGuide offer post",
				"Pay-as-you-go media boosts and year-round post-expo listing",
				"Map placement and visitor directions",
			},
		},
		PackageDetails{
			Summary: "Kugaragara kuri YoExpoGuide bihujwe no gutangira kwamamaza mu bitangazamakuru bya Kigali Today.",
			Includes: []string{
				"Umwirondoro wa digitale, katalogi, iduka n'aho ugaragara ku ikarita",
				"Ikarita y'Ubucuruzi, icyapa cyo kwandikisha abashyitsi n'incamake y'imibare",
				"Kuvugwa 1 kuri KT Radio, jingle 1 y'amasegonda 30 n'itangazo 1 kuri KigaliToday.com",
				"Post 1 ya promosiyo kuri YoExpoGuide ku buntu",
				"Kongera kwamamaza uko wishyuye no kuguma ku rubuga nyuma ya Expo umwaka wose",
				"Aho ugaragara ku ikarita n'inzira z'abashyitsi",
			},
		},
		PackageDetails{
			Summary: "La visibilité essentielle YoExpoGuide associée à une première campagne média Kigali Today.",
			Includes: []string{
				"Profil numérique, catalogue, vitrine et repère sur la carte interactive",
				"Carte de visite numérique, présentoir visiteurs et aperçu statistique",
				"1 mention KT Radio, 1 jingle de 30 secondes et 1 annonce KigaliToday.com",
				"1 publication d’offre YoExpoGuide offerte",
				"Renforts média à la demande et présence annuelle après l’Expo",
				"Emplacement sur la carte et itinéraires visiteurs",
			},
		},
	),
	"bronze": packageDetails(
		PackageDetails{
			Summary:    "More frequent campaign exposure and stronger discovery during the fair.",
			Foundation: "Everything in Kigali Today Starter, plus:",
			Includes: []string{
				"Priority YoExpoGuide search results",
				"2 KT Radio mentions and 3 × 30-second radio jingles",
				"Up to 3 campaign posts daily during the fair",
				"Eligibility to host a Tombola Lucky Draw day",
			},
		},
		PackageDetails{
			Summary:    "Kwamamaza kenshi no kuboneka byoroshye kurushaho mu gihe cy'imurikagurisha.",
			Foundation: "Ibikubiye muri Kigali Today Starter byose, hiyongereyeho:",
			Includes: []string{
				"Kugaragara mbere mu bisubizo by'ishakisha rya YoExpoGuide",
				"Kuvugwa 2 kuri KT Radio na jingles 3 z'amasegonda 30",
				"Posts zo kwamamaza zigera kuri 3 buri munsi muri Expo",
				"Kwemererwa kwakira umunsi wa Tombola Lucky Draw",
			},
		},
		PackageDetails{
			Summary:    "Une exposition plus fréquente et une meilleure visibilité pendant la foire.",
			Foundation: "Tout ce qui est inclus dans Kigali Today Starter, plus :",
			Includes: []string{
				"Priorité dans les résultats de recherche YoExpoGuide",
				"2 mentions KT Radio et 3 jingles radio de 30 secondes",
				"Jusqu’à 3 publications de campagne par jour",
				"Éligibilité pour accueillir une journée Tombola Lucky Draw",
			},
		},
	),
	"silver": packageDetails(
		PackageDetails{
			Summary:    "A featured campaign with editorial, radio, video and social visibility.",
			Foundation: "Everything in Bronze, plus:",
			Includes: []string{
				"Featured Business Badge",
				"3 radio mentions, 4 jingles and 2 talk shows",
				"1 KTPress and 1 KigaliToday sponsored article",
				"4 social posters and 1 promotional video daily",
				"Social amplification, performance report and up to 5 posts daily",
				"1 guaranteed Tombola day with push notification",
			},
		},
		PackageDetails{
			Summary:    "Kwamamaza kwihariye harimo inkuru, radiyo, video n'imbuga nkoranyambaga.",
			Foundation: "Ibikubiye muri Bronze byose, hiyongereyeho:",
			Includes: []string{
				"Ikimenyetso cya Featured Business",
				"Kuvugwa 3 kuri radiyo, jingles 4 n'ibiganiro 2",
				"Inkuru yishyuwe 1 kuri KTPress n'indi 1 kuri KigaliToday",
				"Posters 4 na video 1 yamamaza buri munsi",
				"Gukwirakwiza ku mbuga, raporo n'ama-posts agera kuri 5 buri munsi",
				"Umunsi 1 wa Tombola wemejwe hamwe na push notification",
			},
		},
		PackageDetails{
			Summary:    "Une campagne mise en avant avec visibilité éditoriale, radio, vidéo et sociale.",
			Foundation: "Tout ce qui est inclus dans Bronze, plus :",
			Includes: []string{
				"Badge Entreprise en vedette",
				"3 mentions radio, 4 jingles et 2 émissions",
				"1 article sponsorisé KTPress et 1 article KigaliToday",
				"4 visuels sociaux et 1 vidéo promotionnelle par jour",
				"Amplification sociale, rapport et jusqu’à 5 publications par jour",
				"1 journée Tombola garantie avec notification push",
			},
		},
	),
	"gold": packageDetails(
		PackageDetails{
			Summary:    "Premium campaign priority with executive coverage and concentrated product exposure.",
			Foundation: "Everything in Silver, plus:",
			Includes: []string{
				"4 radio mentions, 5 jingles and 3 talk shows",
				"2 KTPress and 2 KigaliToday articles, 5 posters and up to 4 promotional videos",
				"YouTube live, CEO interview and daily coverage priority",
				"Featured YoExpoGuide logo placement — limited to 10 campaign slots",
				"3 Product of the Day features and 2 guaranteed Tombola days",
				"Pinned updates and up to 8 campaign posts daily",
			},
		},
		PackageDetails{
			Summary:    "Kwamamaza ku rwego rwo hejuru, inkuru z'abayobozi no kugaragaza ibicuruzwa.",
			Foundation: "Ibikubiye muri Silver byose, hiyongereyeho:",
			Includes: []string{
				"Kuvugwa 4 kuri radiyo, jingles 5 n'ibiganiro 3",
				"Inkuru 2 kuri KTPress na 2 kuri KigaliToday, posters 5 na videos zigera kuri 4",
				"YouTube live, ikiganiro na CEO no guhabwa umwanya wa mbere",
				"Logo igaragara cyane kuri YoExpoGuide — imyanya 10 gusa",
				"Kugaragara 3 nka Product of the Day n'iminsi 2 ya Tombola",
				"Updates zimanitse hejuru na posts zigera kuri 8 buri munsi",
			},
		},
		PackageDetails{
			Summary:    "Une campagne premium prioritaire avec couverture dirigeante et forte exposition produit.",
			Foundation: "Tout ce qui est inclus dans Silver, plus :",
			Includes: []string{
				"4 mentions radio, 5 jingles et 3 émissions",
				"2 articles KTPress et 2 KigaliToday, 5 visuels et jusqu’à 4 vidéos",
				"Direct YouTube, interview du CEO et priorité quotidienne",
				"Logo mis en avant sur YoExpoGuide — limité à 10 places",
				"3 mises en avant Produit du jour et 2 journées Tombola",
				"Actualités épinglées et jusqu’à 8 publications par jour",
			},
		},
	),
	"platinum": packageDetails(
		PackageDetails{
			Summary:    "Corporate-scale production, broadcast reach and hands-on campaign support.",
			Foundation: "Everything in Gold, plus:",
			Includes: []string{
				"6 radio mentions, 6 jingles and 4 talk shows",
				"3 KTPress and 3 KigaliToday articles, 7 posters and up to 6 promotional videos",
				"2 professional videos, 2 YouTube lives and 2 executive interviews",
				"Guaranteed featured YoExpoGuide visibility and creative-production credit",
				"3 Product of the Day features and 5 Tombola days with Grand Partner badge",
				"2 broadcast pushes, dedicated account manager and on-stand support",
				"Up to 10 campaign posts daily",
			},
		},
		PackageDetails{
			Summary:    "Kwamamaza ku rwego rw'ikigo, gutambutsa amakuru henshi n'ubufasha bwihariye.",
			Foundation: "Ibikubiye muri Gold byose, hiyongereyeho:",
			Includes: []string{
				"Kuvugwa 6 kuri radiyo, jingles 6 n'ibiganiro 4",
				"Inkuru 3 kuri KTPress na 3 kuri KigaliToday, posters 7 na videos zigera kuri 6",
				"Videos 2 z'umwuga, YouTube lives 2 n'ibiganiro 2 n'abayobozi",
				"Kugaragara cyane kuri YoExpoGuide byemejwe no gukora ibihangano",
				"Product of the Day 3 n'iminsi 5 ya Tombola hamwe na Grand Partner badge",
				"Broadcast pushes 2, umuyobozi wa konti n'ubufasha kuri stand",
				"Posts zo kwamamaza zigera kuri 10 buri munsi",
			},
		},
		PackageDetails{
			Summary:    "Une production d’entreprise, une large diffusion et un accompagnement dédié.",
			Foundation: "Tout ce qui est inclus dans Gold, plus :",
			Includes: []string{
				"6 mentions radio, 6 jingles et 4 émissions",
				"3 articles KTPress et 3 KigaliToday, 7 visuels et jusqu’à 6 vidéos",
				"2 vidéos professionnelles, 2 directs YouTube et 2 interviews",
				"Visibilité YoExpoGuide garantie et crédit de production créative",
				"3 Produits du jour et 5 journées Tombola avec badge Grand Partenaire",
				"2 campagnes push, gestionnaire dédié et assistance sur le stand",
				"Jusqu’à 10 publications de campagne par jour",
			},
		},
	),
	"title": packageDetails(
		PackageDetails{
			Summary:    "The highest campaign position with title association and first access to premium opportunities.",
			Foundation: "Everything in Platinum, plus:",
			Includes: []string{
				"Top-tier placement across YoExpoGuide and Kigali Today campaign surfaces",
				"First choice of Product of the Day slots",
				"Naming rights on the YoExpoGuide Tombola Lucky Draw",
				"Weekly exclusive advertorial throughout the fair",
				"Dedicated media personnel assigned to your stand",
			},
		},
		PackageDetails{
			Summary:    "Urwego rwo hejuru rw'ubukangurambaga no guhitamo mbere amahirwe yihariye.",
			Foundation: "Ibikubiye muri Platinum byose, hiyongereyeho:",
			Includes: []string{
				"Kugaragara ku rwego rwo hejuru kuri YoExpoGuide na Kigali Today",
				"Guhitamo mbere imyanya ya Product of the Day",
				"Uburenganzira bwo kwita izina YoExpoGuide Tombola Lucky Draw",
				"Inkuru yihariye yo kwamamaza buri cyumweru muri Expo",
				"Umunyamakuru wihariye ushinzwe stand yawe",
			},
		},
		PackageDetails{
			Summary:    "Le niveau de campagne le plus élevé avec accès prioritaire aux opportunités premium.",
			Foundation: "Tout ce qui est inclus dans Platinum, plus :",
			Includes: []string{
				"Placement prioritaire sur YoExpoGuide et Kigali Today",
				"Premier choix des créneaux Produit du jour",
				"Droits de dénomination du YoExpoGuide Tombola Lucky Draw",
				"Publireportage exclusif chaque semaine pendant la foire",
				"Personnel média dédié affecté à votre stand",
			},
		},
	),
}

func init() {
	for i := range RITFPackages {
		RITFPackages[i].Details = packageDetailsByCode[RITFPackages[i].Code]
	}
}
