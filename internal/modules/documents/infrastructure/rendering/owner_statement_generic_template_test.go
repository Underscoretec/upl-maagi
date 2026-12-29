package rendering

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"maagi/internal/modules/documents/domain"
)

// genericOwnerStatement is the platform's built-in owner statement: the "Default Owner Statement Template" at its
// newest version in the reference seed. These tests render it the way the assembler's data reaches it.

func genericOwnerStatementTemplate(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("../../../../../configs/reference/document_templates.json")
	if err != nil {
		t.Fatalf("read templates: %v", err)
	}
	var templates []struct {
		Name     string `json:"name"`
		Current  *int   `json:"current_version_number"`
		Versions []struct {
			Number int    `json:"version_number"`
			HTML   string `json:"html_template"`
		} `json:"versions"`
	}
	if err := json.Unmarshal(raw, &templates); err != nil {
		t.Fatalf("parse templates: %v", err)
	}
	for _, tpl := range templates {
		if tpl.Name != "Default Owner Statement Template" {
			continue
		}
		if tpl.Current == nil || *tpl.Current < 3 {
			t.Fatalf("the generic owner statement should be the current version (v3 or later), got %v", tpl.Current)
		}
		for _, v := range tpl.Versions {
			if v.Number == *tpl.Current {
				return v.HTML
			}
		}
	}
	t.Fatal("generic owner statement template not found")
	return ""
}

// genericStatementData mirrors the assembler's output for an owner with two properties. tenantsPerSite sizes the
// rent tables (a long list paginates); full=false leaves out every optional section.
func genericStatementData(lang, currency string, tenantsPerSite int, full bool) map[string]interface{} {
	fr := lang == "fr"
	pick := func(en, f string) string {
		if fr {
			return f
		}
		return en
	}
	site := func(name string, base int) map[string]interface{} {
		tenants := make([]map[string]interface{}, 0, tenantsPerSite)
		var rent, arrears, due, recovered, commission, unpaid, withheld int
		for i := 1; i <= tenantsPerSite; i++ {
			r := 80000 + base + i*7500
			a := 0
			if i%4 == 0 {
				a = r
			}
			rec := r
			unp := 0
			if i%5 == 0 {
				rec, unp = 0, r+a
			}
			w := 0
			if full && i%3 == 0 {
				w = r / 10
			}
			c := rec / 10
			tenants = append(tenants, map[string]interface{}{
				"number": i, "name": fmt.Sprintf("Renter %02d %s", i, name[:1]), "monthlyRent": r, "arrears": a, "rentDue": r + a,
				"amountRecovered": rec, "monthsRecovered": 1, "agencyCommission": c, "unpaidAmount": unp, "amountWithheld": w,
			})
			rent, arrears, due, recovered, commission, unpaid, withheld = rent+r, arrears+a, due+r+a, recovered+rec, commission+c, unpaid+unp, withheld+w
		}
		return map[string]interface{}{
			"name": name, "tenants": tenants, "totalMonthlyRent": rent, "totalArrears": arrears, "totalRentDue": due,
			"totalRecovered": recovered, "totalCommission": commission, "totalUnpaid": unpaid, "totalWithheld": withheld,
		}
	}
	sites := []map[string]interface{}{site("Palm Court Residence", 0), site("Harbour View Villas", 40000)}
	var recovered, unpaid, monthly, commission, withheld int
	recap := []map[string]interface{}{}
	for _, s := range sites {
		recovered += s["totalRecovered"].(int)
		unpaid += s["totalUnpaid"].(int)
		monthly += s["totalMonthlyRent"].(int)
		commission += s["totalCommission"].(int)
		withheld += s["totalWithheld"].(int)
		recap = append(recap, map[string]interface{}{"site": s["name"], "monthlyRents": s["totalMonthlyRent"], "rentsRecovered": s["totalRecovered"],
			"deposit": 0, "totalCollected": s["totalRecovered"], "totalUnpaid": s["totalUnpaid"]})
	}
	data := map[string]interface{}{
		"period": "01/03/2026 au 31/03/2026", "periodStart": "01/03/2026", "periodEnd": "31/03/2026", "statementDate": "31/03/2026",
		"city": "Abidjan", "currency": currency,
		"owner": map[string]interface{}{"name": "Marie Dupont", "code": "OWN-0042", "phone": "+225 07 ** ** 11", "email": "m***@example.com", "propertyCount": 2, "civility": pick("Mrs", "Mme")},
		"sites": sites, "recap": recap,
		"recapTotalMonthlyRents": monthly, "recapTotalRecovered": recovered, "recapTotalDeposit": 0, "recapTotalCollected": recovered, "recapTotalUnpaid": unpaid,
		"totalExpenses": 0, "previousBalance": 85000, "totalRentsCollected": recovered, "totalDeposits": 0, "totalCommission": commission,
		"balanceToRemit": 85000 + recovered - commission, "revision_number": 0, "revision_header": "",
		"hasRentWithholding": withheld > 0, "totalWithheld": withheld,
	}
	if !full {
		data["sites"], data["recap"] = []map[string]interface{}{}, []map[string]interface{}{}
		return data
	}
	expenses := []map[string]interface{}{
		{"date": "05/03/2026", "description": pick("Plumbing repair, unit 3B", "Réparation plomberie, lot 3B"), "amount": 25000, "purpose": "owner_cost", "funded_by": "owner"},
		{"date": "12/03/2026", "description": pick("Roof works advanced by the agency", "Travaux de toiture avancés par l'agence"), "amount": 140000, "purpose": "owner_cost", "funded_by": "agency_advance", "channel_detail": "Bank transfer"},
		{"date": "20/03/2026", "description": pick("Set aside for property tax (plan v3)", "Mis de côté pour l'impôt foncier (plan v3)"), "amount": 50000, "purpose": "reserve_held", "category": "tax_reserve"},
		{"date": "28/03/2026", "description": pick("Roof works", "Travaux de toiture"), "amount": 30000, "purpose": "advance_recovery"},
	}
	data["expenses"] = expenses
	data["totalExpenses"] = 245000
	data["balanceToRemit"] = 85000 + recovered - 245000 - commission
	data["under_review"] = map[string]interface{}{"count": 2, "amount": 64000, "currency": currency}
	data["remittance"] = map[string]interface{}{"method": pick("Bank transfer", "Virement bancaire"), "amount": 400000, "bank": "Example Bank", "reference": "VIR-2026-03-0042", "date": "05/04/2026"}
	data["propertyTax"] = map[string]interface{}{
		"hasReserve":  true,
		"reserve":     map[string]interface{}{"opening": 120000, "setAside": 50000, "paid": 90000, "released": 0, "closing": 80000},
		"hasPayments": true,
		"payments": []map[string]interface{}{
			{"date": "10/03/2026", "description": pick("Property tax paid to the tax authority: instalment 2/4 2026, Palm Court", "Impôt foncier versé à l'administration fiscale : échéance 2/4 2026, Palm Court"),
				"amount": 90000, "paidByYou": false, "receipt": pick("Receipt R-778 verified", "Quittance R-778 vérifiée")},
			{"date": "15/03/2026", "description": pick("Property tax paid by you: instalment 3/4 2026, Harbour View", "Impôt foncier payé par vous : échéance 3/4 2026, Harbour View"),
				"amount": 30000, "paidByYou": true, "receipt": pick("Receipt missing", "Quittance manquante")},
		},
		"labels": map[string]interface{}{
			"title": pick("Property tax", "Impôt foncier"), "reserveTitle": pick("Tax reserve", "Réserve d'impôt"),
			"opening": pick("Reserve at start of period", "Réserve en début de période"), "setAside": pick("Set aside in the period", "Mis de côté sur la période"),
			"paid": pick("Paid to the tax authority", "Versé à l'administration fiscale"), "released": pick("Released to you", "Libéré à votre profit"),
			"closing": pick("Reserve at end of period", "Réserve en fin de période"), "paymentsTitle": pick("Payments of the period", "Paiements de la période"),
			"paidByYou": pick("Paid by you", "Payé par vous"), "note": pick("Payments from the reserve do not change the balance to remit.", "Les paiements faits sur la réserve ne changent pas le solde à reverser."),
		},
	}
	return data
}

func renderGenericStatement(t *testing.T, tpl, lang string, data map[string]interface{}, brand *domain.BrandSettings) string {
	t.Helper()
	if brand == nil {
		brand = &domain.BrandSettings{CompanyName: "Sample Property Agency"}
	}
	return renderForTest(t, tpl, &RenderContext{Language: lang, Branding: brand, Data: data})
}

func TestGenericOwnerStatement_RendersEverySectionInBothLanguages(t *testing.T) {
	tpl := genericOwnerStatementTemplate(t)
	headings := map[string][]string{
		"en": {"Rent collection", "Summary by property", "Expenses and deductions", "General summary", "Balance to remit", "Property tax", "Remittance", "Agency advance", "Advance recovery", "still under review", "Withheld"},
		"fr": {"Encaissements", "Récapitulatif par bien", "Dépenses et retenues", "Récapitulatif général", "Solde à reverser", "Impôt foncier", "Reversement", "Avance de l'agence", "Remboursement d'avance", "encore à revoir", "Retenu"},
	}
	for lang, wants := range headings {
		out := renderGenericStatement(t, tpl, lang, genericStatementData(lang, "XOF", 4, true), nil)
		if strings.Contains(out, "{{") || strings.Contains(out, "}}") {
			t.Errorf("%s: unrendered handlebars left in the output", lang)
		}
		for _, want := range wants {
			if !strings.Contains(out, want) {
				t.Errorf("%s: missing %q", lang, want)
			}
		}
		for _, banned := range []string{"Abidjan", "KCRA", "Cocody"} {
			if strings.Contains(out, banned) {
				t.Errorf("%s: agency or city wording %q in a generic template", lang, banned)
			}
		}
		// The other language's static labels do not leak.
		other := map[string]string{"en": "Encaissements", "fr": "Rent collection"}[lang]
		if strings.Contains(out, other) {
			t.Errorf("%s: contains the other language's label %q", lang, other)
		}
		// Amounts are formatted with the currency, not printed raw.
		if !strings.Contains(out, "FCFA") || regexp.MustCompile(`\b[0-9]{7}\b`).MatchString(out) {
			t.Errorf("%s: amounts should be grouped and carry the currency", lang)
		}
		// The Property tax section sits after the general summary, apart from the expenses.
		expensesAt, summaryAt, taxAt := strings.Index(out, "<h2 class=\"section\">"+wants[2]), strings.Index(out, "<h2 class=\"section\">"+wants[3]), strings.Index(out, "<h2 class=\"section\">"+wants[5])
		if expensesAt < 0 || summaryAt < expensesAt || taxAt < summaryAt {
			t.Errorf("%s: order should be expenses, summary, property tax (got %d, %d, %d)", lang, expensesAt, summaryAt, taxAt)
		}
		if expensesBlock := out[expensesAt:summaryAt]; strings.Contains(expensesBlock, "Palm Court") || strings.Contains(expensesBlock, "R-778") {
			t.Errorf("%s: property tax payments leaked into the expenses", lang)
		}
		if !strings.Contains(out[taxAt:], "R-778") {
			t.Errorf("%s: the property tax payments are missing from their section", lang)
		}
	}
}

func TestGenericOwnerStatement_AmountFormattingFollowsLanguageAndCurrency(t *testing.T) {
	tpl := genericOwnerStatementTemplate(t)
	en := renderGenericStatement(t, tpl, "en", genericStatementData("en", "EUR", 2, true), nil)
	if !strings.Contains(en, "€") || !regexp.MustCompile(`€[0-9]{1,3}(,[0-9]{3})*\.[0-9]{2}`).MatchString(en) {
		t.Errorf("EUR in English should print €1,234.00")
	}
	fr := renderGenericStatement(t, tpl, "fr", genericStatementData("fr", "XOF", 2, true), nil)
	if !regexp.MustCompile(`[0-9]{2,3}[\x{202f}\x{a0} ][0-9]{3} FCFA`).MatchString(fr) {
		t.Errorf("XOF in French should group thousands and end with FCFA")
	}
}

func TestGenericOwnerStatement_OmitsEmptySections(t *testing.T) {
	tpl := genericOwnerStatementTemplate(t)
	for lang, absent := range map[string][]string{
		"en": {"Rent collection", "Summary by property", "section\">Expenses and deductions", "Property tax", ">Remittance<", "still under review", "<table"},
		"fr": {"Encaissements", "Récapitulatif par bien", "section\">Dépenses et retenues", "Impôt foncier", ">Reversement<", "encore à revoir", "<table"},
	} {
		out := renderGenericStatement(t, tpl, lang, genericStatementData(lang, "XOF", 3, false), nil)
		for _, no := range absent {
			if strings.Contains(out, no) {
				t.Errorf("%s: %q should be left out when its data is empty", lang, no)
			}
		}
		if !strings.Contains(out, map[string]string{"en": "Balance to remit", "fr": "Solde à reverser"}[lang]) {
			t.Errorf("%s: the summary and balance are always printed", lang)
		}
	}

	// A reserve without payments, and payments without a reserve, each print their own table only.
	data := genericStatementData("en", "XOF", 2, true)
	pt := data["propertyTax"].(map[string]interface{})
	pt["hasPayments"] = false
	out := renderGenericStatement(t, tpl, "en", data, nil)
	if !strings.Contains(out, "Tax reserve") || strings.Contains(out, "Payments of the period") {
		t.Errorf("reserve only: want the reserve table and no payments table")
	}
	pt["hasPayments"], pt["hasReserve"] = true, false
	out = renderGenericStatement(t, tpl, "en", data, nil)
	if strings.Contains(out, "Tax reserve") || !strings.Contains(out, "Payments of the period") {
		t.Errorf("payments only: want the payments table and no reserve table")
	}

	// Optional columns appear only when the data asks for them.
	data = genericStatementData("en", "XOF", 2, true)
	data["hasSecurityDeposits"] = true
	data["hasCharges"] = true
	with := renderGenericStatement(t, tpl, "en", data, nil)
	if !strings.Contains(with, ">Deposit<") || !strings.Contains(with, ">Charges<") {
		t.Errorf("deposit and charges columns should print when flagged")
	}
	if without := renderGenericStatement(t, tpl, "en", genericStatementData("en", "XOF", 2, true), nil); strings.Contains(without, ">Deposit<") || strings.Contains(without, ">Charges<") {
		t.Errorf("deposit and charges columns should not print when not flagged")
	}
}

func TestGenericOwnerStatement_Branding(t *testing.T) {
	tpl := genericOwnerStatementTemplate(t)
	data := genericStatementData("en", "XOF", 2, true)

	plain := renderGenericStatement(t, tpl, "en", data, nil)
	if !strings.Contains(plain, "--accent: #334155") {
		t.Errorf("without brand colours the accent should be the neutral fallback")
	}
	if strings.Contains(plain, `class="logo"`) || !strings.Contains(plain, "Sample Property Agency") {
		t.Errorf("without a logo the agency name prints and no image does")
	}

	branded := renderGenericStatement(t, tpl, "en", data, &domain.BrandSettings{
		CompanyName: "Sample Property Agency", PrimaryColor: "#0f766e", LogoURL: "https://example.com/logo.png",
		CompanyAddress: "1 Main Street", CompanyPhone: "+1 555 0100", CompanyWebsite: "example.com", FooterText: "Thank you", StampURL: "https://example.com/stamp.png",
	})
	for _, want := range []string{"--accent: #0f766e", `src="https://example.com/logo.png"`, "1 Main Street", "+1 555 0100", "example.com", "Thank you", `src="https://example.com/stamp.png"`} {
		if !strings.Contains(branded, want) {
			t.Errorf("branded statement is missing %q", want)
		}
	}
}

// The assemblers hand typed slices ([]map[string]interface{}) to the templates; length must count them.
func TestLengthHelperCountsTypedSlices(t *testing.T) {
	got := renderForTest(t, `{{length items}}|{{#if (gt (length items) 1)}}many{{else}}few{{/if}}`, &RenderContext{
		Language: "en", Data: map[string]interface{}{"items": []map[string]interface{}{{"a": 1}, {"a": 2}}}})
	if got != "2|many" {
		t.Errorf("length of a typed slice: got %q", got)
	}
}

// No platform or agency contract template names a city for the commercial register, and the place of signing is left
// out when unknown.
func TestLeaseContractTemplates_NoHardCodedCity(t *testing.T) {
	templates := map[string]string{
		"platform lease":      platformTemplate(t, "Default Lease Agreement Template"),
		"contrat_bail":        hbsTemplate(t, "contrat_bail.hbs"),
		"renouvellement_bail": hbsTemplate(t, "renouvellement_bail.hbs"),
	}
	for name, tpl := range templates {
		out := renderWith(t, tpl, "fr", map[string]interface{}{
			"agency":    map[string]interface{}{"name": "Agence Test", "rccm": "RC-1"},
			"tenant":    map[string]interface{}{"isCompany": true, "name": "SCI Test", "rccm": "RC-2"},
			"execution": map[string]interface{}{"place": "", "copies": "3 exemplaires", "date": "le 1er mars 2026", "mention": "lu et approuvé"},
		})
		if strings.Contains(out, "Abidjan") || strings.Contains(out, "ABIDJAN") {
			t.Errorf("%s: names a city", name)
		}
		if !strings.Contains(out, "Registre du Commerce et du Crédit Mobilier") {
			t.Errorf("%s: should word the register without a city", name)
		}
		if name != "platform lease" {
			if !strings.Contains(out, "<p>Fait et passé</p>") {
				t.Errorf("%s: without a place the signing line reads \"Fait et passé\"", name)
			}
			with := renderWith(t, tpl, "fr", map[string]interface{}{"execution": map[string]interface{}{"place": "Bouaké"}})
			if !strings.Contains(with, "Fait et passé à Bouaké") {
				t.Errorf("%s: the place should print when known", name)
			}
		}
	}
	// The platform notices and statements print no city unless the data has one.
	for _, name := range []string{"Default Rent Notice Template", "Default Renter Account Statement Template"} {
		tpl := platformTemplate(t, name)
		if strings.Contains(tpl, "Abidjan") {
			t.Errorf("%s names a city", name)
		}
	}
}
