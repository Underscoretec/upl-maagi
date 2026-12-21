package domain

import "testing"

func TestRenterTitledAndAddressed(t *testing.T) {
	str := func(s string) *string { return &s }
	person := &Renter{RenterType: RenterTypeIndividual, FirstName: str("Affoué"), LastName: str("Kouamé"), Salutation: str("mrs")}
	if got := person.TitledName("fr", true); got != "Mme Affoué Kouamé" {
		t.Fatalf("person titled = %q", got)
	}
	if got := person.AddressedAs("en", true); got != "Mrs Affoué Kouamé" {
		t.Fatalf("person addressed = %q", got)
	}
	if got := person.Civility("fr", true); got != "Mme" {
		t.Fatalf("person civility = %q", got)
	}

	company := &Renter{RenterType: RenterTypeCompany, CompanyName: str("INFOPIP"), ContactPersonName: str("Jean Kouassi"), Salutation: str("mr")}
	if got := company.TitledName("fr", true); got != "INFOPIP, représentée par M. Jean Kouassi" {
		t.Fatalf("company titled = %q", got)
	}
	if got := company.AddressedAs("fr", true); got != "M. Jean Kouassi" {
		t.Fatalf("company addressed = %q", got)
	}
	if got := company.Civility("fr", true); got != "" {
		t.Fatalf("company civility = %q", got)
	}
	company.ContactPersonName = nil
	if got := company.AddressedAs("fr", true); got != "INFOPIP" {
		t.Fatalf("company without contact = %q", got)
	}
}

func TestRenterNamedWithoutTitlesWhenTheAgencyShowsNone(t *testing.T) {
	mrs, mr := "mrs", "mr"
	first, last, company, contact := "Affoué", "Kouamé", "INFOPIP", "Jean Kouassi"
	person := &Renter{RenterType: RenterTypeIndividual, FirstName: &first, LastName: &last, Salutation: &mrs}
	if got := person.AddressedAs("fr", false); got != "Affoué Kouamé" {
		t.Fatalf("person = %q", got)
	}
	firm := &Renter{RenterType: RenterTypeCompany, CompanyName: &company, ContactPersonName: &contact, Salutation: &mr}
	if got := firm.TitledName("fr", false); got != "INFOPIP, représentée par Jean Kouassi" {
		t.Fatalf("company = %q", got)
	}
}
