package payments

// ExhibitorPackage is a server-priced RITF visibility package. Browser-submitted
// amounts are ignored; handlers resolve the selected code through this catalog.
type ExhibitorPackage struct {
	Code      string
	Name      string
	AmountRWF int64
	AmountFmt string
	Summary   string
	Featured  bool
}

var RITFPackages = []ExhibitorPackage{
	{Code: "starter", Name: "YoExpoGuide Visibility Starter", AmountRWF: 50000, AmountFmt: "50,000", Summary: "YoExpoGuide business listing, digital storefront, confirmed map placement, business card and visitor analytics. No RITF registration or stand allocation."},
	{Code: "kt_starter", Name: "Kigali Today Starter", AmountRWF: 1000000, AmountFmt: "1,000,000", Summary: "KT Radio mention, 30-second jingle, KigaliToday announcement, offer post and media visibility."},
	{Code: "bronze", Name: "Bronze", AmountRWF: 1500000, AmountFmt: "1,500,000", Summary: "Priority discovery, radio visibility, daily updates and Tombola eligibility."},
	{Code: "silver", Name: "Silver", AmountRWF: 2500000, AmountFmt: "2,500,000", Summary: "Featured badge, sponsored articles, daily video and one guaranteed Tombola day.", Featured: true},
	{Code: "gold", Name: "Gold", AmountRWF: 3500000, AmountFmt: "3,500,000", Summary: "Featured YoExpoGuide logo placement, executive media and three Product of the Day features."},
	{Code: "platinum", Name: "Platinum", AmountRWF: 5000000, AmountFmt: "5,000,000", Summary: "Corporate campaign coverage, five Tombola days and a dedicated account team."},
	{Code: "title", Name: "YoExpoGuide Title Visibility", AmountRWF: 8000000, AmountFmt: "8,000,000", Summary: "Top-tier YoExpoGuide and media placement, campaign naming rights and first choice of premium slots."},
}

func RITFPackage(code string) (ExhibitorPackage, bool) {
	for _, pkg := range RITFPackages {
		if pkg.Code == code {
			return pkg, true
		}
	}
	return ExhibitorPackage{}, false
}

func PackageName(code string) string {
	if pkg, ok := RITFPackage(code); ok {
		return pkg.Name
	}
	if code == "legacy_weekly" {
		return "Legacy weekly access"
	}
	return "Standard"
}
