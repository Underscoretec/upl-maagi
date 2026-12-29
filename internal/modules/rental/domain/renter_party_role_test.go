package domain

import (
	"testing"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

func TestRenterPartyRoleValidate(t *testing.T) {
	ok := RenterPartyRole{Role: RenterRoleLegalRepresentative, FullName: "  Jean   Kouassi ", Salutation: "mr"}
	ok.Normalize()
	if err := ok.Validate(false); err != nil || ok.FullName != "Jean Kouassi" || ok.VerificationStatus != RenterRepresentativeUnverified {
		t.Fatalf("an organisation's legal representative: %v %+v", err, ok)
	}
	code := func(err error) string {
		if de, isDE := err.(*sharedDomain.DomainError); isDE {
			return de.Type
		}
		return ""
	}
	if got := code(ok.Validate(true)); got != ErrCodeRenterRepresentativeRoleForPerson {
		t.Errorf("a person has no legal representative: %q", got)
	}
	for name, r := range map[string]RenterPartyRole{
		"unknown role": {Role: "payee", FullName: "X", VerificationStatus: RenterRepresentativeUnverified},
		"no name":      {Role: RenterRoleContact, VerificationStatus: RenterRepresentativeUnverified},
		"end first":    {Role: RenterRoleContact, FullName: "X", VerificationStatus: RenterRepresentativeUnverified, EffectiveFrom: ptrTime(2026, 2), EffectiveTo: ptrTime(2026, 1)},
	} {
		if got := code(r.Validate(true)); got != ErrCodeRenterRepresentativeInvalid {
			t.Errorf("%s: %q", name, got)
		}
	}
	if RenterMirrorRole(true) != RenterRoleContact || RenterMirrorRole(false) != RenterRoleLegalRepresentative {
		t.Error("mirror role: a person's contact, an organisation's legal representative")
	}
}

func ptrTime(y int, m time.Month) *time.Time {
	v := time.Date(y, m, 1, 0, 0, 0, 0, time.UTC)
	return &v
}
