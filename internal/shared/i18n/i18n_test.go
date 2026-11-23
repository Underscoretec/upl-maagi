package i18n

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M) {
	Init()
	m.Run()
}

// ── T() basic translation ──

func TestT_English(t *testing.T) {
	msg := T("en", "RentLineItemDescription", map[string]interface{}{"Month": "Apr 2026"})
	assert.Equal(t, "Rent for Apr 2026", msg)
}

func TestT_French(t *testing.T) {
	msg := T("fr", "RentLineItemDescription", map[string]interface{}{"Month": "Avr 2026"})
	assert.Equal(t, "Loyer pour Avr 2026", msg)
}

func TestT_FallbackToEnglish(t *testing.T) {
	// Unknown language falls back to English
	msg := T("de", "SecurityDepositApplied", nil)
	assert.Equal(t, "Security deposit applied to settlement", msg)
}

func TestT_UnknownKey(t *testing.T) {
	// Unknown key returns the key itself
	msg := T("en", "NonExistentKey", nil)
	assert.Equal(t, "NonExistentKey", msg)
}

func TestT_NilBundle(t *testing.T) {
	// Before Init(), bundle is nil — should not panic
	oldBundle := bundle
	bundle = nil
	msg := T("en", "RentLineItemDescription", nil)
	assert.Equal(t, "RentLineItemDescription", msg, "Should return key when bundle is nil")
	bundle = oldBundle
}

// ── T() all Category A messages ──

func TestT_InvoicePreviewTitle(t *testing.T) {
	en := T("en", "InvoicePreviewTitle", map[string]interface{}{"Month": "Jun 2026"})
	fr := T("fr", "InvoicePreviewTitle", map[string]interface{}{"Month": "Juin 2026"})
	assert.Equal(t, "Rent - Jun 2026", en)
	assert.Equal(t, "Loyer - Juin 2026", fr)
}

func TestT_LeaseAgreementTitle(t *testing.T) {
	en := T("en", "LeaseAgreementTitle", map[string]interface{}{"ID": "a1b2c3d4"})
	fr := T("fr", "LeaseAgreementTitle", map[string]interface{}{"ID": "a1b2c3d4"})
	assert.Equal(t, "Lease Agreement - a1b2c3d4", en)
	assert.Equal(t, "Contrat de bail - a1b2c3d4", fr)
}

func TestT_LeaseAgreementDescription(t *testing.T) {
	en := T("en", "LeaseAgreementDescription", map[string]interface{}{"ID": "prop-001"})
	fr := T("fr", "LeaseAgreementDescription", map[string]interface{}{"ID": "prop-001"})
	assert.Equal(t, "Lease agreement for property prop-001", en)
	assert.Contains(t, fr, "Contrat de bail")
}

func TestT_LeaseAgreementDateRange(t *testing.T) {
	data := map[string]interface{}{"Start": "01/06/2026", "End": "31/05/2027"}
	en := T("en", "LeaseAgreementDateRange", data)
	fr := T("fr", "LeaseAgreementDateRange", data)
	assert.Contains(t, en, "from 01/06/2026 to 31/05/2027")
	assert.Contains(t, fr, "du 01/06/2026 au 31/05/2027")
}

func TestT_SettlementDeduction(t *testing.T) {
	data := map[string]interface{}{"Type": "unpaid_rent", "Description": "March 2026"}
	en := T("en", "SettlementDeduction", data)
	fr := T("fr", "SettlementDeduction", data)
	assert.Contains(t, en, "Settlement:")
	assert.Contains(t, fr, "Règlement")
}

func TestT_SecurityDeposit(t *testing.T) {
	en := T("en", "SecurityDepositApplied", nil)
	fr := T("fr", "SecurityDepositApplied", nil)
	assert.Equal(t, "Security deposit applied to settlement", en)
	assert.Equal(t, "Caution appliquée au règlement", fr)

	en = T("en", "SecurityDepositRefund", nil)
	fr = T("fr", "SecurityDepositRefund", nil)
	assert.Contains(t, en, "refund")
	assert.Contains(t, fr, "Remboursement")
}

// ── TPlural() ──

func TestTPlural_English_Singular(t *testing.T) {
	msg := TPlural("en", "ReminderSubjectDue", 1, nil)
	assert.Equal(t, "Rent Payment Reminder - Due in 1 day", msg)
}

func TestTPlural_English_Plural(t *testing.T) {
	msg := TPlural("en", "ReminderSubjectDue", 3, nil)
	assert.Equal(t, "Rent Payment Reminder - Due in 3 days", msg)
}

func TestTPlural_French_Singular(t *testing.T) {
	msg := TPlural("fr", "ReminderSubjectDue", 1, nil)
	assert.Contains(t, msg, "1 jour")
	assert.NotContains(t, msg, "jours")
}

func TestTPlural_French_Plural(t *testing.T) {
	msg := TPlural("fr", "ReminderSubjectDue", 5, nil)
	assert.Contains(t, msg, "5 jours")
}

func TestTPlural_Overdue(t *testing.T) {
	en := TPlural("en", "ReminderSubjectOverdue", 7, nil)
	fr := TPlural("fr", "ReminderSubjectOverdue", 7, nil)
	assert.Contains(t, en, "URGENT")
	assert.Contains(t, en, "7 days past due")
	assert.Contains(t, fr, "URGENT")
	assert.Contains(t, fr, "7 jours de retard")
}

func TestTPlural_LeaseExpiry(t *testing.T) {
	en := TPlural("en", "ReminderSubjectExpiry", 30, nil)
	fr := TPlural("fr", "ReminderSubjectExpiry", 30, nil)
	assert.Contains(t, en, "30 days remaining")
	assert.Contains(t, fr, "30 jours restants")
}

func TestTPlural_ReminderBodies(t *testing.T) {
	data := map[string]interface{}{
		"Amount":     "150,000 XOF",
		"DueDate":    "15/06/2026",
		"TotalDue":   "175,000 XOF",
		"ExpiryDate": "31/12/2026",
	}

	due := TPlural("fr", "ReminderBodyDue", 5, data)
	assert.Contains(t, due, "150,000 XOF")
	assert.Contains(t, due, "15/06/2026")
	assert.Contains(t, due, "5 jours")

	overdue := TPlural("fr", "ReminderBodyOverdue", 10, data)
	assert.Contains(t, overdue, "URGENT")
	assert.Contains(t, overdue, "10 jours")
	assert.Contains(t, overdue, "175,000 XOF")

	expiry := TPlural("fr", "ReminderBodyExpiry", 60, data)
	assert.Contains(t, expiry, "31/12/2026")
	assert.Contains(t, expiry, "60 jours")
}

// ── Urgency Banners ──

func TestTPlural_UrgencyBanners(t *testing.T) {
	data := map[string]interface{}{"Amount": "350000", "Currency": "XOF"}

	overdue := TPlural("fr", "UrgencyBannerOverdue", 3, data)
	assert.Contains(t, overdue, "350000")
	assert.Contains(t, overdue, "XOF")
	assert.Contains(t, overdue, "3 jours")

	dueSoon := TPlural("en", "UrgencyBannerDueSoon", 1, data)
	assert.Contains(t, dueSoon, "1 day")
	assert.NotContains(t, dueSoon, "days")

	leaseExp := TPlural("fr", "UrgencyBannerLeaseExpiring", 14, data)
	assert.Contains(t, leaseExp, "14 jours")
}

// ── ResolveLanguage() ──

func TestResolveLanguage(t *testing.T) {
	assert.Equal(t, "fr", ResolveLanguage("fr", "en", "en"))
	assert.Equal(t, "en", ResolveLanguage("", "en", "fr"))
	assert.Equal(t, "fr", ResolveLanguage("", "", "fr"))
	assert.Equal(t, "en", ResolveLanguage("", "", ""))
}

// ── FormatMonthYear() ──

func TestFormatMonthYear_English(t *testing.T) {
	dt := time.Date(2026, time.April, 15, 0, 0, 0, 0, time.UTC)
	result := FormatMonthYear(dt, "en")
	assert.Equal(t, "Apr 2026", result)
}

func TestFormatMonthYear_French(t *testing.T) {
	dt := time.Date(2026, time.April, 15, 0, 0, 0, 0, time.UTC)
	result := FormatMonthYear(dt, "fr")
	assert.Equal(t, "Avr 2026", result)
}

func TestFormatMonthYear_AllMonths_French(t *testing.T) {
	expected := []string{"Janv", "Févr", "Mars", "Avr", "Mai", "Juin", "Juil", "Août", "Sept", "Oct", "Nov", "Déc"}
	for i, exp := range expected {
		dt := time.Date(2026, time.Month(i+1), 1, 0, 0, 0, 0, time.UTC)
		result := FormatMonthOnly(dt, "fr")
		assert.Equal(t, exp, result, "Month %d should be %s", i+1, exp)
	}
}

// ── End-to-end: Bug #390 repro ──

func TestBug390_InvoiceDescriptionInFrench(t *testing.T) {
	// Before fix: fmt.Sprintf("Rent for %s", monthStart.Format("Jan 2006"))
	// After fix: i18n.T("fr", "RentLineItemDescription", map[string]interface{}{"Month": FormatMonthYear(...)})
	dt := time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC)
	month := FormatMonthYear(dt, "fr")
	msg := T("fr", "RentLineItemDescription", map[string]interface{}{"Month": month})
	assert.Equal(t, "Loyer pour Avr 2026", msg)
	assert.NotContains(t, msg, "Rent", "Should not contain English text")
}

func TestBug390_ReminderSubjectInFrench(t *testing.T) {
	msg := TPlural("fr", "ReminderSubjectDue", 5, nil)
	require.Contains(t, msg, "Rappel")
	assert.NotContains(t, msg, "Reminder", "Should not contain English text")
	assert.Contains(t, msg, "5 jours")
}

func TestBug390_UrgencyBannerInFrench(t *testing.T) {
	msg := TPlural("fr", "UrgencyBannerOverdue", 7, map[string]interface{}{
		"Amount":   "350000",
		"Currency": "XOF",
	})
	assert.Contains(t, msg, "loyer")
	assert.NotContains(t, msg, "Rent", "Should not contain English text")
	assert.Contains(t, msg, "7 jours")
}

// ── Email body templates ──

func TestEmailBodyRentDue_English(t *testing.T) {
	msg := T("en", "EmailBodyRentDue", map[string]interface{}{
		"TenantName":   "John Doe",
		"AmountDue":    "250,000 FCFA",
		"DueDate":      "May 5, 2026",
		"DaysUntilDue": 3,
	})
	assert.Contains(t, msg, "Dear John Doe")
	assert.Contains(t, msg, "250,000 FCFA")
	assert.Contains(t, msg, "May 5, 2026")
}

func TestEmailBodyRentDue_French(t *testing.T) {
	msg := T("fr", "EmailBodyRentDue", map[string]interface{}{
		"TenantName":   "Jean Dupont",
		"AmountDue":    "250 000 FCFA",
		"DueDate":      "05/05/2026",
		"DaysUntilDue": 3,
	})
	assert.Contains(t, msg, "Cher(e) Jean Dupont")
	assert.Contains(t, msg, "250 000 FCFA")
	assert.NotContains(t, msg, "Dear", "Should not contain English text")
}

func TestEmailBodyOverdue_French(t *testing.T) {
	msg := T("fr", "EmailBodyOverdue", map[string]interface{}{
		"TenantName":  "Jean Dupont",
		"AmountDue":   "250 000 FCFA",
		"LateFee":     "12 500 FCFA",
		"TotalDue":    "262 500 FCFA",
		"DueDate":     "01/04/2026",
		"DaysOverdue":  15,
	})
	assert.Contains(t, msg, "URGENT")
	assert.Contains(t, msg, "Cher(e) Jean Dupont")
	assert.Contains(t, msg, "262 500 FCFA")
	assert.NotContains(t, msg, "Dear", "Should not contain English text")
}

func TestEmailBodyLeaseExpiry_French(t *testing.T) {
	msg := T("fr", "EmailBodyLeaseExpiry", map[string]interface{}{
		"TenantName":      "Jean Dupont",
		"LeaseEndDate":    "30/06/2026",
		"DaysUntilExpiry": 30,
		"RenewalText":     "",
	})
	assert.Contains(t, msg, "Cher(e) Jean Dupont")
	assert.Contains(t, msg, "30/06/2026")
	assert.NotContains(t, msg, "Dear", "Should not contain English text")
}

func TestEmailRenewalEligible_French(t *testing.T) {
	msg := T("fr", "EmailRenewalEligible", nil)
	assert.Contains(t, msg, "renouvellement")
	assert.NotContains(t, msg, "renewal", "Should not contain English text")
}

// ── FormatDate / FormatDateTime ──

func TestFormatDate_English(t *testing.T) {
	dt := time.Date(2026, time.January, 15, 0, 0, 0, 0, time.UTC)
	assert.Equal(t, "January 15, 2026", FormatDate(dt, "en"))
}

func TestFormatDate_French(t *testing.T) {
	dt := time.Date(2026, time.January, 15, 0, 0, 0, 0, time.UTC)
	assert.Equal(t, "15 Janvier 2026", FormatDate(dt, "fr"))
}

func TestFormatDate_AllMonths_French(t *testing.T) {
	expected := []string{"Janvier", "Février", "Mars", "Avril", "Mai", "Juin", "Juillet", "Août", "Septembre", "Octobre", "Novembre", "Décembre"}
	for i, exp := range expected {
		dt := time.Date(2026, time.Month(i+1), 1, 0, 0, 0, 0, time.UTC)
		result := FormatDate(dt, "fr")
		assert.Contains(t, result, exp, "Month %d should contain %s", i+1, exp)
	}
}

func TestFormatDateTime_French(t *testing.T) {
	dt := time.Date(2026, time.April, 2, 14, 30, 45, 0, time.UTC)
	assert.Equal(t, "2 Avril 2026 14:30:45", FormatDateTime(dt, "fr"))
}

func TestFormatDateTime_English(t *testing.T) {
	dt := time.Date(2026, time.April, 2, 14, 30, 45, 0, time.UTC)
	assert.Equal(t, "April 2, 2026 14:30:45", FormatDateTime(dt, "en"))
}

// ── P3 Ledger Description Keys ──

func TestLedgerHistoricalRentPayment_English(t *testing.T) {
	msg := T("en", "LedgerHistoricalRentPayment", map[string]interface{}{"JobID": "job-abc-123"})
	assert.Equal(t, "Historical rent payment (imported, job job-abc-123)", msg)
}

func TestLedgerHistoricalRentPayment_French(t *testing.T) {
	msg := T("fr", "LedgerHistoricalRentPayment", map[string]interface{}{"JobID": "job-abc-123"})
	assert.Equal(t, "Paiement de loyer historique (importé, job job-abc-123)", msg)
	assert.NotContains(t, msg, "Historical", "should not contain English text")
}

func TestLedgerNetOfCommission_English(t *testing.T) {
	msg := T("en", "LedgerNetOfCommission", map[string]interface{}{
		"Description": "Rent payment received",
		"Rate":        "8.5",
	})
	assert.Equal(t, "Rent payment received (net of 8.5% commission)", msg)
}

func TestLedgerNetOfCommission_French(t *testing.T) {
	msg := T("fr", "LedgerNetOfCommission", map[string]interface{}{
		"Description": "Paiement de loyer reçu",
		"Rate":        "8.5",
	})
	assert.Equal(t, "Paiement de loyer reçu (déduction faite de la commission de 8.5%)", msg)
	assert.NotContains(t, msg, "net of", "should not contain English text")
}

func TestLedgerCommissionOnRent_English(t *testing.T) {
	msg := T("en", "LedgerCommissionOnRent", map[string]interface{}{"Rate": "5.0"})
	assert.Equal(t, "Commission on rent payment (5.0%)", msg)
}

func TestLedgerCommissionOnRent_French(t *testing.T) {
	msg := T("fr", "LedgerCommissionOnRent", map[string]interface{}{"Rate": "5.0"})
	assert.Equal(t, "Commission sur paiement de loyer (5.0%)", msg)
	assert.NotContains(t, msg, "Commission on rent", "should not contain English text")
}

func TestLedgerOwnerPayout_English(t *testing.T) {
	msg := T("en", "LedgerOwnerPayout", nil)
	assert.Equal(t, "Owner payout", msg)
}

func TestLedgerOwnerPayout_French(t *testing.T) {
	msg := T("fr", "LedgerOwnerPayout", nil)
	assert.Equal(t, "Versement au propriétaire", msg)
	assert.NotContains(t, msg, "Owner payout", "should not contain English text")
}

func TestLedgerOpeningBalance_English(t *testing.T) {
	msg := T("en", "LedgerOpeningBalance", nil)
	assert.Equal(t, "Opening balance (imported from legacy system)", msg)
}

func TestLedgerOpeningBalance_French(t *testing.T) {
	msg := T("fr", "LedgerOpeningBalance", nil)
	assert.Equal(t, "Solde reporté du système précédent", msg)
	assert.NotContains(t, msg, "Opening balance", "should not contain English text")
}

func TestLedgerKeys_FallbackToEnglish_OnUnknownLocale(t *testing.T) {
	// Unknown locale falls back to English for all 5 new keys.
	keys := []string{
		"LedgerOwnerPayout",
		"LedgerOpeningBalance",
	}
	for _, key := range keys {
		msg := T("de", key, nil)
		// Must not return the key name itself (meaning it fell back to English successfully)
		assert.NotEqual(t, key, msg, "key %s should fall back to English, not return bare key", key)
	}
}

func TestLedgerNetOfCommission_FallbackToEnglish(t *testing.T) {
	msg := T("xx", "LedgerNetOfCommission", map[string]interface{}{
		"Description": "Rent payment",
		"Rate":        "10.0",
	})
	// Falls back to English
	assert.Contains(t, msg, "net of 10.0% commission")
}

func TestLedgerHistoricalRentPayment_JobIDTemplateSubstitution(t *testing.T) {
	jobID := "550e8400-e29b-41d4-a716-446655440000"
	en := T("en", "LedgerHistoricalRentPayment", map[string]interface{}{"JobID": jobID})
	fr := T("fr", "LedgerHistoricalRentPayment", map[string]interface{}{"JobID": jobID})
	assert.Contains(t, en, jobID, "EN: JobID must be substituted")
	assert.Contains(t, fr, jobID, "FR: JobID must be substituted")
}

// ── LangFromAcceptHeader ──
//
// Retained even though auth errors no longer use it — backend-rendered
// artifacts (PDFs, email bodies) still need a way to resolve the request
// language from the Accept-Language header.

func TestLangFromAcceptHeader(t *testing.T) {
	cases := []struct {
		header   string
		expected string
	}{
		{"fr-FR,fr;q=0.9,en;q=0.8", "fr"},
		{"fr", "fr"},
		{"en-US,en;q=0.9", "en"},
		{"", "en"},
		{"de-DE,de;q=0.9", "en"}, // unsupported → en
		{"fr;q=0.8,en;q=0.5", "fr"},
	}
	for _, tc := range cases {
		got := LangFromAcceptHeader(tc.header)
		assert.Equal(t, tc.expected, got, "header=%q", tc.header)
	}
}

// ── P3 (Bug A): LedgerHistoricalRentCharge ──

func TestLedgerHistoricalRentCharge_English(t *testing.T) {
	msg := T("en", "LedgerHistoricalRentCharge", map[string]interface{}{"JobID": "job-abc-123"})
	assert.Equal(t, "Historical rent charge (imported, job job-abc-123)", msg)
}

func TestLedgerHistoricalRentCharge_French(t *testing.T) {
	msg := T("fr", "LedgerHistoricalRentCharge", map[string]interface{}{"JobID": "job-abc-123"})
	assert.Equal(t, "Charge de loyer historique (importé, lot job-abc-123)", msg)
	assert.NotContains(t, msg, "Historical", "should not contain English text")
}

func TestLedgerHistoricalRentCharge_JobIDSubstitution(t *testing.T) {
	jobID := "550e8400-e29b-41d4-a716-446655440000"
	en := T("en", "LedgerHistoricalRentCharge", map[string]interface{}{"JobID": jobID})
	fr := T("fr", "LedgerHistoricalRentCharge", map[string]interface{}{"JobID": jobID})
	assert.Contains(t, en, jobID, "EN: JobID must be substituted")
	assert.Contains(t, fr, jobID, "FR: JobID must be substituted")
}

func TestLedgerHistoricalRentCharge_FallbackToEnglish(t *testing.T) {
	msg := T("de", "LedgerHistoricalRentCharge", map[string]interface{}{"JobID": "job-x"})
	assert.Contains(t, msg, "Historical rent charge", "should fall back to English")
	assert.Contains(t, msg, "job-x")
}
