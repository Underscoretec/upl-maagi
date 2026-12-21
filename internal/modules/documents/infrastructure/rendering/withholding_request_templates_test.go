package rendering

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// The platform's withholding_proof_request templates (configs/reference/document_templates.json) render in
// both languages with the data the tax module gives them.
func TestWithholdingProofRequestTemplates_Render(t *testing.T) {
	raw, err := os.ReadFile("../../../../../configs/reference/document_templates.json")
	if err != nil {
		t.Fatal(err)
	}
	var templates []struct {
		Variant      string `json:"variant"`
		DocumentType string `json:"document_type"`
		HTMLTemplate string `json:"html_template"`
	}
	if err := json.Unmarshal(raw, &templates); err != nil {
		t.Fatal(err)
	}
	data := map[string]interface{}{
		"agency":   map[string]interface{}{"name": "Agence Plateau"},
		"renter":   map[string]interface{}{"addressedAs": "M. Jean Kouassi"},
		"owner":    map[string]interface{}{"name": "SCI Palmiers"},
		"property": map[string]interface{}{"name": "Bureaux Plateau"},
		"request": map[string]interface{}{
			"dueDate": "15/03/2026", "amount": "150 000 F CFA", "declarationForm": "D-111/RL",
			"months":  []map[string]interface{}{{"period": "janvier 2026", "amount": "75 000 F CFA"}, {"period": "février 2026", "amount": "75 000 F CFA"}},
			"missing": []string{"Quittance de paiement DGI", "Attestation de retenue à la source"},
		},
	}
	found := 0
	for _, tpl := range templates {
		if tpl.DocumentType != "withholding_proof_request" {
			continue
		}
		found++
		for _, lang := range []string{"fr", "en"} {
			d := map[string]interface{}{}
			for k, v := range data {
				d[k] = v
			}
			out := renderWith(t, tpl.HTMLTemplate, lang, d)
			for _, want := range []string{"Agence Plateau", "M. Jean Kouassi", "150 000 F CFA", "15/03/2026", "Quittance de paiement DGI, Attestation"} {
				if tpl.Variant == "email" && strings.HasPrefix(want, "Quittance de paiement DGI,") {
					want = "Quittance de paiement DGI"
				}
				if !strings.Contains(out, want) {
					t.Errorf("%s/%s: %q missing in\n%s", tpl.Variant, lang, want, out)
				}
			}
			if strings.Contains(out, "{{") {
				t.Errorf("%s/%s: unrendered expression in\n%s", tpl.Variant, lang, out)
			}
		}
		if tpl.Variant == "email" && !strings.Contains(renderWith(t, tpl.HTMLTemplate, "en", data), "<title>Withholding proof due on 15/03/2026</title>") {
			t.Errorf("the email's title is its subject")
		}
	}
	if found != 3 {
		t.Fatalf("want 3 withholding_proof_request templates (email, sms, whatsapp), got %d", found)
	}
}

// The owner account statement shows the renter withholding column only when the statement has some.
func TestOwnerAccountStatementTemplate_RentWithholdingColumn(t *testing.T) {
	html := hbsTemplate(t, "owner_account_statement_modern.hbs")
	site := map[string]interface{}{
		"name": "Bureaux Plateau", "totalRecovered": 425000, "totalWithheld": 75000,
		"tenants": []map[string]interface{}{{"number": 1, "name": "Acme SARL", "monthlyRent": 500000, "rentDue": 425000, "amountRecovered": 425000, "amountWithheld": 75000, "agencyCommission": 50000}},
	}
	with := renderWith(t, html, "fr", map[string]interface{}{"sites": []interface{}{site}, "hasRentWithholding": true, "totalWithheld": 75000})
	if !strings.Contains(with, "Retenue locataire") || !strings.Contains(with, "75") {
		t.Fatalf("the withholding column is missing:\n%s", with)
	}
	if !strings.Contains(with, `colspan="6">Recouvrements`) {
		t.Errorf("the recoveries group spans the extra column")
	}
	without := renderWith(t, html, "fr", map[string]interface{}{"sites": []interface{}{site}})
	if strings.Contains(without, "Retenue locataire") {
		t.Errorf("no withholding, no column")
	}
}
