package documentgen

import (
	"strconv"
	"strings"

	aggPkg "maagi/internal/modules/owner/application/services/aggregator"
	"maagi/internal/shared/i18n"
)

// owner_statement_property_tax.go — the "Property tax" section of the owner statement as the template sees it
// (property tax redesign P0.4d, R5). The section is its own block, not part of the expenses, and it never changes the
// balance to remit: the assembler does not read it when it adds up. Every word comes from the statement language's
// message bundle, so the (French) template only lays out what it is given.

// propertyTaxAuthority names the country's tax authority in the statement language ("the DGI", "l'administration
// fiscale (DGI)"), or says "the tax authority" when the pack names none.
func propertyTaxAuthority(lang string, authority map[string]string) string {
	name := strings.TrimSpace(authority[lang])
	if name == "" {
		name = strings.TrimSpace(authority["en"])
	}
	if name == "" {
		return i18n.T(lang, "StatementPropertyTaxAuthorityFallback", nil)
	}
	return i18n.T(lang, "StatementPropertyTaxAuthorityNamed", map[string]interface{}{"Name": name})
}

// propertyTaxPaymentText words one payment: "Property tax paid to the DGI: instalment 2/4 2026, Villa Cocody".
func propertyTaxPaymentText(lang, authority string, p aggPkg.PropertyTaxPayment) string {
	byOwner := p.PaidBy == aggPkg.PropertyTaxPaidByOwner
	key := "StatementPropertyTaxPaymentAgency"
	if byOwner {
		key = "StatementPropertyTaxPaymentOwner"
	}
	data := map[string]interface{}{
		"Authority": authority,
		"Year":      strconv.Itoa(p.FiscalYear),
		"Property":  p.PropertyLabel,
		"Number":    p.InstalmentNumber,
		"Count":     p.InstalmentCount,
	}
	if p.InstalmentNumber <= 0 || p.InstalmentCount <= 0 {
		key += "Year"
	}
	return i18n.T(lang, key, data)
}

// propertyTaxReceiptText words the receipt status of a payment.
func propertyTaxReceiptText(lang string, p aggPkg.PropertyTaxPayment) string {
	number := strings.TrimSpace(p.ReceiptNumber)
	withNumber := map[string]interface{}{"Number": number}
	switch p.ReceiptStatus {
	case aggPkg.PropertyTaxReceiptVerified:
		if number == "" {
			return i18n.T(lang, "StatementPropertyTaxReceiptVerifiedNoNumber", nil)
		}
		return i18n.T(lang, "StatementPropertyTaxReceiptVerified", withNumber)
	case aggPkg.PropertyTaxReceiptReceived:
		if number == "" {
			return i18n.T(lang, "StatementPropertyTaxReceiptReceivedNoNumber", nil)
		}
		return i18n.T(lang, "StatementPropertyTaxReceiptReceived", withNumber)
	default:
		return i18n.T(lang, "StatementPropertyTaxReceiptMissing", nil)
	}
}

// propertyTaxTemplateData is the section for the template, nil when the statement has none. Amounts are minor
// units like every other figure of the statement.
func propertyTaxTemplateData(lang string, section *aggPkg.PropertyTaxSection) map[string]interface{} {
	if section.Empty() {
		return nil
	}
	authority := propertyTaxAuthority(lang, section.Authority)
	payments := make([]map[string]interface{}, 0, len(section.Payments))
	for _, p := range section.Payments {
		payments = append(payments, map[string]interface{}{
			"date":          p.Date,
			"description":   propertyTaxPaymentText(lang, authority, p),
			"amount":        p.Amount,
			"paidByYou":     p.PaidBy == aggPkg.PropertyTaxPaidByOwner,
			"receipt":       propertyTaxReceiptText(lang, p),
			"receiptStatus": p.ReceiptStatus,
		})
	}
	r := section.Reserve
	return map[string]interface{}{
		"hasReserve": r.Active(),
		"reserve": map[string]interface{}{
			"opening":  r.Opening,
			"setAside": r.SetAside,
			"paid":     r.Paid,
			"released": r.Released,
			"closing":  r.Closing,
		},
		"payments":    payments,
		"hasPayments": len(payments) > 0,
		"labels": map[string]interface{}{
			"title":         i18n.T(lang, "StatementPropertyTaxTitle", nil),
			"reserveTitle":  i18n.T(lang, "StatementPropertyTaxReserveTitle", nil),
			"opening":       i18n.T(lang, "StatementPropertyTaxReserveOpening", nil),
			"setAside":      i18n.T(lang, "StatementPropertyTaxReserveSetAside", nil),
			"paid":          i18n.T(lang, "StatementPropertyTaxReservePaid", map[string]interface{}{"Authority": authority}),
			"released":      i18n.T(lang, "StatementPropertyTaxReserveReleased", nil),
			"closing":       i18n.T(lang, "StatementPropertyTaxReserveClosing", nil),
			"paymentsTitle": i18n.T(lang, "StatementPropertyTaxPaymentsTitle", nil),
			"paidByYou":     i18n.T(lang, "StatementPropertyTaxPaidByYou", nil),
			"note":          i18n.T(lang, "StatementPropertyTaxNote", nil),
		},
	}
}
