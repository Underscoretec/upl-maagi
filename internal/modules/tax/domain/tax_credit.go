package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// tax_credit.go — a credit reduces what remains to pay on an owner's tax file (property tax redesign §6.2
// part 7). A verified renter withholding proof is tax the renter already paid to the authority for the
// owner: it becomes one credit per fiscal year of the rent it covers, on the property and owner it belongs
// to.

// TaxCreditSourceRenterWithholding is a credit from a verified renter withholding proof.
const TaxCreditSourceRenterWithholding = "renter_withholding"

// TaxCredit is one credit on an owner's tax.
type TaxCredit struct {
	ID          domain.ID
	TenantID    domain.ID
	OwnerID     domain.ID
	PropertyID  domain.ID
	FiscalYear  int
	Source      string
	SourceID    domain.ID
	Amount      int64
	Currency    string
	Components  []string
	Description string
	CreatedBy   *domain.ID
	CreatedAt   time.Time
}

// WithheldByFiscalYear adds up withheld rent by the fiscal year of each rent period's start.
func WithheldByFiscalYear(rows []WithheldRent) map[int]int64 {
	out := map[int]int64{}
	for _, r := range rows {
		out[r.PeriodStart.Year()] += r.Amount
	}
	return out
}
