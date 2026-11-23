package services

import (
	"context"
	"fmt"
	"log"
	"time"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// GetPaymentEvents returns the chronological audit log for a payment. Empty
// slice when the event log isn't wired (degrades gracefully).
func (s *PaymentService) GetPaymentEvents(ctx context.Context, paymentID, tenantID domain.ID) ([]*rentalDomain.RentPaymentEvent, error) {
	if s.eventLog == nil {
		return nil, nil
	}
	// Verify the payment exists + belongs to the tenant before exposing events.
	if _, err := s.paymentRepo.GetByIDWithTenant(ctx, paymentID, tenantID); err != nil {
		return nil, ErrPaymentNotFound
	}
	return s.eventLog.FindByPaymentID(ctx, paymentID, tenantID)
}

// GetPayment retrieves a payment by ID
func (s *PaymentService) GetPayment(ctx context.Context, paymentID, tenantID domain.ID) (*PaymentResponse, error) {
	payment, err := s.paymentRepo.GetByIDWithTenant(ctx, paymentID, tenantID)
	if err != nil {
		return nil, ErrPaymentNotFound
	}

	return &PaymentResponse{Payment: s.enrichSingle(ctx, payment)}, nil
}

// GetPaymentsByLease retrieves all payments for a lease
func (s *PaymentService) GetPaymentsByLease(ctx context.Context, leaseID, tenantID domain.ID) (*PaymentsResponse, error) {
	// IF-11 G5 — an invoice-mode lease has no rent_payments; its payment ledger
	// view is sourced from invoices (mapped to payment rows). billing_mode is the
	// gate; nil reader → the rent_payments path (legacy). Reader error falls back.
	if s.invoiceLeasePayments != nil {
		if lease, lerr := s.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID); lerr == nil &&
			lease.BillingMode == rentalDomain.BillingModeInvoice {
			payments, ierr := s.invoiceLeasePayments.PaymentsForLease(ctx, leaseID, tenantID)
			if ierr == nil {
				return &PaymentsResponse{
					Payments:   s.enrichWithAuthors(ctx, payments),
					Total:      int64(len(payments)),
					TotalCount: int64(len(payments)),
				}, nil
			}
			log.Printf("WARNING: GetPaymentsByLease invoice payments read failed for lease %s, falling back to rent_payments: %v", leaseID, ierr)
		}
	}

	payments, err := s.paymentRepo.FindByLease(ctx, leaseID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get payments: %w", err)
	}

	return &PaymentsResponse{
		Payments:   s.enrichWithAuthors(ctx, payments),
		Total:      int64(len(payments)),
		TotalCount: int64(len(payments)),
	}, nil
}

// GetOverduePayments retrieves all overdue payments
func (s *PaymentService) GetOverduePayments(ctx context.Context, tenantID domain.ID, page, pageSize int) (*PaymentsResponse, error) {
	// IF-11 G5b — an all-invoice-mode tenant has no rent_payments; serve the
	// overdue list from invoices instead (see useInvoiceTenantSource).
	if s.useInvoiceTenantSource(ctx, tenantID) {
		rows, total, err := s.invoiceTenantPayments.OverdueForTenant(ctx, tenantID, (page-1)*pageSize, pageSize)
		if err != nil {
			return nil, fmt.Errorf("failed to get overdue payments: %w", err)
		}
		return &PaymentsResponse{Payments: s.enrichWithAuthors(ctx, rows), Total: total, TotalCount: total, Page: page, PageSize: pageSize}, nil
	}

	criteria := rentalDomain.PaymentSearchCriteria{
		TenantID:    tenantID,
		OverdueOnly: true,
		SortBy:      "due_date",
		SortOrder:   "asc",
		Limit:       pageSize,
		Offset:      (page - 1) * pageSize,
	}

	payments, err := s.paymentRepo.Search(ctx, criteria)
	if err != nil {
		return nil, fmt.Errorf("failed to get overdue payments: %w", err)
	}

	total, err := s.paymentRepo.SearchCount(ctx, criteria)
	if err != nil {
		return nil, fmt.Errorf("failed to count overdue payments: %w", err)
	}

	return &PaymentsResponse{
		Payments:   s.enrichWithAuthors(ctx, payments),
		Total:      total,
		TotalCount: total,
		Page:       page,
		PageSize:   pageSize,
	}, nil
}

// GetPendingPayments retrieves all pending payments
func (s *PaymentService) GetPendingPayments(ctx context.Context, tenantID domain.ID, page, pageSize int) (*PaymentsResponse, error) {
	// IF-11 G5b — all-invoice-mode tenant: serve the pending list from invoices.
	if s.useInvoiceTenantSource(ctx, tenantID) {
		rows, total, err := s.invoiceTenantPayments.PendingForTenant(ctx, tenantID, (page-1)*pageSize, pageSize)
		if err != nil {
			return nil, fmt.Errorf("failed to get pending payments: %w", err)
		}
		return &PaymentsResponse{Payments: s.enrichWithAuthors(ctx, rows), Total: total, TotalCount: total, Page: page, PageSize: pageSize}, nil
	}

	status := rentalDomain.PaymentStatusPending
	criteria := rentalDomain.PaymentSearchCriteria{
		TenantID:  tenantID,
		Status:    &status,
		SortBy:    "due_date",
		SortOrder: "asc",
		Limit:     pageSize,
		Offset:    (page - 1) * pageSize,
	}

	payments, err := s.paymentRepo.Search(ctx, criteria)
	if err != nil {
		return nil, fmt.Errorf("failed to get pending payments: %w", err)
	}

	total, err := s.paymentRepo.SearchCount(ctx, criteria)
	if err != nil {
		return nil, fmt.Errorf("failed to count pending payments: %w", err)
	}

	return &PaymentsResponse{
		Payments:   s.enrichWithAuthors(ctx, payments),
		Total:      total,
		TotalCount: total,
		Page:       page,
		PageSize:   pageSize,
	}, nil
}

// GetPaymentsDueInRange retrieves payments due within a date range
func (s *PaymentService) GetPaymentsDueInRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID, page, pageSize int) (*PaymentsResponse, error) {
	// IF-11 G5b — all-invoice-mode tenant: serve the due-in-range list from invoices.
	if s.useInvoiceTenantSource(ctx, tenantID) {
		rows, total, err := s.invoiceTenantPayments.DueInRangeForTenant(ctx, tenantID, startDate, endDate, (page-1)*pageSize, pageSize)
		if err != nil {
			return nil, fmt.Errorf("failed to get payments due in range: %w", err)
		}
		return &PaymentsResponse{Payments: s.enrichWithAuthors(ctx, rows), Total: total, TotalCount: total, Page: page, PageSize: pageSize}, nil
	}

	criteria := rentalDomain.PaymentSearchCriteria{
		TenantID:    tenantID,
		DueDateFrom: &startDate,
		DueDateTo:   &endDate,
		SortBy:      "due_date",
		SortOrder:   "asc",
		Limit:       pageSize,
		Offset:      (page - 1) * pageSize,
	}

	payments, err := s.paymentRepo.Search(ctx, criteria)
	if err != nil {
		return nil, fmt.Errorf("failed to get payments due in range: %w", err)
	}

	total, err := s.paymentRepo.SearchCount(ctx, criteria)
	if err != nil {
		return nil, fmt.Errorf("failed to count payments due in range: %w", err)
	}

	return &PaymentsResponse{
		Payments:   s.enrichWithAuthors(ctx, payments),
		Total:      total,
		TotalCount: total,
		Page:       page,
		PageSize:   pageSize,
	}, nil
}

// ListPayments lists payments with pagination
func (s *PaymentService) ListPayments(ctx context.Context, tenantID domain.ID, page, pageSize int) (*PaymentsResponse, error) {
	offset := (page - 1) * pageSize

	// IF-11 G5b — all-invoice-mode tenant: list from invoices instead of rent_payments.
	if s.useInvoiceTenantSource(ctx, tenantID) {
		rows, total, err := s.invoiceTenantPayments.AllForTenant(ctx, tenantID, offset, pageSize)
		if err != nil {
			return nil, fmt.Errorf("failed to list payments: %w", err)
		}
		return &PaymentsResponse{Payments: s.enrichWithAuthors(ctx, rows), Total: total, TotalCount: total, Page: page, PageSize: pageSize}, nil
	}

	payments, err := s.paymentRepo.List(ctx, tenantID, offset, pageSize)
	if err != nil {
		return nil, fmt.Errorf("failed to list payments: %w", err)
	}

	total, err := s.paymentRepo.Count(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to count payments: %w", err)
	}

	return &PaymentsResponse{
		Payments:   s.enrichWithAuthors(ctx, payments),
		Total:      total,
		TotalCount: total,
		Page:       page,
		PageSize:   pageSize,
	}, nil
}

// ListPaymentsFiltered lists payments with optional clearance_status filter (Wave 3).
// When clearanceStatus is nil the method behaves identically to ListPayments —
// backwards-compatible for callers that don't supply the filter.
func (s *PaymentService) ListPaymentsFiltered(ctx context.Context, tenantID domain.ID, page, pageSize int, clearanceStatus *rentalDomain.ClearanceStatus) (*PaymentsResponse, error) {
	if clearanceStatus == nil {
		return s.ListPayments(ctx, tenantID, page, pageSize)
	}

	// Use Search with a ClearanceStatus filter so the repository layer can
	// translate it to a WHERE clause.
	offset := (page - 1) * pageSize
	criteria := rentalDomain.PaymentSearchCriteria{
		TenantID:        tenantID,
		ClearanceStatus: clearanceStatus,
		Offset:          offset,
		Limit:           pageSize,
	}

	payments, err := s.paymentRepo.Search(ctx, criteria)
	if err != nil {
		return nil, fmt.Errorf("failed to list payments by clearance status: %w", err)
	}

	total, err := s.paymentRepo.SearchCount(ctx, criteria)
	if err != nil {
		return nil, fmt.Errorf("failed to count payments by clearance status: %w", err)
	}

	return &PaymentsResponse{
		Payments:   s.enrichWithAuthors(ctx, payments),
		Total:      total,
		TotalCount: total,
		Page:       page,
		PageSize:   pageSize,
	}, nil
}

// SearchPayments searches payments based on criteria
func (s *PaymentService) SearchPayments(ctx context.Context, criteria rentalDomain.PaymentSearchCriteria) (*PaymentsResponse, error) {
	payments, err := s.paymentRepo.Search(ctx, criteria)
	if err != nil {
		return nil, fmt.Errorf("failed to search payments: %w", err)
	}

	return &PaymentsResponse{
		Payments:   s.enrichWithAuthors(ctx, payments),
		Total:      int64(len(payments)),
		TotalCount: int64(len(payments)),
	}, nil
}

// GetFinancialSummary provides financial summary for payments
func (s *PaymentService) GetFinancialSummary(ctx context.Context, tenantID domain.ID, startDate, endDate time.Time) (map[string]interface{}, error) {
	// Get total collected
	totalCollected, err := s.paymentRepo.GetTotalCollected(ctx, tenantID, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get total collected: %w", err)
	}

	// Get total outstanding (scoped to the same date range as collected)
	totalOutstanding, err := s.paymentRepo.GetTotalOutstanding(ctx, tenantID, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get total outstanding: %w", err)
	}

	// Get collection rate
	collectionRate, err := s.paymentRepo.GetCollectionRate(ctx, tenantID, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get collection rate: %w", err)
	}

	// IF-11 G3 — the rent_payments totals above cover only schedule-mode leases
	// (invoice-mode leases have no rows). Add the invoice-mode leases' totals so
	// the agency summary reflects the whole portfolio. Purely additive; when
	// there are no invoice-mode leases (or the reader isn't wired) the summary is
	// byte-identical to before.
	if s.invoiceModeFinancials != nil {
		invCollected, invBilled, invOutstanding, ierr := s.invoiceModeFinancials.InvoiceModeTotals(ctx, tenantID, startDate, endDate)
		if ierr == nil && (invCollected > 0 || invBilled > 0 || invOutstanding > 0) {
			cur := totalCollected.Currency
			if cur == "" {
				cur = totalOutstanding.Currency
			}
			totalCollected = domain.Money{Amount: totalCollected.Amount + invCollected, Currency: cur}
			totalOutstanding = domain.Money{Amount: totalOutstanding.Amount + invOutstanding, Currency: cur}
			// Blend the collection rate off combined collected vs (collected +
			// outstanding) — robust across both feeders and equal to the invoice
			// collected/billed ratio for an all-invoice-mode tenant.
			denom := totalCollected.Amount + totalOutstanding.Amount
			if denom > 0 {
				collectionRate = float64(totalCollected.Amount) / float64(denom) * 100
			}
		}
	}

	return map[string]interface{}{
		"total_collected":   totalCollected,
		"total_outstanding": totalOutstanding,
		"collection_rate":   collectionRate,
		"period_start":      startDate,
		"period_end":        endDate,
	}, nil
}
