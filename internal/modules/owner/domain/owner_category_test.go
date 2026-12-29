package domain

import "testing"

// Owner categories (onboarding redesign O1): a sole proprietor is a person, every other category an
// organisation; the kept categories still validate.
func TestOwnerCategories(t *testing.T) {
	sole := &Owner{OwnerType: string(OwnerTypeIndividualEnterprise), FirstName: "Awa", LastName: "Koné", CompanyName: "Ets Koné", Salutation: "mrs", Email: "awa@x.test"}
	if err := sole.Validate(); err != nil {
		t.Fatalf("a sole proprietor with names is valid: %v", err)
	}
	if !sole.IsPerson() || sole.GetFullName() != "Awa Koné" {
		t.Fatalf("a sole proprietor is named like a person, got %q", sole.GetFullName())
	}
	if got := sole.TitledName("fr", true); got != "Mme Awa Koné" {
		t.Fatalf("a sole proprietor carries their own title, got %q", got)
	}
	sole.FirstName = ""
	if sole.Validate() == nil {
		t.Fatal("a sole proprietor needs a first name")
	}

	ngo := &Owner{OwnerType: string(OwnerTypeNonprofit), Email: "ong@x.test"}
	if ngo.Validate() == nil {
		t.Fatal("an organisation needs its company name")
	}
	ngo.CompanyName = "ONG Espoir"
	if err := ngo.Validate(); err != nil || ngo.IsPerson() || ngo.GetFullName() != "ONG Espoir" {
		t.Fatalf("an association is an organisation named by its company name: %v %q", err, ngo.GetFullName())
	}

	for _, kept := range []OwnerType{OwnerTypeTrust, OwnerTypePartnership} {
		o := &Owner{OwnerType: string(kept), CompanyName: "Fiducie X", Email: "f@x.test"}
		if err := o.Validate(); err != nil || o.GetFullName() != "Fiducie X" {
			t.Fatalf("%s stays valid and is named by its company name: %v %q", kept, err, o.GetFullName())
		}
	}
	if err := (&Owner{OwnerType: "association", CompanyName: "X", Email: "a@x.test"}).Validate(); err == nil {
		t.Fatal("an old renter code is not an owner category")
	}
}
