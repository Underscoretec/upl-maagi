package services

import (
	"context"
	"time"

	financialDomain "maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// CommissionLookupService is the real implementation of the CommissionLookupService
// interface defined in the import module's ledger_posting_service.go (P1 stub).
//
// It queries financial.historical_commission_rates — populated by
// OwnerDisbursementImportProcessor (P6b) — to return the per-statement commission
// rate that was actually applied to a given owner during a given period.
//
// The returned rate is a percentage (0–100) matching the database storage
// convention. Callers in LedgerPostingService convert to a decimal fraction
// (÷ 100) before arithmetic.
type CommissionLookupService struct {
	repo   financialDomain.HistoricalCommissionRateRepository
	logger sharedDomain.Logger
}

// NewCommissionLookupService constructs a CommissionLookupService.
func NewCommissionLookupService(
	repo financialDomain.HistoricalCommissionRateRepository,
	logger sharedDomain.Logger,
) *CommissionLookupService {
	return &CommissionLookupService{
		repo:   repo,
		logger: logger,
	}
}

// GetRateAt returns the historical commission rate (as a *float64 percentage,
// e.g. 8.5 for 8.5%) for the given owner on the given date within the given
// tenant.
//
//   - Returns (&rate, nil) when a matching row is found.
//   - Returns (nil, nil) when no row covers the requested date (normal for pre-
//     import periods; callers fall through to the owner's current rate).
//   - Returns (nil, err) on a database error so callers can decide whether to
//     abort or fall through.
//
// The method signature exactly matches the CommissionLookupService interface
// declared in internal/modules/import/application/services/ledger_posting_service.go.
func (s *CommissionLookupService) GetRateAt(
	ctx context.Context,
	ownerID sharedDomain.ID,
	asOf time.Time,
	tenantID sharedDomain.ID,
) (*float64, error) {
	row, err := s.repo.FindRateAt(ctx, ownerID, asOf, tenantID)
	if err != nil {
		s.logger.Warn("CommissionLookupService.GetRateAt: DB error; falling through to default rate",
			sharedDomain.Field{Key: "owner_id", Value: ownerID},
			sharedDomain.Field{Key: "as_of", Value: asOf},
			sharedDomain.Field{Key: "tenant_id", Value: tenantID},
			sharedDomain.Field{Key: "error", Value: err.Error()},
		)
		return nil, err
	}

	if row == nil {
		// No historical rate on record — caller falls through to owner's current rate.
		return nil, nil
	}

	rate := row.Rate
	return &rate, nil
}
