package domain

import "testing"

// An import names the SCI kind by its code or by a label in any language.
func TestSubcategoryCode(t *testing.T) {
	cs := TaxpayerCategories{{Code: "company", Subcategories: []TaxpayerSubcategory{
		{Code: "sci_location", Labels: map[string]string{"en": "Property-letting SCI", "fr": "SCI de location immobilière"}},
		{Code: "sci_construction_vente", Labels: map[string]string{"fr": "SCI de construction-vente"}},
	}}}
	for _, raw := range []string{"location", "Location", "sci_location", "SCI LOCATION", "sci de location immobiliere", " Property-letting SCI "} {
		if got := cs.SubcategoryCode(raw); got != "sci_location" {
			t.Errorf("%q: got %q", raw, got)
		}
	}
	if got := cs.SubcategoryCode("construction-vente"); got != "sci_construction_vente" {
		t.Errorf("construction-vente: got %q", got)
	}
	if got := cs.SubcategoryCode("vente"); got != "sci_construction_vente" {
		t.Errorf("vente: got %q", got)
	}
	if got := cs.SubcategoryCode("SCI familiale"); got != "" {
		t.Errorf("unknown kind: got %q", got)
	}
}
