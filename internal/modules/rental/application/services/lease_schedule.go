package services

import (
	"context"
	"fmt"
	"time"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// PreviewPaymentSchedule returns what generatePaymentSchedule WOULD create for
// the given lease without writing anything to the database. It mirrors
// generatePaymentSchedule's loop EXACTLY so the two functions always agree.
//
// When suppressed is true, the caller signals that payment schedule generation
// would be skipped (equivalent to SuppressPaymentGeneration=true in
// CreateLeaseRequest). PreviewPaymentSchedule returns {Count: 0, Suppressed: true}
// immediately in that case.
//
// Pure function: no DB access (no import-dedup check), no error return.
// Cross-reference: keep in sync with generatePaymentSchedule below.
func (s *LeaseService) PreviewPaymentSchedule(lease *rentalDomain.Lease, fromDate *time.Time, suppressed bool) PaymentSchedulePreview {
	if suppressed {
		return PaymentSchedulePreview{Suppressed: true}
	}

	// IF-10 cutover — invoice-mode leases are billed by the invoice lifecycle
	// (first-invoice-on-activation + rolling generator), not the schedule feeder,
	// so no schedule is generated. Kept in lock-step with generatePaymentSchedule.
	// billing_mode is the gate: with the flag OFF every lease is schedule-mode and
	// this never fires.
	if lease.BillingMode == rentalDomain.BillingModeInvoice {
		return PaymentSchedulePreview{Suppressed: true}
	}

	profile := s.resolvePaymentProfile(context.Background(), lease)
	es := rentalDomain.EffectiveSchedule{Profile: profile}
	periodMonths := profile.Frequency.MonthsPerPeriod()
	monthAmt := lease.CalculateTotalMonthlyCharges()
	periodAmt := domain.Money{
		Amount:   monthAmt.Amount * int64(periodMonths),
		Currency: monthAmt.Currency,
	}

	// Prepaid offset: the recurring schedule only starts after the explicitly
	// configured prepaid months. When PrepaidRentMonths is nil or 0, or when the
	// first-payment service is not wired (legacy path), no offset is applied.
	prepaidMonths := 0
	if s.leaseSettingsResolver != nil && profile.FirstPayment.PrepaidRentMonths != nil {
		prepaidMonths = *profile.FirstPayment.PrepaidRentMonths
	}

	var (
		count    int
		earliest time.Time
		latest   time.Time
		total    = domain.Money{Amount: 0, Currency: monthAmt.Currency}
	)

	// Iterate over canonical period anchors so that DueDayOverflow=next_month
	// pushing a due date into the following month does not misalign subsequent
	// periods. See EffectiveSchedule.DueDateForPeriod and AdvanceCanonicalMonth.
	anchorYear, anchorMonth := es.FirstCanonicalMonth(lease.StartDate, prepaidMonths)
	currentDue := es.DueDateForPeriod(anchorYear, anchorMonth)

	// Guard: if the first due date falls before the lease start, advance one period.
	if currentDue.Before(lease.StartDate) {
		anchorYear, anchorMonth = es.AdvanceCanonicalMonth(anchorYear, anchorMonth)
		currentDue = es.DueDateForPeriod(anchorYear, anchorMonth)
	}

	// Apply the fromDate lower-bound (import path).
	// Advance canonical anchors while currentDue is strictly before fromDate
	// (stop as soon as currentDue >= fromDate so the fromDate period is included).
	if fromDate != nil {
		for currentDue.Before(*fromDate) {
			anchorYear, anchorMonth = es.AdvanceCanonicalMonth(anchorYear, anchorMonth)
			currentDue = es.DueDateForPeriod(anchorYear, anchorMonth)
		}
	}

	for !currentDue.After(lease.EndDate) {
		if count == 0 {
			earliest = currentDue
		}
		latest = currentDue
		count++
		if sum, err := total.Add(periodAmt); err == nil {
			total = sum
		}
		anchorYear, anchorMonth = es.AdvanceCanonicalMonth(anchorYear, anchorMonth)
		currentDue = es.DueDateForPeriod(anchorYear, anchorMonth)
	}

	return PaymentSchedulePreview{
		Count:           count,
		EarliestDueDate: earliest,
		LatestDueDate:   latest,
		TotalAmountDue:  total,
	}
}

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
		return nil, fmt.Errorf("'from' date must not be after 'to' date")
	}

	// IF-11 G6 — an invoice-mode lease has no rent_payments; its summary comes
	// from the invoice ledger. Only consult the lease's billing_mode when the
	// invoice figures reader is wired (keeps the legacy path — and its tests —
	// from loading the lease unnecessarily).
	if s.invoiceFigures != nil {
		lease, lerr := s.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID)
		if lerr != nil {
			return nil, ErrLeaseNotFound
		}
		if lease.BillingMode == rentalDomain.BillingModeInvoice {
			currency := lease.MonthlyRent.Currency
			if currency == "" {
				currency = "XOF"
			}
			// Prefer the fuller summary reader (arrears due now, receipt/overdue
			// counts, collection rate on billed-to-date). Falls through to the
			// 4-figure reader when it isn't wired or errors.
			if s.invoiceSummary != nil {
				if f, serr := s.invoiceSummary.SummaryForLease(ctx, leaseID, tenantID, from, to, time.Now().UTC()); serr == nil {
					var rate float64
					if f.BilledToDate > 0 {
						rate = float64(f.CollectedToDate) / float64(f.BilledToDate) * 100
					}
					return &rentalDomain.LeasePaymentSummary{
						Period:           rentalDomain.PaymentSummaryPeriod{From: from.Format(dateLayout), To: to.Format(dateLayout)},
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
			}
			arrears, rentDue, recovered, unpaid, ferr := s.invoiceFigures.FiguresForLease(ctx, leaseID, tenantID, from, to)
			if ferr == nil {
				var rate float64
				if rentDue > 0 {
					rate = float64(recovered) / float64(rentDue) * 100
				}
				return &rentalDomain.LeasePaymentSummary{
					Period:           rentalDomain.PaymentSummaryPeriod{From: from.Format(dateLayout), To: to.Format(dateLayout)},
					TotalDue:         float64(rentDue),
					TotalPaid:        float64(recovered),
					TotalArrears:     float64(arrears),
					TotalOutstanding: float64(arrears + unpaid),
					CollectionRate:   rate,
					Currency:         currency,
				}, nil
			}
			// Reader error — fall through to the rent_payments path (defensive).
		}
	}

	return s.paymentRepo.GetLeasePaymentSummary(ctx, leaseID, tenantID, from, to)
}
