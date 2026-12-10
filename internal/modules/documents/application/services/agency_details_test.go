package services

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func agireDetails() *AgencyDocumentDetails {
	return &AgencyDocumentDetails{
		Name:      "AGIRE",
		LegalName: "AGIRE Group",
		Street:    "Cocody 2 Plateaux, Cité les Vallons",
		City:      "Abidjan",
		Legal: map[string]any{
			"legal_form": "sarl", "share_capital": float64(1000000),
			"identification": "separate", "rccm": "CI-ABJ-2005-B-3439", "ncc": "0532236X",
		},
		LegalLabels:     map[string]string{"legal_form": "SARL"},
		CapitalCurrency: "FCFA",
		CollectionAccounts: []AgencyCollectionAccount{
			{Kind: "bank_transfer", Label: "BNI", Details: map[string]string{
				"bank_name": "BNI", "bank_code": "CI092", "branch_code": "01009", "account_number": "003395090008", "rib_key": "74"}},
			{Kind: "bank_transfer", Label: "Orabank", IsPrimary: true, Details: map[string]string{
				"bank_name": "Orabank", "bank_code": "CI121", "branch_code": "01301", "account_number": "030416607001", "rib_key": "71"}},
			{Kind: "mobile_money", Label: "Orange Money", Details: map[string]string{"provider": "orange", "phone": "+2250700000000"}},
		},
	}
}

func TestAgencyDocumentDetails_LegalSummary(t *testing.T) {
	d := agireDetails()
	assert.Equal(t, "SARL au capital de 1 000 000 FCFA", d.LegalSummary("fr"))
	assert.Equal(t, "SARL with a share capital of 1,000,000 FCFA", d.LegalSummary("en"))

	delete(d.Legal, "share_capital")
	assert.Equal(t, "SARL", d.LegalSummary("fr"))
	d.LegalLabels = nil
	assert.Equal(t, "", d.LegalSummary("fr"))
}

func TestAgencyDocumentDetails_LegalLine(t *testing.T) {
	d := agireDetails()
	assert.Equal(t, "SARL au capital de 1 000 000 FCFA · RCCM CI-ABJ-2005-B-3439 · NCC 0532236X", d.LegalLine("fr"))

	d.Legal["licence_number"] = "N°1800044/MCLU/CAB/CAPPI/DK"
	d.Legal["licence_date"] = "2018-11-12"
	assert.Equal(t, "SARL with a share capital of 1,000,000 FCFA · RCCM CI-ABJ-2005-B-3439 · NCC 0532236X · Licence N°1800044/MCLU/CAB/CAPPI/DK of 12/11/2018",
		d.LegalLine("en"))

	assert.Equal(t, "", (&AgencyDocumentDetails{}).LegalLine("fr"), "nothing recorded, nothing printed")
}

func TestAgencyDocumentDetails_LicenceIsOptional(t *testing.T) {
	d := agireDetails()
	assert.Equal(t, "", d.Licence("fr"), "not every agency is licensed")

	d.Legal["licence_number"] = "N°1800044/MCLU/CAB/CAPPI/DK"
	assert.Equal(t, "N°1800044/MCLU/CAB/CAPPI/DK", d.Licence("fr"))
	d.Legal["licence_date"] = "2018-11-12"
	assert.Equal(t, "N°1800044/MCLU/CAB/CAPPI/DK du 12/11/2018", d.Licence("fr"))
	assert.Equal(t, "N°1800044/MCLU/CAB/CAPPI/DK du 12/11/2018", d.TemplateData("fr")["legal"].(map[string]any)["licence"])
}

func TestAgencyDocumentDetails_RegistrationNumberPrefersIDU(t *testing.T) {
	d := agireDetails()
	assert.Equal(t, "CI-ABJ-2005-B-3439", d.RegistrationNumber())
	d.Legal = map[string]any{"identification": "idu", "idu": "CI-ABJ-2019-A-0001"}
	assert.Equal(t, "CI-ABJ-2019-A-0001", d.RegistrationNumber())
}

func TestAgencyDocumentDetails_TemplateData(t *testing.T) {
	data := agireDetails().TemplateData("fr")

	assert.Equal(t, "AGIRE Group", data["name"])
	assert.Equal(t, "Cocody 2 Plateaux, Cité les Vallons, Abidjan", data["address"])

	legal := data["legal"].(map[string]any)
	assert.Equal(t, "SARL", legal["legal_form_label"])
	assert.Equal(t, "SARL au capital de 1 000 000 FCFA", legal["summary"])
	assert.Equal(t, "CI-ABJ-2005-B-3439", legal["registration_number"])
	assert.Equal(t, "0532236X", legal["ncc"])

	collection := data["collection"].(map[string]any)
	assert.Len(t, collection["accounts"], 3)
	bank := collection["bank"].(map[string]any)
	assert.Equal(t, "Orabank", bank["label"], "the default bank account wins")
	assert.Equal(t, "CI121 01301 030416607001 71", bank["rib"])
	assert.Len(t, collection["mobile_money"], 1)
}

func TestAgencyDocumentDetails_TemplateDataWhenEmpty(t *testing.T) {
	data := (&AgencyDocumentDetails{Name: "Agence"}).TemplateData("fr")

	assert.Equal(t, "Agence", data["name"])
	collection := data["collection"].(map[string]any)
	assert.Nil(t, collection["bank"])
	assert.Empty(t, collection["accounts"])
	assert.Equal(t, "", data["legal"].(map[string]any)["summary"])
}

func TestAgencyDocumentDetails_TemplateDataFollowsPrintSettings(t *testing.T) {
	d := agireDetails()
	d.HideLegalLine = true
	data := d.TemplateData("fr")
	legal := data["legal"].(map[string]any)
	assert.Equal(t, "", legal["line"], "legal line switched off")
	assert.Equal(t, "CI-ABJ-2005-B-3439", legal["rccm"], "the details stay available to templates that print them on purpose")
	assert.Len(t, data["collection"].(map[string]any)["accounts"], 3)

	d = agireDetails()
	d.HidePaymentDetails = true
	data = d.TemplateData("fr")
	collection := data["collection"].(map[string]any)
	assert.Empty(t, collection["accounts"], "payment details switched off")
	assert.Nil(t, collection["bank"])
	assert.Empty(t, collection["mobile_money"])
	assert.NotEmpty(t, data["legal"].(map[string]any)["line"])
}
