package domain

import "testing"

func TestOwnerTitledAndAddressed(t *testing.T) {
	person := &Owner{OwnerType: string(OwnerTypeIndividual), FirstName: "Néné", LastName: "Balde", Salutation: "mrs"}
	if got := person.TitledName("fr", true); got != "Mme Néné Balde" {
		t.Fatalf("person titled = %q", got)
	}
	if got := person.AddressedAs("fr", true); got != "Mme Néné Balde" {
		t.Fatalf("person addressed = %q", got)
	}

	company := &Owner{OwnerType: string(OwnerTypeCompany), CompanyName: "SCI Les Palmiers", ManagerName: "Jean Kouassi", ManagerSalutation: "mr", Salutation: "mrs"}
	if got := company.TitledName("en", true); got != "SCI Les Palmiers, represented by Mr Jean Kouassi" {
		t.Fatalf("company titled = %q", got)
	}
	if got := company.AddressedAs("fr", true); got != "M. Jean Kouassi" {
		t.Fatalf("company addressed = %q", got)
	}
	if got := company.Civility("fr", true); got != "" {
		t.Fatalf("company civility = %q", got)
	}
	company.ManagerName = ""
	if got := company.AddressedAs("fr", true); got != "SCI Les Palmiers" {
		t.Fatalf("company without manager = %q", got)
	}
}

func TestOwnerNamedWithoutTitlesWhenTheAgencyShowsNone(t *testing.T) {
	person := &Owner{OwnerType: string(OwnerTypeIndividual), FirstName: "Néné", LastName: "Balde", Salutation: "mrs"}
	if got := person.TitledName("fr", false); got != "Néné Balde" {
		t.Fatalf("person = %q", got)
	}
	if got := person.Civility("fr", false); got != "" {
		t.Fatalf("civility = %q", got)
	}
}
