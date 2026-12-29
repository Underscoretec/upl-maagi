package services

import (
	"testing"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/customizations"
)

func TestRenterRequestSalutationValid(t *testing.T) {
	empty, dr, bad := "", "dr", "Dr."

	if !(CreateRenterProfileRequest{}).SalutationValid() || !(CreateRenterProfileRequest{Salutation: "miss"}).SalutationValid() {
		t.Error("empty and stored codes are valid on create")
	}
	if (CreateRenterProfileRequest{Salutation: "M."}).SalutationValid() {
		t.Error("a file spelling is not a stored code")
	}
	if !(UpdateRenterProfileRequest{}).SalutationValid() || !(UpdateRenterProfileRequest{Salutation: &empty}).SalutationValid() || !(UpdateRenterProfileRequest{Salutation: &dr}).SalutationValid() {
		t.Error("omitted, empty and stored codes are valid on update")
	}
	if (UpdateRenterProfileRequest{Salutation: &bad}).SalutationValid() {
		t.Error("an unknown code is refused on update")
	}
}

func TestRenterCategoryAndLegalForm(t *testing.T) {
	// A country that offers these categories and legal forms, with a French label and an alias.
	v := customizations.PartyVocabulary{
		RenterCategories: []customizations.UISchemaFieldOption{
			{Value: "individual"}, {Value: "company"},
			{Value: "nonprofit", Translations: map[string]string{"fr": "Association / ONG"}, Aliases: []string{"ONG"}},
		},
		LegalForms: []customizations.UISchemaFieldOption{{Value: "sarl"}, {Value: "sci", Aliases: []string{"S.C.I"}}},
	}
	for in, want := range map[string]rentalDomain.RenterType{"": "", "Association / ONG": "nonprofit", "ong": "nonprofit", "association": "nonprofit", "company": "company"} {
		got, err := renterCategory(v, in, "")
		if err != nil || got != want {
			t.Errorf("renterCategory(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	if _, err := renterCategory(v, "public_body", ""); err == nil {
		t.Error("a category the country does not offer is refused")
	}
	if got, err := renterCategory(v, "public_body", "public_body"); err != nil || got != "public_body" {
		t.Error("the stored category is kept even when the country no longer offers it")
	}

	if lf, err := renterLegalForm(v, "company", "S.C.I", nil); err != nil || lf == nil || *lf != "sci" {
		t.Errorf("legal form alias: %v %v", lf, err)
	}
	if lf, err := renterLegalForm(v, "individual", "sarl", nil); err != nil || lf != nil {
		t.Error("a natural person has no legal form")
	}
	if _, err := renterLegalForm(v, "company", "eurl", nil); err == nil {
		t.Error("a legal form the country does not offer is refused")
	}
}
