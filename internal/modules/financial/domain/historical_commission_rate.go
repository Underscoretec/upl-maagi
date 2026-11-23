package domain

import (
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// HistoricalCommissionRate records the effective commission rate for a given owner
// during a specific period. Rows are populated by OwnerDisbursementImportProcessor
// (P6b) and consumed by CommissionLookupService (P6a) so that LedgerPostingService
// can apply per-statement commission accuracy to historical renter payments.
//
// The rate is stored as a percentage (0–100), not as a decimal (0–1).
// period_end is inclusive; the canonical query is:
//
//	WHERE period_start <= asOf AND asOf <= period_end
type HistoricalCommissionRate struct {
	// Primary key and tenant isolation.
	ID       sharedDomain.ID `json:"id"`
	TenantID sharedDomain.ID `json:"tenant_id"`

	// Owner this rate belongs to. No FK defined in DB to avoid cross-schema ordering.
	OwnerID sharedDomain.ID `json:"owner_id"`

	// PropertyID is nullable. NULL means the rate applies to all properties
	// for this owner in the given period (the common case for legacy CSV rows).
	PropertyID *sharedDomain.ID `json:"property_id,omitempty"`

	// Statement period (both inclusive).
	PeriodStart time.Time `json:"period_start"`
	PeriodEnd   time.Time `json:"period_end"`

	// Rate stored as a percentage value (0–100). Computed from the legacy CSV as:
	// (total_recouvre − total_depense − caution − solde_a_reverser + solde_anciens_restant)
	//   / total_recouvre × 100
	Rate float64 `json:"rate"`

	// SourceStatementID links back to the legacy idreleve column for audit.
	SourceStatementID *string `json:"source_statement_id,omitempty"`

	// Human-readable notes for manual corrections or import run metadata.
	Notes *string `json:"notes,omitempty"`

	// Audit timestamps.
	CreatedAt time.Time        `json:"created_at"`
	UpdatedAt time.Time        `json:"updated_at"`
	CreatedBy *sharedDomain.ID `json:"created_by,omitempty"`
}

// TableName returns the fully-qualified table name used by GORM.
func (HistoricalCommissionRate) TableName() string {
	return "financial.historical_commission_rates"
}

// NewHistoricalCommissionRate constructs a HistoricalCommissionRate with required fields.
// propertyID and sourceStatementID are optional (pass nil when not available).
func NewHistoricalCommissionRate(
	tenantID sharedDomain.ID,
	ownerID sharedDomain.ID,
	propertyID *sharedDomain.ID,
	periodStart time.Time,
	periodEnd time.Time,
	rate float64,
	sourceStatementID *string,
	createdBy *sharedDomain.ID,
) *HistoricalCommissionRate {
	return &HistoricalCommissionRate{
		TenantID:          tenantID,
		OwnerID:           ownerID,
		PropertyID:        propertyID,
		PeriodStart:       periodStart,
		PeriodEnd:         periodEnd,
		Rate:              rate,
		SourceStatementID: sourceStatementID,
		CreatedBy:         createdBy,
	}
}
