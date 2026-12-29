package documentgen

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"maagi/internal/modules/documents/application/services"
	propertyDomain "maagi/internal/modules/property/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// The contract prints the agency's own details, never another agency's.
func TestBuildLeaseContractData_AgencyFromItsDetails(t *testing.T) {
	lease := &rentalDomain.Lease{MonthlyRent: sharedDomain.Money{Currency: "XOF"}, SecurityDeposit: sharedDomain.Money{Currency: "XOF"}}
	details := &services.AgencyDocumentDetails{
		Name: "Agence Test", LegalName: "Agence Test SARL", Street: "Rue 12", City: "Bouaké",
		Phone: "27 00 00 00 00", Email: "contact@agence.test",
		Legal: map[string]any{
			"legal_form": "sarl", "share_capital": float64(5000000), "identification": "idu",
			"idu": "CI-BKE-2020-B-0001", "postal_box": "01 BP 1 Bouaké", "representative_name": "Awa Koné",
		},
		LegalLabels:     map[string]string{"legal_form": "SARL"},
		CapitalCurrency: "FCFA",
	}

	agency := buildLeaseContractData(lease, nil, nil, nil, details, true)["agency"].(map[string]interface{})

	assert.Equal(t, "Agence Test SARL", agency["name"])
	assert.Equal(t, "SARL au capital de 5 000 000 FCFA", agency["legalInfo"])
	assert.Equal(t, "Bouaké-Rue 12", agency["registeredOffice"])
	assert.Equal(t, "CI-BKE-2020-B-0001", agency["rccm"])
	assert.Equal(t, "01 BP 1 Bouaké", agency["postalBox"])
	assert.Equal(t, "Awa Koné", agency["representative"])
	assert.Equal(t, "", agency["agrement"], "no licence recorded: the line is not printed")

	details.Legal["licence_number"] = "N°1800044/MCLU/CAB/CAPPI/DK"
	details.Legal["licence_date"] = "2018-11-12"
	licensed := buildLeaseContractData(lease, nil, nil, nil, details, true)["agency"].(map[string]interface{})
	assert.Equal(t, "N°1800044/MCLU/CAB/CAPPI/DK du 12/11/2018", licensed["agrement"])
	assert.Equal(t, "N°1800044/MCLU/CAB/CAPPI/DK", licensed["agrementNumber"])
	assert.Equal(t, "12/11/2018", licensed["agrementDate"])
	for _, v := range agency {
		assert.NotContains(t, v, "AGIRE")
	}
}

// The place of signing is the property's city, else the agency's, and empty when neither is known: never a default city.
func TestBuildLeaseContractData_ExecutionPlace(t *testing.T) {
	lease := &rentalDomain.Lease{MonthlyRent: sharedDomain.Money{Currency: "XOF"}, SecurityDeposit: sharedDomain.Money{Currency: "XOF"}}
	place := func(property *propertyDomain.Property, details *services.AgencyDocumentDetails) interface{} {
		return buildLeaseContractData(lease, property, nil, nil, details, true)["execution"].(map[string]interface{})["place"]
	}
	assert.Equal(t, "Korhogo", place(&propertyDomain.Property{City: "Korhogo"}, &services.AgencyDocumentDetails{City: "Bouaké"}))
	assert.Equal(t, "Bouaké", place(nil, &services.AgencyDocumentDetails{City: "Bouaké"}))
	assert.Equal(t, "", place(nil, &services.AgencyDocumentDetails{}))
	assert.Equal(t, "", place(nil, nil))
}
