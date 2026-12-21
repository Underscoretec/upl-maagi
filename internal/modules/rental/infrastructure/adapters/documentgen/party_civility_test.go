package documentgen

import (
	"testing"

	ownerDomain "maagi/internal/modules/owner/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
)

func TestRenterCivility(t *testing.T) {
	mrs := "mrs"
	person := &rentalDomain.Renter{RenterType: rentalDomain.RenterTypeIndividual, Salutation: &mrs}
	if c, r := renterCivility(person, "fr", true); c != "Mme" || r != "" {
		t.Errorf("person fr: %q %q", c, r)
	}
	if c, _ := renterCivility(person, "en", true); c != "Mrs" {
		t.Errorf("person en: %q", c)
	}
	mr := "mr"
	company := &rentalDomain.Renter{RenterType: rentalDomain.RenterTypeCompany, Salutation: &mr}
	if c, r := renterCivility(company, "fr", true); c != "" || r != "M." {
		t.Errorf("company: %q %q", c, r)
	}
	if c, r := renterCivility(&rentalDomain.Renter{}, "fr", true); c != "" || r != "" {
		t.Errorf("none: %q %q", c, r)
	}
	if c, r := renterCivility(nil, "fr", true); c != "" || r != "" {
		t.Errorf("nil: %q %q", c, r)
	}
}

func TestOwnerCivility(t *testing.T) {
	o := &ownerDomain.Owner{Salutation: "dr", ManagerSalutation: "me"}
	if c, r := ownerCivility(o, "fr", true); c != "Dr" || r != "Me" {
		t.Errorf("fr: %q %q", c, r)
	}
	if _, r := ownerCivility(o, "en", true); r != "" {
		t.Errorf("en me has no form, got %q", r)
	}
}

func TestDocumentLanguage(t *testing.T) {
	if documentLanguage(nil) != "fr" || documentLanguage(map[string]interface{}{"language": "en"}) != "en" {
		t.Error("language default/override")
	}
}

func TestCivilityHiddenWhenTheAgencyShowsNoTitles(t *testing.T) {
	mrs := "mrs"
	if c, r := renterCivility(&rentalDomain.Renter{Salutation: &mrs}, "fr", false); c != "" || r != "" {
		t.Fatalf("renter civility = %q, %q; want none", c, r)
	}
	if c, r := ownerCivility(&ownerDomain.Owner{Salutation: "mrs", ManagerSalutation: "mr"}, "fr", false); c != "" || r != "" {
		t.Fatalf("owner civility = %q, %q; want none", c, r)
	}
}
