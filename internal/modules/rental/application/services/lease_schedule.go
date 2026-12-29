package services

import (
	"context"
	"fmt"
	"time"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// ValidateLease validates a lease and returns validation results
func (s *LeaseService) ValidateLease(ctx context.Context, leaseID, tenantID domain.ID) (*LeaseValidationResponse, error) {
	// Get the lease
	lease, err := s.leaseRepo.GetByID(ctx, leaseID)
	if err != nil {
		return nil, ErrLeaseNotFound
	}

	// Verify tenant access
	if lease.TenantID != tenantID {
		return nil, ErrUnauthorizedLeaseAccess
	}

	// Validate the lease
	result := lease.Validate()
	canActivate, _ := lease.CanActivate()

	return &LeaseValidationResponse{
		IsValid:     result.IsValid,
		CanActivate: canActivate,
		Errors:      result.Errors,
		Warnings:    result.Warnings,
	}, nil
}

// GetLeasePaymentSummary returns an aggregated payment summary for the given lease
// over the requested date range. When from/to are empty strings the method falls
// back to the lease's start_date and today respectively.
func (s *LeaseService) GetLeasePaymentSummary(ctx context.Context, leaseID, tenantID domain.ID, fromStr, toStr string) (*rentalDomain.LeasePaymentSummary, error) {
	const dateLayout = "2006-01-02"

	var from, to time.Time
	var err error

	// Resolve the "to" boundary first — we need it for the lease lookup too.
	if toStr != "" {
		to, err = time.Parse(dateLayout, toStr)
		if err != nil {
			return nil, fmt.Errorf("invalid 'to' date: %w", err)
		}
		// Make the boundary inclusive: use end-of-day UTC.
		to = time.Date(to.Year(), to.Month(), to.Day(), 23, 59, 59, 0, time.UTC)
	} else {
		now := time.Now().UTC()
		to = time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 0, time.UTC)
	}

	// Resolve the "from" boundary.
	if fromStr != "" {
		from, err = time.Parse(dateLayout, fromStr)
		if err != nil {
			return nil, fmt.Errorf("invalid 'from' date: %w", err)
		}
		from = time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, time.UTC)
	} else {
		// Default: lease start_date.
		lease, err := s.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID)
		if err != nil {
			return nil, ErrLeaseNotFound
		}
		from = time.Date(lease.StartDate.Year(), lease.StartDate.Month(), lease.StartDate.Day(), 0, 0, 0, 0, time.UTC)
	}

	if from.After(to) {
		if toStr != "" {
			return nil, ErrInvalidSummaryRange
		}
		// A lease that has not started: "to" defaulted to today, before the lease's
		// start. Report the start day itself (nothing billed yet) rather than fail.
		to = time.Date(from.Year(), from.Month(), from.Day(), 23, 59, 59, 0, time.UTC)
	}

	// The summary comes from the lease's invoices.
	lease, err := s.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID)
	if err != nil {
		return nil, ErrLeaseNotFound
	}
	currency := lease.MonthlyRent.Currency
	if currency == "" {
		currency = "XOF"
	}
	period := rentalDomain.PaymentSummaryPeriod{From: from.Format(dateLayout), To: to.Format(dateLayout)}

	// Prefer the fuller summary reader (arrears due now, receipt/overdue
	// counts, collection rate on billed-to-date).
	if s.invoiceSummary != nil {
		f, err := s.invoiceSummary.SummaryForLease(ctx, leaseID, tenantID, from, to, time.Now().UTC())
		if err != nil {
			return nil, fmt.Errorf("lease invoice summary: %w", err)
		}
		var rate float64
		if f.BilledToDate > 0 {
			rate = float64(f.CollectedToDate) / float64(f.BilledToDate) * 100
		}
		return &rentalDomain.LeasePaymentSummary{
			Period:           period,
			TotalDue:         float64(f.Billed),
			TotalPaid:        float64(f.Collected),
			TotalArrears:     float64(f.ArrearsDue),
			TotalOutstanding: float64(f.ArrearsDue + f.ScheduledAhead),
			CollectionRate:   rate,
			PaymentsExpected: f.Expected,
			PaymentsReceived: f.Received,
			PaymentsOverdue:  f.Overdue,
			Currency:         currency,
		}, nil
	}
	if s.invoiceFigures == nil {
		return nil, ErrLeasePaymentsUnavailable
	}
	arrears, rentDue, recovered, unpaid, err := s.invoiceFigures.FiguresForLease(ctx, leaseID, tenantID, from, to)
	if err != nil {
		return nil, fmt.Errorf("lease invoice figures: %w", err)
	}
	var rate float64
	if rentDue > 0 {
		rate = float64(recovered) / float64(rentDue) * 100
	}
	return &rentalDomain.LeasePaymentSummary{
		Period:           period,
		TotalDue:         float64(rentDue),
		TotalPaid:        float64(recovered),
		TotalArrears:     float64(arrears),
		TotalOutstanding: float64(arrears + unpaid),
		CollectionRate:   rate,
		Currency:         currency,
	}, nil
}
