package rendering

import (
	"strings"
	"testing"
)

// The owner account statement shows the Property tax section (reserve, payments of the period, receipt status) from
// the words the assembler hands it, and shows nothing when the statement has no such section.
func TestOwnerAccountStatementTemplate_PropertyTaxSection(t *testing.T) {
	html := hbsTemplate(t, "owner_account_statement_modern.hbs")
	section := map[string]interface{}{
		"hasReserve": true,
		"reserve": map[string]interface{}{
			"opening": 120000, "setAside": 50000, "paid": 90000, "released": 0, "closing": 80000,
		},
		"hasPayments": true,
		"payments": []map[string]interface{}{
			{"date": "10/04/2026", "description": "Impôt foncier versé à l'administration fiscale (DGI) : échéance 2/4 2026, Villa Cocody",
				"amount": 90000, "paidByYou": false, "receipt": "Quittance Q-778 vérifiée"},
			{"date": "15/04/2026", "description": "Impôt foncier payé par vous à l'administration fiscale (DGI) : échéance 3/4 2026, Villa Cocody",
				"amount": 30000, "paidByYou": true, "receipt": "Quittance manquante"},
		},
		"labels": map[string]interface{}{
			"title": "Impôt foncier", "reserveTitle": "Réserve d'impôt", "opening": "Réserve en début de période",
			"setAside": "Mis de côté sur la période", "paid": "Versé à l'administration fiscale (DGI)", "released": "Libéré à votre profit",
			"closing": "Réserve en fin de période", "paymentsTitle": "Paiements de la période", "paidByYou": "Payé par vous",
			"note": "Les paiements faits sur la réserve ne changent pas le solde à reverser.",
		},
	}
	with := renderWith(t, html, "fr", map[string]interface{}{"currency": "XOF", "balanceToRemit": 310000, "propertyTax": section})
	for _, want := range []string{
		"Impôt foncier", "Réserve en début de période", "Réserve en fin de période",
		"échéance 2/4 2026, Villa Cocody", "Quittance Q-778 vérifiée", "Quittance manquante", "Payé par vous",
		"ne changent pas le solde",
	} {
		if !strings.Contains(strings.ReplaceAll(with, "&#39;", "'"), want) {
			t.Errorf("the Property tax section is missing %q", want)
		}
	}
	// The section sits after the general summary, so it cannot read as part of the balance.
	if strings.Index(with, "Solde &agrave; reverser au") > strings.Index(with, "Paiements de la période") {
		t.Errorf("the Property tax section comes after the balance to remit")
	}

	without := renderWith(t, html, "fr", map[string]interface{}{"currency": "XOF", "balanceToRemit": 310000})
	if strings.Contains(without, "Paiements de la période") || strings.Contains(without, "Réserve d'impôt") {
		t.Errorf("no Property tax section when the statement has none")
	}
}
