package domain

import (
	"testing"
	"time"
)

func TestPartyRoleValidate(t *testing.T) {
	ok := PartyRole{Role: RoleLegalRepresentative, FullName: "  Jean   Kouassi ", Salutation: "mr"}
	ok.Normalize()
	if ok.FullName != "Jean Kouassi" || ok.VerificationStatus != RepresentativeUnverified {
		t.Fatalf("normalized: %+v", ok)
	}
	if err := ok.Validate(false); err != nil {
		t.Fatalf("an organisation's legal representative is valid: %v", err)
	}
	if err := ok.Validate(true); err == nil {
		t.Fatal("a natural person has no legal representative")
	}
	contact := PartyRole{Role: RoleContact, FullName: "Awa"}
	contact.Normalize()
	if err := contact.Validate(true); err != nil {
		t.Fatalf("a natural person may have a contact: %v", err)
	}
	from, to := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	for name, p := range map[string]PartyRole{
		"unknown role":  {Role: "boss", FullName: "X"},
		"no name":       {Role: RoleContact, FullName: " "},
		"bad title":     {Role: RoleContact, FullName: "X", Salutation: "sir"},
		"dates reverse": {Role: RoleContact, FullName: "X", EffectiveFrom: &from, EffectiveTo: &to},
		"bad status":    {Role: RoleContact, FullName: "X", VerificationStatus: "maybe"},
	} {
		p.Normalize()
		if p.Validate(false) == nil {
			t.Errorf("%s should be refused", name)
		}
	}
	if MirrorRole(true) != RoleContact || MirrorRole(false) != RoleLegalRepresentative {
		t.Error("the mirror role is the contact of a person, the legal representative of an organisation")
	}
	ended := PartyRole{EffectiveTo: &to}
	if ended.Active(from) || !ended.Active(to) {
		t.Error("a role is active until its end date included")
	}
}
