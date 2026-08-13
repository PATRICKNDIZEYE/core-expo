package payments

// ExhibitorPackage is a server-priced RITF visibility package. Browser-submitted
// amounts are ignored; handlers resolve the selected code through this catalog.
type ExhibitorPackage struct {
	Code      string
	Name      string
	PriceRWF  int64
	PriceFmt  string
	VATRate   int64
	VATRWF    int64
	VATFmt    string
	AmountRWF int64
	AmountFmt string
	Summary   string
	Featured  bool
	Details   map[string]PackageDetails
}

var RITFPackages = []ExhibitorPackage{
	{Code: "starter", Name: "Digital Business Card", PriceRWF: 20000, PriceFmt: "20,000", AmountRWF: 20000, AmountFmt: "20,000", Summary: "Optional Digital ID desk tent with your business card QR code. No VAT is added."},
	{Code: "kt_starter", Name: "Kigali Today Starter", PriceRWF: 1000000, PriceFmt: "1,000,000", AmountRWF: 1000000, AmountFmt: "1,000,000", Summary: "KT Radio mention, 30-second jingle, KigaliToday announcement, offer post and media visibility."},
	{Code: "bronze", Name: "Bronze", PriceRWF: 1500000, PriceFmt: "1,500,000", AmountRWF: 1500000, AmountFmt: "1,500,000", Summary: "Priority discovery, radio visibility, daily updates and Tombola eligibility."},
	{Code: "silver", Name: "Silver", PriceRWF: 2500000, PriceFmt: "2,500,000", AmountRWF: 2500000, AmountFmt: "2,500,000", Summary: "Featured badge, sponsored articles, daily video and one guaranteed Tombola day.", Featured: true},
	{Code: "gold", Name: "Gold", PriceRWF: 3500000, PriceFmt: "3,500,000", AmountRWF: 3500000, AmountFmt: "3,500,000", Summary: "Featured YoExpoGuide logo placement, executive media and three Product of the Day features."},
	{Code: "platinum", Name: "Platinum", PriceRWF: 5000000, PriceFmt: "5,000,000", AmountRWF: 5000000, AmountFmt: "5,000,000", Summary: "Corporate campaign coverage, five Tombola days and a dedicated account team."},
	{Code: "title", Name: "YoExpoGuide Title Visibility", PriceRWF: 8000000, PriceFmt: "8,000,000", AmountRWF: 8000000, AmountFmt: "8,000,000", Summary: "Top-tier YoExpoGuide and media placement, campaign naming rights and first choice of premium slots."},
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
