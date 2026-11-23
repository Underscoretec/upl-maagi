package services

import (
	"testing"

	"maagi/internal/modules/financial/domain"
)

// TestCatalogCodesAreValidDomainMethods guards against the two-sources-of-truth
// drift between the embedded YAML catalog and the domain PaymentMethod enum.
//
// Enum-based validators — notably the owner-disbursement CSV import
// (owner_disbursement_import_processor.go uses domain.IsValidPaymentMethod) —
// reject any method not in ValidPaymentMethods(). Historically the catalog
// offered "mtn_momo" and "other" while the enum lacked them, so those methods
// were offered in the UI yet rejected on import. Every method the catalog
// offers must therefore be a recognised domain PaymentMethod.
func TestCatalogCodesAreValidDomainMethods(t *testing.T) {
	catalog, err := NewPaymentMethodCatalog()
	if err != nil {
		t.Fatalf("failed to load payment method catalog: %v", err)
	}

	if len(catalog.index) == 0 {
		t.Fatal("catalog is empty; expected the embedded YAML methods")
	}

	for _, d := range catalog.index {
		if !domain.IsValidPaymentMethod(d.Code) {
			t.Errorf("catalog offers %q but it is not a valid domain PaymentMethod "+
				"(add it to payment.go const block + ValidPaymentMethods())", d.Code)
		}
	}
}
