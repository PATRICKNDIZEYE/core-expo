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
)

type User struct {
	ID           uuid.UUID
	Email        string
	PasswordHash string
	Role         string
	DisplayName  string
	Phone        *string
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
	ID             uuid.UUID
	UserID         uuid.UUID
	Name           string
	Slug           string
	SubcategoryID  *int
	Tagline        string
	Description    string
	LogoURL        string
	Phone          string
	Hours          string
	Website        string
	Instagram      string
	Facebook       string
	X              string
	TikTok         string
	WhatsApp       string
	ApprovedAt     *time.Time
	SubmittedAt    time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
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
	ID           int
	ExhibitorID  uuid.UUID
	Name         string
	Description  string
	PriceCents   *int64
	Currency     string
	SortOrder    int
	CreatedAt    time.Time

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
	SortOrder   int
	CreatedAt   time.Time
}

type ExhibitorImage struct {
	ID          int
	ExhibitorID uuid.UUID
	URL         string
	Alt         string
	SortOrder   int
	CreatedAt   time.Time
}

// Event is the analytics firehose row.
type Event struct {
	ID          int64
	Kind        string
	SessionHash []byte
	ExhibitorID *uuid.UUID
	BoothCode   *string
	CategoryID  *int
	Meta        map[string]any
	OccurredAt  time.Time
}
