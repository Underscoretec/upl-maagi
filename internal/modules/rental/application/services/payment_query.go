package services

import (
	"context"
	"errors"
	"fmt"

	"maagi/internal/shared/domain"
)

// ErrLeasePaymentsUnavailable is returned when no invoice reader is wired.
var ErrLeasePaymentsUnavailable = errors.New("lease payments are not available")

// GetPaymentsByLease returns a lease's payment rows: its invoices, mapped to
// payment rows and enriched.
func (s *PaymentService) GetPaymentsByLease(ctx context.Context, leaseID, tenantID domain.ID) (*PaymentsResponse, error) {
	if s.invoiceLeasePayments == nil {
		return nil, ErrLeasePaymentsUnavailable
	}
	payments, err := s.invoiceLeasePayments.PaymentsForLease(ctx, leaseID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get invoice payments for lease %s: %w", leaseID, err)
	}
	return &PaymentsResponse{
		Payments:   s.enrichWithAuthors(ctx, payments),
		Total:      int64(len(payments)),
		TotalCount: int64(len(payments)),
	}, nil
}
