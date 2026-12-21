package modules

import (
	"context"
	"time"

	"maagi/cmd/api/bootstrap"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	propertyDomain "maagi/internal/modules/property/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// unitLeaseSummaryAdapter bridges the property module's UnitLeaseSummaryReader
// port to the rental lease repository (renter name, dates) and the financial
// invoice repository (what the renter owes now), so a units table can show the
// occupying lease without property importing rental or financial. Both
// repositories are resolved at call time (they start after property); when one is
// missing its part is left out, not an error.
type unitLeaseSummaryAdapter struct {
	repos *bootstrap.RepositoryRegistry
}

func newUnitLeaseSummaryAdapter(repos *bootstrap.RepositoryRegistry) *unitLeaseSummaryAdapter {
	return &unitLeaseSummaryAdapter{repos: repos}
}

func (a *unitLeaseSummaryAdapter) LeaseSummaries(ctx context.Context, tenantID sharedDomain.ID, leaseIDs []sharedDomain.ID) (map[sharedDomain.ID]propertyDomain.UnitLeaseSummary, error) {
	out := make(map[sharedDomain.ID]propertyDomain.UnitLeaseSummary, len(leaseIDs))
	rentalRepo, ok := a.repos.Get("rental.rental").(rentalDomain.RentalRepository)
	if !ok || rentalRepo.Leases() == nil {
		return out, nil
	}
	leaseRepo := rentalRepo.Leases()
	invoices, _ := a.repos.Get("financial.invoice").(*financialRepos.InvoiceRepository)

	now := time.Now().UTC()
	for _, id := range leaseIDs {
		l, err := leaseRepo.GetByIDWithTenant(ctx, id, tenantID)
		if err != nil || l == nil {
			continue
		}
		sum := propertyDomain.UnitLeaseSummary{
			LeaseID:     l.ID,
			LeaseNumber: l.LeaseNumber,
			Status:      string(l.Status),
			StartDate:   l.StartDate,
			EndDate:     l.EndDate,
			MoveInDate:  l.MoveInDate,
			MonthlyRent: l.MonthlyRent.Amount,
			Currency:    l.MonthlyRent.Currency,
		}
		sum.RenterID = l.RenterID
		if l.RenterName != nil {
			sum.RenterName = *l.RenterName
		}
		if invoices != nil {
			// Arrears due now: the same figure as the lease's payment summary.
			if f, err := invoices.LeaseInvoiceSummaryFiguresForLease(ctx, l.ID, tenantID, l.StartDate, now, now); err == nil {
				sum.Balance = f.ArrearsDue
			}
		}
		out[l.ID] = sum
	}
	return out, nil
}
