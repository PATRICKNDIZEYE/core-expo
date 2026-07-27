package handlers

const (
	cardSlugMinLength = 3
	cardSlugMaxLength = 64
)

// These names belong to Expo Hub itself and cannot be used by a public card.
var reservedCardSlugs = map[string]struct{}{
	"a": {}, "admin": {}, "api": {}, "choose": {}, "deal": {}, "draw": {},
	"edupoto": {}, "favicon-ico": {}, "healthz": {}, "login": {}, "logout": {},
	"my": {}, "register": {}, "ritf": {}, "static": {}, "uploads": {},
	"vcard": {}, "verify": {},
}

func normalizeCardSlug(raw string) (string, bool) {
	slug := slugify(raw)
	if len(slug) < cardSlugMinLength || len(slug) > cardSlugMaxLength {
		return "", false
	}
	if _, reserved := reservedCardSlugs[slug]; reserved {
		return "", false
	}
	return slug, true
}
