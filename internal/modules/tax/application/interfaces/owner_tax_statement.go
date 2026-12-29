package interfaces

import (
	"context"
	"time"

	"maagi/internal/shared/domain"
)

// owner_tax_statement.go — what the owner statement's "Property tax" section reads from the tax module (property tax
// redesign P0.4d). The owner module does not import the tax module: the bootstrap adapts this reader to the owner
// module's own port.

// OwnerTaxStatementLine is one tax payment as the statement lists it: one instalment, paid by the agency from the
// owner's reserve or by the owner, with the receipt that proves it.
type OwnerTaxStatementLine struct {
	// ID is the allocation (agency payment) or the payment row (owner payment).
	ID domain.ID
	// Date is when the payment was made: the allocation's sent date, or the owner payment's date (UTC).
	Date time.Time
	// Amount is minor units of Currency; for an allocation, what the payment paid on the instalment.
	Amount   int64
	Currency string
	// InstalmentNumber out of InstalmentCount; zero when the payment names no instalment.
	InstalmentNumber int
	InstalmentCount  int
	FiscalYear       int
	// PropertyLabel is the first property of the tax file's asset, else the asset's label.
	PropertyLabel string
	// ReceiptStatus is missing, received, verified (or statement for an opening payment); ReceiptNumber is the number
	// of the receipt that proves the payment, else the number typed with it.
	ReceiptStatus string
	ReceiptNumber string
}

// OwnerTaxStatementReader reads an owner's tax payments for the statement.
type OwnerTaxStatementReader interface {
	// AllocationLines returns the payments the agency made for the owner from the reserve, by allocation id (the
	// source of the reserve legs). Allocations of another owner are not returned.
	AllocationLines(ctx context.Context, tenantID, ownerID domain.ID, allocationIDs []domain.ID) ([]OwnerTaxStatementLine, error)
	// OwnerDirectLines returns the owner's own payments (source owner_direct, counted as paid) dated in [from, to].
	OwnerDirectLines(ctx context.Context, tenantID, ownerID domain.ID, from, to time.Time) ([]OwnerTaxStatementLine, error)
}
