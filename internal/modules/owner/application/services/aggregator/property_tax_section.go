package aggregator

import (
	"context"

	sharedDomain "maagi/internal/shared/domain"
)

// property_tax_section.go — the "Property tax" section of the owner statement (property tax redesign P0.4d, R5).
//
// Tax paid from the owner's reserve is not a cost of the period: the money was set aside earlier and already left
// the balance to remit (the set-aside is an expense line of its month, the payment is not). The section only
// REPORTS the reserve and the tax payments of the period, so the balance to remit does not change.

// Who paid a property tax payment.
const (
	// PropertyTaxPaidByAgency is a payment the agency made to the tax authority from the owner's reserve.
	PropertyTaxPaidByAgency = "agency"
	// PropertyTaxPaidByOwner is a payment the owner made to the tax authority directly ("paid by you").
	PropertyTaxPaidByOwner = "owner"
)

// Receipt statuses of a payment as the statement shows them (the tax module's, copied: the owner module does not
// import tax internals).
const (
	PropertyTaxReceiptMissing  = "missing"
	PropertyTaxReceiptReceived = "received"
	PropertyTaxReceiptVerified = "verified"
)

// PropertyTaxReserve summarises the owner's tax reserve over the period, from the legs of the tax_reserve bucket.
// Opening + SetAside - Paid - Released = Closing. All amounts are minor units.
type PropertyTaxReserve struct {
	// Opening is the reserve at the start of the period (everything before it).
	Opening int64
	// SetAside is what was put into the reserve in the period (money out of the owner's available funds).
	SetAside int64
	// Paid is what left the reserve to pay the tax authority in the period.
	Paid int64
	// Released is what went back to the owner's available funds in the period.
	Released int64
	// Closing is the reserve at the end of the period.
	Closing int64
}

// Active reports whether the reserve did anything in the period or holds money: an owner with no reserve at all
// gets no reserve block.
func (r PropertyTaxReserve) Active() bool {
	return r.Opening != 0 || r.SetAside != 0 || r.Paid != 0 || r.Released != 0 || r.Closing != 0
}

// PropertyTaxPayment is one tax payment of the period: one instalment, paid by the agency from the reserve or by
// the owner.
type PropertyTaxPayment struct {
	// Date is DD/MM/YYYY, like the expense lines.
	Date string
	// PaidBy is PropertyTaxPaidByAgency or PropertyTaxPaidByOwner.
	PaidBy string
	// FiscalYear is the year of the tax file; InstalmentNumber and InstalmentCount say "2 of 4" (zero: the payment
	// names no instalment).
	FiscalYear       int
	InstalmentNumber int
	InstalmentCount  int
	// PropertyLabel is the property (or taxable asset) the tax is for.
	PropertyLabel string
	// Amount is minor units: for an agency payment what left the reserve.
	Amount int64
	// ReceiptStatus is missing, received or verified; ReceiptNumber is the DGI receipt's number once there is one.
	ReceiptStatus string
	ReceiptNumber string
}

// PropertyTaxSection is what the statement shows about property tax for the period.
type PropertyTaxSection struct {
	Currency string
	// Authority is the short name of the country's tax authority per language ("DGI" for Côte d'Ivoire), from the
	// country pack. Empty: the statement says "the tax authority".
	Authority map[string]string
	Reserve   PropertyTaxReserve
	// Payments are the period's tax payments, oldest first.
	Payments []PropertyTaxPayment
}

// Empty reports whether the section has nothing to show: no reserve activity and no tax payment in the period.
func (s *PropertyTaxSection) Empty() bool {
	return s == nil || (!s.Reserve.Active() && len(s.Payments) == 0)
}

// PropertyTaxReader reads an owner's property tax for a period. Implemented in the bootstrap over the financial
// ledger (the reserve) and the tax module (the payments), so the owner module imports neither. A nil section means
// nothing to show.
type PropertyTaxReader interface {
	PropertyTaxForPeriod(ctx context.Context, tenantID, ownerID sharedDomain.ID, period Period) (*PropertyTaxSection, error)
}

// WithPropertyTaxReader wires the optional property tax reader. Unset, the statement has no Property tax section.
func (a *ownerStatementAggregatorImpl) WithPropertyTaxReader(r PropertyTaxReader) {
	a.propertyTaxReader = r
}

// PropertyTaxReaderSetter lets the bootstrap wire the reader without widening the public aggregator interface.
type PropertyTaxReaderSetter interface {
	WithPropertyTaxReader(r PropertyTaxReader)
}

// propertyTaxForPeriod reads the section. A failed read is not fatal, like the expenses: the statement is still
// right without a section that only reports (the balance to remit does not depend on it).
func (a *ownerStatementAggregatorImpl) propertyTaxForPeriod(ctx context.Context, tenantID, ownerID sharedDomain.ID, period Period) *PropertyTaxSection {
	if a.propertyTaxReader == nil {
		return nil
	}
	section, err := a.propertyTaxReader.PropertyTaxForPeriod(ctx, tenantID, ownerID, period)
	if err != nil {
		a.logger.Warn("Failed to read the property tax section — left out of the statement",
			sharedDomain.Field{Key: "owner_id", Value: ownerID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
		return nil
	}
	if section.Empty() {
		return nil
	}
	return section
}
