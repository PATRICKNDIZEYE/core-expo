package handlers

import (
	"testing"

	"github.com/patrickndizeye/expo-hub/internal/domain"
)

func TestNextOnboardingStep(t *testing.T) {
	category := 7
	completeContact := domain.Exhibitor{ContactRole: "Manager", Phone: "+250788123456"}
	completeBusiness := completeContact
	completeBusiness.Description = "We make useful products."
	completeBusiness.Location = "Kigali"
	completeBusiness.SubcategoryID = &category
	user := domain.User{DisplayName: "Jean Uwimana"}

	tests := []struct {
		name     string
		exh      domain.Exhibitor
		user     domain.User
		products int
		state    domain.OnboardingState
		want     int
	}{
		{name: "missing contact stays at one", state: domain.OnboardingState{CurrentStep: 1}, want: 1},
		{name: "complete contact advances", exh: completeContact, user: user, state: domain.OnboardingState{CurrentStep: 1}, want: 2},
		{name: "complete business advances", exh: completeBusiness, user: user, state: domain.OnboardingState{CurrentStep: 2}, want: 3},
		{name: "missing logo stays at three", exh: completeBusiness, user: user, state: domain.OnboardingState{CurrentStep: 3}, want: 3},
		{name: "skipped logo advances", exh: completeBusiness, user: user, state: domain.OnboardingState{CurrentStep: 3, LogoSkipped: true}, want: 4},
		{name: "product advances to payment", products: 1, state: domain.OnboardingState{CurrentStep: 4}, want: 5},
		{name: "skipped product advances to payment", state: domain.OnboardingState{CurrentStep: 4, ProductSkipped: true}, want: 5},
		{name: "payment is final", state: domain.OnboardingState{CurrentStep: 5}, want: 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := nextOnboardingStep(tt.exh, tt.user, tt.products, tt.state); got != tt.want {
				t.Fatalf("nextOnboardingStep() = %d, want %d", got, tt.want)
			}
		})
	}
}
