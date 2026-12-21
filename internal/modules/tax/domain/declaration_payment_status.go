package domain

import "time"

// Payment status of a declaration on the Declarations screen, worked out from the quarterly
// installments of its tax account for the year. The same rule is written in SQL in the
// ListTaxDeclarationsPage query (tax_declaration.sql), which filters, counts and pages on it:
// keep the two in step.
//
// An installment is:
//   - paid    when the paid amount is at least the amount;
//   - overdue when it is not paid and its due date has passed;
//   - partial when something was paid and the due date has not passed;
//   - due     when nothing was paid and the due date is within the next 30 days;
//   - future  otherwise.
//
// A declaration is:
//   - overdue when any installment is overdue;
//   - partial when any installment is due and any is paid;
//   - due     when any installment is due and none is paid;
//   - paid    when no installment is overdue or due and at least one is paid;
//   - due     otherwise (no installment at all, or only partial or future ones).
const (
	DeclarationPaymentPaid    = "paid"
	DeclarationPaymentPartial = "partial"
	DeclarationPaymentDue     = "due"
	DeclarationPaymentOverdue = "overdue"

	InstallmentPaymentFuture = "future"
)

// DeclarationPaymentStatuses are the values the status filter accepts.
var DeclarationPaymentStatuses = []string{
	DeclarationPaymentPaid, DeclarationPaymentPartial, DeclarationPaymentDue, DeclarationPaymentOverdue,
}

// IsDeclarationPaymentStatus reports whether s is one of DeclarationPaymentStatuses.
func IsDeclarationPaymentStatus(s string) bool {
	for _, v := range DeclarationPaymentStatuses {
		if v == s {
			return true
		}
	}
	return false
}

// installmentDueSoonWindow is how far ahead an unpaid installment counts as due.
const installmentDueSoonWindow = 30 * 24 * time.Hour

// InstallmentPaymentStatus returns paid, overdue, partial, due or future for one installment
// as of now (amounts in minor units).
func InstallmentPaymentStatus(amount, paid int64, dueDate, now time.Time) string {
	switch {
	case paid >= amount:
		return DeclarationPaymentPaid
	case dueDate.Before(now):
		return DeclarationPaymentOverdue
	case paid > 0:
		return DeclarationPaymentPartial
	case !dueDate.After(now.Add(installmentDueSoonWindow)):
		return DeclarationPaymentDue
	default:
		return InstallmentPaymentFuture
	}
}

// DeclarationPaymentStatus returns paid, partial, due or overdue for a declaration whose
// tax account has the given installments for the year.
func DeclarationPaymentStatus(installments []*TaxInstallment, now time.Time) string {
	var hasPaid, hasDue, hasOverdue bool
	for _, inst := range installments {
		if inst == nil {
			continue
		}
		switch InstallmentPaymentStatus(inst.Amount.Amount, inst.PaidAmount.Amount, inst.DueDate, now) {
		case DeclarationPaymentPaid:
			hasPaid = true
		case DeclarationPaymentOverdue:
			hasOverdue = true
		case DeclarationPaymentDue:
			hasDue = true
		}
	}
	switch {
	case hasOverdue:
		return DeclarationPaymentOverdue
	case hasDue && hasPaid:
		return DeclarationPaymentPartial
	case hasDue:
		return DeclarationPaymentDue
	case hasPaid:
		return DeclarationPaymentPaid
	default:
		return DeclarationPaymentDue
	}
}
