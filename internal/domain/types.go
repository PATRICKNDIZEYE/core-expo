// Package domain holds the persistent data types shared across repos, services
// and templates. These are hand-written to mirror the SQL schema in
// db/migrations/00001_init.sql.
package domain

import (
	"time"

	"github.com/google/uuid"
)

// User roles.
const (
	RoleAdmin     = "admin"
	RoleExhibitor = "exhibitor"
	RoleKT        = "kt"
)

// Expo is one fair hosted on the platform (RITF, AgriShow, …). ID doubles as
// the URL slug: /{expo}/map. Dates are nil until the organiser announces them.
type Expo struct {
	ID              string
	Name            string
	ShortName       string
	Tagline         string
	Venue           string
	MapsQuery       string
	StartsOn        *time.Time
	EndsOn          *time.Time
	FeeRWF          int64
	RefPrefix       string
	Active          bool
	DisplayOrder    int
	WidgetEnabled   bool
	WidgetIntroMode string
	WidgetTargetURL string
	WidgetLabelRW   string
	WidgetLabelEN   string
	WidgetLabelFR   string
}

type User struct {
	ID           uuid.UUID
	Email        string
	PasswordHash string
	Role         string
	DisplayName  string
	Phone        *string
	Country      string // ISO 3166-1 alpha-2
	VerifiedAt   *time.Time
	CreatedAt    time.Time
	LastLoginAt  *time.Time
}

// OTPCode is one pending verification code (only the hash is stored).
type OTPCode struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	CodeHash    []byte
	Channel     string // "email" | "whatsapp"
	Destination string
	Attempts    int
	ExpiresAt   time.Time
	CreatedAt   time.Time
}

type Session struct {
	TokenHash []byte
	UserID    uuid.UUID
	CSRF      string
	ExpiresAt time.Time
	// Denormalised from User for the request context.
	Email       string
	Role        string
	DisplayName string
}

// Payment is one collection attempt for a YoExpoGuide visibility package.
// Status follows the gateway lifecycle: PENDING -> SUCCESS | FAILED.
type Payment struct {
	ID           uuid.UUID
	UserID       uuid.UUID
	ExpoID       string
	ExhibitorID  *uuid.UUID
	BoostOrderID *uuid.UUID
	Amount       int64 // whole RWF
	PackageCode  string
	Currency     string
	Method       string // "momo" | "cc"
	MSISDN       string
	RefID        string // gateway reference, used for status checks
	TID          string
	CustomerRef  string // our reference, sent to the gateway
	Status       string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Zone struct {
	ID           string
	Name         string
	Color        string
	DisplayOrder int
}

type Category struct {
	ID   int
	Name string
	Slug string
}

type Subcategory struct {
	ID           int
	ZoneID       string
	CategoryID   int
	Slug         string
	Label        string
	Keyword      string
	CategoryName string // joined
}

type Booth struct {
	ID          int
	Code        string
	ZoneID      string
	RowNum      int
	SeatNum     int
	X0, Y0      float64
	X1, Y1      float64
	DoorX       float64
	DoorY       float64
	Status      string
	CreatedAt   time.Time
	ExhibitorID *uuid.UUID // NULL when unassigned
}

type Exhibitor struct {
	ID                   uuid.UUID
	UserID               uuid.UUID
	ExpoID               string
	Name                 string
	Slug                 string
	YoInfoBusinessNumber *int
	ContactRole          string
	SubcategoryID        *int
	Tagline              string
	Description          string
	LogoURL              string
	Phone                string
	Hours                string
	Location             string
	Website              string
	Instagram            string
	Facebook             string
	X                    string
	TikTok               string
	WhatsApp             string
	ApprovedAt           *time.Time
	SubmittedAt          time.Time
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

// OnboardingState persists the exhibitor's guided first-login progress.
type OnboardingState struct {
	ExhibitorID         uuid.UUID
	CurrentStep         int
	LogoSkipped         bool
	ProductSkipped      bool
	SelectedPackageCode string
	CompletedAt         *time.Time
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

// RegistrationAgent is a field representative who helped an exhibitor
// register. Code is the public zero-padded form of ID (001, 002, …).
type RegistrationAgent struct {
	ID        int64
	Code      string
	ExpoID    string
	Name      string
	Phone     string
	Active    bool
	CreatedAt time.Time
}

type RegistrationAgentReport struct {
	RegistrationAgent
	Registrations int64
	Paid          int64
	CollectedRWF  int64
}

// PublicExhibitor is the joined shape returned to visitors.
type PublicExhibitor struct {
	Exhibitor
	BoothCode        string
	ZoneID           string
	SubcategoryLabel string
	CategoryName     string
	CategoryID       int
}

type Product struct {
	ID          int
	ExhibitorID uuid.UUID
	Name        string
	Description string
	PriceCents  *int64
	Currency    string
	SortOrder   int
	CreatedAt   time.Time

	Images   []ProductImage
	Variants []ProductVariant
}

type ProductImage struct {
	ID        int
	ProductID int
	URL       string
	SortOrder int
}

type ProductVariant struct {
	ID         int
	ProductID  int
	Label      string
	PriceCents *int64
	SortOrder  int
}

type Offer struct {
	ID          int
	ExhibitorID uuid.UUID
	Body        string
	Details     string
	ImageURL    string
	Badge       string
	Accent      string
	ValidUntil  *time.Time
	HiddenAt    *time.Time
	SortOrder   int
	CreatedAt   time.Time
}

// DealDraft is an offer composed before a YoExpoGuide visibility account
// exists. It remains private until account creation attaches it to an offer
// and the exhibitor's normal visibility payment has activated the profile.
type DealDraft struct {
	Token              uuid.UUID
	ExpoID             string
	BusinessName       string
	Body               string
	Details            string
	ImageURL           string
	Badge              string
	Accent             string
	ValidUntil         *time.Time
	ClaimedExhibitorID *uuid.UUID
	ClaimedAt          *time.Time
	CreatedAt          time.Time
	ExpiresAt          time.Time
	BoostChannels      []string
}

// DealBoostOrder is a frozen quote for paid distribution of one QR-funnel
// deal. The selected channels and prices never change after the draft is
// submitted, which keeps payment reconciliation and KT fulfilment auditable.
type DealBoostOrder struct {
	ID               uuid.UUID
	DraftToken       uuid.UUID
	ExpoID           string
	SubscriberUserID *uuid.UUID
	OfferID          *int
	Channels         []string
	SubtotalRWF      int64
	DiscountPercent  int
	DiscountRWF      int64
	TotalRWF         int64
	PaymentStatus    string
	FulfilmentStatus string
	CreatedAt        time.Time
	UpdatedAt        time.Time
	PaidAt           *time.Time
	ScheduledFor     *time.Time
	InternalNote     string
	PublicationURL   string
	LastHandledBy    *uuid.UUID
}

// DealBoostEvent is the immutable operating history of a KT media request.
type DealBoostEvent struct {
	ID             int64
	OrderID        uuid.UUID
	ActorUserID    *uuid.UUID
	FromStatus     string
	ToStatus       string
	Note           string
	PublicationURL string
	CreatedAt      time.Time
}

// DealBoostPayment is one gateway attempt for a boost order. Orders can be
// retried after a failed/expired prompt while retaining every attempt.
type DealBoostPayment struct {
	ID          uuid.UUID
	OrderID     uuid.UUID
	AmountRWF   int64
	Currency    string
	Method      string
	PayerName   string
	PayerEmail  string
	MSISDN      string
	RefID       string
	TID         string
	CustomerRef string
	Status      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type ExhibitorImage struct {
	ID          int
	ExhibitorID uuid.UUID
	URL         string
	Alt         string
	SortOrder   int
	CreatedAt   time.Time
}

// Lead is a visitor who chose to share their details with an exhibitor
// (captured from the public stand profile in the guide app).
type Lead struct {
	ID          int64
	ExpoID      string
	ExhibitorID uuid.UUID
	Name        string
	Phone       string
	Email       string
	Intent      string
	Note        string
	CreatedAt   time.Time
}

// PublicOffer is an offer joined with the publishing exhibitor, as exposed on
// the public yoInfo feed: only approved exhibitors appear.
type PublicOffer struct {
	ID          int
	Body        string
	Details     string
	Badge       string
	Accent      string
	ValidUntil  *time.Time
	CreatedAt   time.Time
	ExhibitorID uuid.UUID
	Exhibitor   string
	Slug        string
	Tagline     string
	LogoURL     string
	ImageURL    string
	BoothCode   string
	// Public contact channels, used to reach exhibitors who have no stand to
	// send a visitor to. Empty for exhibitors who published none.
	WhatsApp string
	Phone    string
	Website  string
}

// YoInfoNews is organiser-published editorial content in the visitor feed.
// Unlike an exhibitor offer it links to a source article, not a stand.
type YoInfoNews struct {
	ID          uuid.UUID
	ExpoID      string
	Title       string
	Summary     string
	Body        string
	ImageURL    string
	Tag         string
	SourceName  string
	SourceURL   string
	IsPublished bool
	PublishedAt time.Time
	CreatedBy   *uuid.UUID
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Sponsor is an organisation backing the fair (tiered). Independent of the
// exhibitor lifecycle — ExhibitorID links to a stand when the sponsor also
// exhibits.
type Sponsor struct {
	ID           uuid.UUID
	ExpoID       string
	Name         string
	Tier         string // title | platinum | gold | silver | partner | institutional
	LogoURL      string
	Website      string
	Blurb        string
	ExhibitorID  *uuid.UUID
	DisplayOrder int
	IsActive     bool
	CreatedAt    time.Time

	// ExhibitorSlug is joined in for linking to the stand, when assigned.
	ExhibitorSlug *string
}

// Promotion is a time-boxed placement bought by an approved exhibitor
// ("promoted shop"). Visibility ends with the window.
type Promotion struct {
	ID          uuid.UUID
	ExpoID      string
	ExhibitorID uuid.UUID
	Slot        string // home_hero | featured | category_top
	StartsAt    time.Time
	EndsAt      time.Time
	CreatedAt   time.Time

	// Joined for the admin list.
	ExhibitorName string
	ExhibitorSlug string
}

// FeaturedProduct is an organiser-curated daily catalogue spotlight. Public
// reads only return rows whose exhibitor is approved and assigned to a booth.
// The joined fields keep both the admin preview and the guide API self-contained.
type FeaturedProduct struct {
	ID          int64
	ExpoID      string
	ProductID   int
	FeatureDate time.Time
	Eyebrow     string
	Note        string
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time

	ProductName        string
	ProductDescription string
	PriceCents         *int64
	Currency           string
	ImageURL           string
	ExhibitorID        uuid.UUID
	ExhibitorName      string
	ExhibitorSlug      string
	BoothCode          string
}

// FeaturedProductChoice is one approved, mapped catalogue product that an
// organiser may schedule as Product of the Day.
type FeaturedProductChoice struct {
	ProductID     int
	ProductName   string
	ImageURL      string
	ExhibitorName string
	BoothCode     string
}

// ProgramEvent is an entry in the fair programme (forums, launches, B2B…).
// Capacity 0 means unlimited; EntryFeeCents nil means free with gate entry.
type ProgramEvent struct {
	ID              uuid.UUID
	ExpoID          string
	Slug            string
	Title           string
	Kind            string // ceremony | forum | workshop | launch | b2b | entertainment
	Description     string
	Venue           string
	StartsAt        time.Time
	EndsAt          time.Time
	Capacity        int
	Audience        string // all | trade | vip | youth
	EntryFeeCents   *int64
	HostExhibitorID *uuid.UUID
	ImageURL        string
	IsPublished     bool
	CreatedAt       time.Time

	// Registered is the current registration count (joined in list queries).
	Registered int
}

// ProgramRegistration is one public sign-up for a capped programme session.
type ProgramRegistration struct {
	ID        uuid.UUID
	EventID   uuid.UUID
	Name      string
	Email     string
	CreatedAt time.Time
}

// Event is the analytics firehose row.
type Event struct {
	ID          int64
	Kind        string
	SessionHash []byte
	ExpoID      *string
	ExhibitorID *uuid.UUID
	BoothCode   *string
	CategoryID  *int
	Meta        map[string]any
	OccurredAt  time.Time
	NetworkHash []byte
	DeviceType  string
	OSFamily    string
	Browser     string
	Source      string
}
