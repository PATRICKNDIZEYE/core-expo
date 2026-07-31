package db

import "github.com/jackc/pgx/v5/pgxpool"

// Deps aggregates every repository so the HTTP layer takes a single dependency.
// This keeps handler function signatures small and testing straightforward.
type Deps struct {
	Pool          *pgxpool.Pool
	Users         *UserRepo
	Sessions      *SessionRepo
	Venue         *VenueRepo
	Exhibitors    *ExhibitorRepo
	Analytics     *AnalyticsRepo
	OTP           *OTPRepo
	Program       *ProgramRepo
	Payments      *PaymentRepo
	Expos         *ExpoRepo
	Leads         *LeadRepo
	DealDrafts    *DealDraftRepo
	DealBoosts    *DealBoostRepo
	Draw          *DrawRepo
	Onboarding    *OnboardingRepo
	Referrals     *ReferralRepo
	BusinessCards *BusinessCardRepo
}

func NewDeps(pool *pgxpool.Pool) *Deps {
	return &Deps{
		Pool:          pool,
		Users:         NewUserRepo(pool),
		Sessions:      NewSessionRepo(pool),
		Venue:         NewVenueRepo(pool),
		Exhibitors:    NewExhibitorRepo(pool),
		Analytics:     NewAnalyticsRepo(pool),
		OTP:           NewOTPRepo(pool),
		Program:       NewProgramRepo(pool),
		Payments:      NewPaymentRepo(pool),
		Expos:         NewExpoRepo(pool),
		Leads:         NewLeadRepo(pool),
		DealDrafts:    NewDealDraftRepo(pool),
		DealBoosts:    NewDealBoostRepo(pool),
		Draw:          NewDrawRepo(pool),
		Onboarding:    NewOnboardingRepo(pool),
		Referrals:     NewReferralRepo(pool),
		BusinessCards: NewBusinessCardRepo(pool),
	}
}

// Close terminates the connection pool.
func (d *Deps) Close() { d.Pool.Close() }
