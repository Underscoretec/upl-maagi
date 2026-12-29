package rendering

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

type platformNoticeTemplate struct {
	Name         string `json:"name"`
	Variant      string `json:"variant"`
	DocumentType string `json:"document_type"`
	HTMLTemplate string `json:"html_template"`
	Versions     []struct {
		VersionNumber int `json:"version_number"`
	} `json:"versions"`
}

func platformNoticeTemplates(t *testing.T, docType string) []platformNoticeTemplate {
	t.Helper()
	raw, err := os.ReadFile("../../../../../configs/reference/document_templates.json")
	if err != nil {
		t.Fatal(err)
	}
	var all []platformNoticeTemplate
	if err := json.Unmarshal(raw, &all); err != nil {
		t.Fatal(err)
	}
	var out []platformNoticeTemplate
	for _, tpl := range all {
		if tpl.DocumentType == docType {
			out = append(out, tpl)
		}
	}
	return out
}

func noticeTemplateData(extra map[string]interface{}) map[string]interface{} {
	d := map[string]interface{}{
		"agency":    map[string]interface{}{"name": "Agence Plateau"},
		"authority": map[string]interface{}{"name": "DGI"},
		"owner":     map[string]interface{}{"addressedAs": "Mme Christelle Adjo"},
		"links":     map[string]interface{}{"taxCenter": "https://app.example.test/owner/tax-center"},
	}
	for k, v := range extra {
		d[k] = v
	}
	return d
}

// checkNoticeTemplates renders the three variants in both languages: mustHave is in every variant, emailOnly (the lines,
// which a text message leaves out) only in the email.
func checkNoticeTemplates(t *testing.T, docType string, data map[string]interface{}, subject map[string]string, mustHave, emailOnly map[string][]string) {
	t.Helper()
	templates := platformNoticeTemplates(t, docType)
	if len(templates) != 3 {
		t.Fatalf("want 3 %s templates (email, sms, whatsapp), got %d", docType, len(templates))
	}
	seen := map[string]bool{}
	for _, tpl := range templates {
		seen[tpl.Variant] = true
		if len(tpl.Versions) != 1 || tpl.Versions[0].VersionNumber != 1 {
			t.Errorf("%s: a new template ships with its version 1", tpl.Name)
		}
		for _, lang := range []string{"fr", "en"} {
			out := renderWith(t, tpl.HTMLTemplate, lang, data)
			if strings.Contains(out, "{{") {
				t.Errorf("%s/%s: unrendered expression in\n%s", tpl.Variant, lang, out)
			}
			wants := append([]string(nil), mustHave[lang]...)
			if tpl.Variant == "email" {
				wants = append(wants, emailOnly[lang]...)
			}
			for _, want := range wants {
				if !strings.Contains(out, want) {
					t.Errorf("%s/%s: %q missing in\n%s", tpl.Variant, lang, want, out)
				}
			}
			if tpl.Variant == "email" {
				if want := subject[lang]; !strings.Contains(out, "<title>"+want+"</title>") {
					t.Errorf("email/%s: the title is the subject %q, got\n%s", lang, want, out)
				}
			} else if strings.Contains(out, "<") {
				t.Errorf("%s/%s: a text message holds no markup:\n%s", tpl.Variant, lang, out)
			}
		}
	}
	for _, v := range []string{"email", "sms", "whatsapp"} {
		if !seen[v] {
			t.Errorf("%s: no %s variant", docType, v)
		}
	}
}

// The platform's tax_payment_notice templates render in both languages with the data the tax module gives them.
func TestTaxPaymentNoticeTemplates_Render(t *testing.T) {
	data := noticeTemplateData(map[string]interface{}{"payment": map[string]interface{}{
		"paidOn": "22 décembre 2026", "total": "300 000 F CFA", "fromReserve": "300 000 F CFA", "advance": "",
		"lines": []map[string]interface{}{
			{"property": "Villa Cocody", "year": "2026", "instalment": "2/4", "amount": "150 000 F CFA"},
			{"property": "Bureaux Plateau", "year": "2026", "instalment": "", "amount": "150 000 F CFA"},
		},
		"files": []map[string]interface{}{
			{"property": "Villa Cocody", "year": "2026", "remaining": "150 000 F CFA", "hasRemaining": true},
			{"property": "Bureaux Plateau", "year": "2026", "remaining": "0 F CFA", "hasRemaining": false},
		},
		"remaining": "150 000 F CFA", "remainingKnown": true, "hasRemaining": true,
	}})
	checkNoticeTemplates(t, "tax_payment_notice", data,
		map[string]string{"fr": "Votre impôt foncier a été payé : 300 000 F CFA", "en": "Your property tax has been paid: 300 000 F CFA"},
		map[string][]string{
			"fr": {"Agence Plateau", "Mme Christelle Adjo", "300 000 F CFA", "150 000 F CFA", "l'administration fiscale (DGI)"},
			"en": {"Agence Plateau", "Mme Christelle Adjo", "300 000 F CFA", "150 000 F CFA", "the tax authority (DGI)"},
		},
		map[string][]string{"fr": {"Villa Cocody", "échéance 2/4 2026"}, "en": {"Villa Cocody", "instalment 2/4 2026"}})

	// Only the files with something left are listed; no advance, no advance sentence.
	for _, tpl := range platformNoticeTemplates(t, "tax_payment_notice") {
		if tpl.Variant != "email" {
			continue
		}
		out := renderWith(t, tpl.HTMLTemplate, "en", data)
		if strings.Contains(out, "Bureaux Plateau 2026") {
			t.Errorf("a file with nothing left is not listed as remaining:\n%s", out)
		}
		if strings.Contains(out, "advance from the agency") {
			t.Errorf("no advance, no advance sentence:\n%s", out)
		}
	}
}

// The tax_receipt_notice email says the receipt is attached only when it is; texts carry the link, not a file.
func TestTaxReceiptNoticeTemplates_Render(t *testing.T) {
	receipt := func(attached bool) map[string]interface{} {
		return noticeTemplateData(map[string]interface{}{"receipt": map[string]interface{}{
			"number": "Q-778", "date": "20 décembre 2026", "hasDate": true, "amount": "300 000 F CFA", "attached": attached,
			"lines": []map[string]interface{}{{"property": "Villa Cocody", "year": "2026", "instalment": "2/4", "article": "A-1", "amount": "300 000 F CFA"}},
		}})
	}
	checkNoticeTemplates(t, "tax_receipt_notice", receipt(true),
		map[string]string{"fr": "Votre quittance d'impôt foncier Q-778", "en": "Your property tax receipt Q-778"},
		map[string][]string{
			"fr": {"Q-778", "300 000 F CFA", "https://app.example.test/owner/tax-center"},
			"en": {"Q-778", "300 000 F CFA", "https://app.example.test/owner/tax-center"},
		},
		map[string][]string{"fr": {"Villa Cocody"}, "en": {"Villa Cocody"}})
	for _, tpl := range platformNoticeTemplates(t, "tax_receipt_notice") {
		if tpl.Variant != "email" {
			continue
		}
		if out := renderWith(t, tpl.HTMLTemplate, "en", receipt(true)); !strings.Contains(out, "attached to this email") {
			t.Errorf("the email says the receipt is attached:\n%s", out)
		}
		if out := renderWith(t, tpl.HTMLTemplate, "en", receipt(false)); strings.Contains(out, "attached") {
			t.Errorf("without the file the email does not claim it is attached:\n%s", out)
		}
	}
}

// The tax_document_request and tax_document_reminder templates list the documents in the email, say why a copy was
// sent back, and link the owner portal in every variant.
func TestTaxDocumentRequestTemplates_Render(t *testing.T) {
	data := noticeTemplateData(map[string]interface{}{"request": map[string]interface{}{
		"note": "Merci.", "sentOn": "26 décembre 2026", "count": "2",
		"documents": []map[string]interface{}{
			{"label": "Fiche de compte 2025 – Villa Cocody", "returned": ""},
			{"label": "Quittance du paiement du 3 mars 2025 (150 000 F CFA)", "returned": "illisible"},
		},
	}})
	link := "https://app.example.test/owner/tax-center"
	checkNoticeTemplates(t, "tax_document_request", data,
		map[string]string{"fr": "Documents pour votre impôt foncier", "en": "Documents for your property tax"},
		map[string][]string{"fr": {"Agence Plateau", "Mme Christelle Adjo", link}, "en": {"Agence Plateau", "Mme Christelle Adjo", link}},
		map[string][]string{
			"fr": {"Fiche de compte 2025 – Villa Cocody", "n'a pas pu être utilisée : illisible", "Merci."},
			"en": {"Fiche de compte 2025 – Villa Cocody", "could not use the copy you sent: illisible"},
		})
	checkNoticeTemplates(t, "tax_document_reminder", data,
		map[string]string{"fr": "Rappel : documents pour votre impôt foncier", "en": "Reminder: documents for your property tax"},
		map[string][]string{"fr": {"26 décembre 2026", link}, "en": {"26 décembre 2026", link}},
		map[string][]string{"fr": {"Villa Cocody"}, "en": {"Villa Cocody"}})
}

// The tax_authorization_request templates list the document kinds in the email and link the owner portal in every
// variant.
func TestTaxAuthorizationRequestTemplates_Render(t *testing.T) {
	data := noticeTemplateData(map[string]interface{}{"authorization": map[string]interface{}{
		"kinds": []string{"Fiche de compte", "Quittance"}, "validTo": "31 décembre 2027",
	}})
	link := "https://app.example.test/owner/tax-center"
	checkNoticeTemplates(t, "tax_authorization_request", data,
		map[string]string{"fr": "Votre autorisation pour vos documents d'impôt foncier", "en": "Your authorization for your property tax documents"},
		map[string][]string{"fr": {"Agence Plateau", "Mme Christelle Adjo", link}, "en": {"Agence Plateau", "Mme Christelle Adjo", link}},
		map[string][]string{"fr": {"Fiche de compte", "31 décembre 2027"}, "en": {"Quittance", "31 décembre 2027"}})
}

// The tax_report_notice templates give the year and what remains, say the PDF is attached only when it is, and link
// the owner portal.
func TestTaxReportNoticeTemplates_Render(t *testing.T) {
	report := func(attached bool) map[string]interface{} {
		return noticeTemplateData(map[string]interface{}{"report": map[string]interface{}{
			"year": "2026", "remaining": "150 000 F CFA", "hasRemaining": true, "nextDue": "30 juin 2026", "attached": attached,
		}})
	}
	link := "https://app.example.test/owner/tax-center"
	checkNoticeTemplates(t, "tax_report_notice", report(true),
		map[string]string{"fr": "Votre rapport d'impôt foncier 2026", "en": "Your property tax report 2026"},
		map[string][]string{"fr": {"150 000 F CFA", link}, "en": {"150 000 F CFA", link}},
		map[string][]string{"fr": {"joint à ce message", "30 juin 2026"}, "en": {"attached to this email", "30 juin 2026"}})
	for _, tpl := range platformNoticeTemplates(t, "tax_report_notice") {
		if tpl.Variant == "email" {
			if out := renderWith(t, tpl.HTMLTemplate, "en", report(false)); strings.Contains(out, "attached") {
				t.Errorf("without the PDF the email does not claim it is attached:\n%s", out)
			}
		}
	}
}

// The tax statement's version 2, the owner's property tax report, renders the report data in both languages.
func TestTaxStatementReportTemplate_Render(t *testing.T) {
	templates := platformNoticeTemplates(t, "tax_statement")
	if len(templates) != 1 {
		t.Fatalf("want one tax_statement template, got %d", len(templates))
	}
	data := map[string]interface{}{
		"report": true, "agency_name": "Agence Plateau", "owner_name": "Mme Christelle Adjo", "owner_code": "OWN-1", "tax_year": 2026,
		"generated_on": "26 décembre 2026",
		"files": []map[string]interface{}{{
			"asset": "Villa Cocody", "properties": "Villa A", "article": "A-12", "assessed": "300 000 F CFA", "estimated": true,
			"paid": "150 000 F CFA", "credits": "0 F CFA", "has_credits": false, "remaining": "150 000 F CFA", "has_remaining": true,
			"arrears": "0 F CFA", "has_arrears": false, "next_due": "30 juin 2026", "next_due_amount": "75 000 F CFA",
			"reasons": []string{"La réserve ne couvre pas encore l'échéance."}, "has_reasons": true, "note": "Relance faite.",
			"catch_up_date": "30 juin 2026", "catch_up_amount": "190 000 F CFA", "has_catch_up": true,
			"payments": []map[string]interface{}{{"date": "15 mars 2026", "amount": "150 000 F CFA", "source": "Payé par l'agence", "receipt": "Q-778"}},
			"has_payments": true,
		}},
		"totals": map[string]interface{}{"assessed": "300 000 F CFA", "paid": "150 000 F CFA", "credits": "0 F CFA", "remaining": "150 000 F CFA",
			"arrears": "0 F CFA", "has_arrears": false, "overdue": "0 F CFA", "has_overdue": false},
		"reserve": "40 000 F CFA", "set_asides": []map[string]interface{}{{"month": "janvier 2026", "amount": "25 000 F CFA", "shortfall": "0 F CFA", "has_shortfall": false}},
		"has_set_asides": true, "set_aside_total": "25 000 F CFA",
		"next_due": []map[string]interface{}{{"asset": "Villa Cocody", "date": "30 juin 2026", "amount": "75 000 F CFA"}}, "has_next_due": true,
		"documents":    map[string]interface{}{"held": 3, "being_collected": 1, "missing": 2, "not_available": 0},
		"certificates": []map[string]interface{}{}, "has_certificates": false,
		"services": []map[string]interface{}{{"date": "10 décembre 2026", "label": "Visite à la recette 908 (2 documents)", "fee": "6 000 F CFA"}},
		"has_services": true, "services_total": "6 000 F CFA",
	}
	for lang, wants := range map[string][]string{
		"fr": {"RAPPORT D", "Villa Cocody", "Q-778", "estimation", "Relance faite.", "janvier 2026", "40 000 F CFA", "Prochaines échéances",
			"Pourquoi un paiement attend", "La réserve ne couvre pas encore", "Services de l", "Visite à la recette 908", "6 000 F CFA",
			"Pour rattraper le retard", "190 000 F CFA"},
		"en": {"PROPERTY TAX REPORT", "Villa Cocody", "Q-778", "estimate", "Next due dates", "Being collected", "Services of the year", "To catch up"},
	} {
		out := renderWith(t, templates[0].HTMLTemplate, lang, data)
		if strings.Contains(out, "{{") {
			t.Errorf("%s: unrendered expression in\n%s", lang, out)
		}
		for _, w := range wants {
			if !strings.Contains(out, w) {
				t.Errorf("%s: %q missing", lang, w)
			}
		}
	}
}
