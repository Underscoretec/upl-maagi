package documentgen

import (
	"context"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// ProformaComposer composes a proforma with the SAME engine as the first invoice, so the proforma the
// prospect negotiates on and the first invoice issued from it agree by construction. Implemented in
// bootstrap over the financial first-invoice previewer (consumer-owned port: documentgen stays free of
// the financial module).
type ProformaComposer interface {
	// ComposeForLease composes from a draft lease: its rent, type, term and per-lease inputs (L0→L3).
	ComposeForLease(ctx context.Context, tenantID, leaseID sharedDomain.ID) (*ProformaComposition, error)
	// ComposeForSample composes from the tenant's effective defaults (L0→L2) for a sample rent, used
	// while the prospect has no draft lease yet.
	ComposeForSample(ctx context.Context, tenantID sharedDomain.ID, rentMinor int64, currency, leaseType string) (*ProformaComposition, error)
}

// ProformaComposition is the composed proforma: its lines and total, plus the lease facts printed in
// the header. StartDate / TermMonths are set only when composed from a lease.
type ProformaComposition struct {
	Currency         string
	LeaseType        string // residential | commercial
	MonthlyRentMinor int64
	// MonthlyChargesMinor is the lease's monthly charges on top of rent (recurring fees); 0 without a lease.
	MonthlyChargesMinor int64
	Lines               []ProformaLine
	TotalMinor          int64
	StartDate           *time.Time
	TermMonths          int
}

// ProformaLine is one composed line (minor units). A discount has a negative TotalMinor.
type ProformaLine struct {
	Code           string
	Description    string
	Quantity       float64
	UnitPriceMinor int64
	TotalMinor     int64
}
