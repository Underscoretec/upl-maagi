package rendering

import (
	"os"
	"strings"
	"testing"

	"maagi/internal/modules/documents/domain"
)

func renderWith(t *testing.T, html string, lang string, data map[string]interface{}) string {
	t.Helper()
	return renderForTest(t, html, &RenderContext{Language: lang, Branding: &domain.BrandSettings{CompanyName: "Agence Test"}, Data: data})
}

func hbsTemplate(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile("../../../../../docs/proposals/agency/templates/" + name)
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return string(raw)
}

func TestLeaseContractTemplates_PrintCivility(t *testing.T) {
	templates := map[string]string{
		"platform lease":      platformTemplate(t, "Default Lease Agreement Template"),
		"contrat_bail":        hbsTemplate(t, "contrat_bail.hbs"),
		"renouvellement_bail": hbsTemplate(t, "renouvellement_bail.hbs"),
	}
	for name, tpl := range templates {
		person := renderWith(t, tpl, "fr", map[string]interface{}{"tenant": map[string]interface{}{"name": "Affoué Kouamé", "civility": "Mme"}})
		if !strings.Contains(person, "<strong>Mme Affoué Kouamé</strong>") {
			t.Errorf("%s: person renter should print the civility", name)
		}
		bare := renderWith(t, tpl, "fr", map[string]interface{}{"tenant": map[string]interface{}{"name": "Affoué Kouamé"}})
		if !strings.Contains(bare, "<strong>Affoué Kouamé</strong>") {
			t.Errorf("%s: no civility should print the bare name", name)
		}
		company := renderWith(t, tpl, "fr", map[string]interface{}{"tenant": map[string]interface{}{
			"isCompany": true, "name": "SCI Kncig", "representative": "Kouassi", "representative_civility": "M."}})
		if !strings.Contains(company, "représentée par M. Kouassi,") {
			t.Errorf("%s: company renter should print the representative civility", name)
		}
		companyBare := renderWith(t, tpl, "fr", map[string]interface{}{"tenant": map[string]interface{}{
			"isCompany": true, "name": "SCI Kncig", "representative": "Kouassi"}})
		if !strings.Contains(companyBare, "représentée par Kouassi,") {
			t.Errorf("%s: company renter without civility should print the bare representative", name)
		}
	}
}

func TestPartyNameTemplates_PrintCivility(t *testing.T) {
	cases := []struct {
		name, tpl, key string
		data           func(civ string) map[string]interface{}
		wantWith       string
		wantBare       string
	}{
		{"platform rent notice", platformTemplate(t, "Default Rent Notice Template"), "tenant",
			func(c string) map[string]interface{} {
				return map[string]interface{}{"tenant": map[string]interface{}{"name": "Affoué Kouamé", "civility": c}}
			}, `<div class="tenant-name">Mme Affoué Kouamé</div>`, `<div class="tenant-name">Affoué Kouamé</div>`},
		{"rent_notice_modern", hbsTemplate(t, "rent_notice_modern.hbs"), "tenant",
			func(c string) map[string]interface{} {
				return map[string]interface{}{"tenant": map[string]interface{}{"name": "Affoué Kouamé", "civility": c}}
			}, `<div class="tenant-name">Mme Affoué Kouamé</div>`, `<div class="tenant-name">Affoué Kouamé</div>`},
		{"premiere_facture", hbsTemplate(t, "premiere_facture.hbs"), "tenant",
			func(c string) map[string]interface{} {
				return map[string]interface{}{"tenant": map[string]interface{}{"name": "Affoué Kouamé", "civility": c}}
			}, `<div class="name">Mme Affoué Kouamé</div>`, `<div class="name">Affoué Kouamé</div>`},
		{"facture_proforma (prospect)", hbsTemplate(t, "facture_proforma.hbs"), "prospect",
			func(c string) map[string]interface{} {
				return map[string]interface{}{"prospect": map[string]interface{}{"name": "Affoué Kouamé", "civility": c}}
			}, `<div class="name">Mme Affoué Kouamé</div>`, `<div class="name">Affoué Kouamé</div>`},
		{"platform receipt", platformTemplate(t, "Default Receipt Template"), "customer",
			func(c string) map[string]interface{} {
				return map[string]interface{}{"customer": map[string]interface{}{"name": "Affoué Kouamé", "civility": c}}
			}, `<strong>Mme Affoué Kouamé</strong>`, `<strong>Affoué Kouamé</strong>`},
		{"rent_receipt_modern", hbsTemplate(t, "rent_receipt_modern.hbs"), "customer",
			func(c string) map[string]interface{} {
				return map[string]interface{}{"tenantName": "Affoué Kouamé", "customer": map[string]interface{}{"civility": c}}
			}, `<span class="info-value">Mme Affoué Kouamé</span>`, `<span class="info-value">Affoué Kouamé</span>`},
		{"owner_statement_modern", hbsTemplate(t, "owner_statement_modern.hbs"), "owner",
			func(c string) map[string]interface{} {
				return map[string]interface{}{"owner": map[string]interface{}{"name": "Affoué Kouamé", "civility": c}}
			}, `<span class="owner-value">Mme Affoué Kouamé</span>`, `<span class="owner-value">Affoué Kouamé</span>`},
	}
	for _, c := range cases {
		if out := renderWith(t, c.tpl, "fr", c.data("Mme")); !strings.Contains(out, c.wantWith) {
			t.Errorf("%s: want %q in output", c.name, c.wantWith)
		}
		if out := renderWith(t, c.tpl, "fr", c.data("")); !strings.Contains(out, c.wantBare) {
			t.Errorf("%s: want %q (no stray space) in output", c.name, c.wantBare)
		}
	}
}
