package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/tax/domain"
	"maagi/internal/modules/tax/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
)

// CreateQuarterlyInstallments creates 4 quarterly installments for a tax year
func (s *ConsolidatedTaxService) CreateQuarterlyInstallments(ctx context.Context, taxAccountID sharedDomain.ID, taxYear int, totalAmount sharedDomain.Money, tenantID sharedDomain.ID) ([]*TaxInstallmentResponse, error) {
	// Calculate quarterly amount (total / 4)
	quarterlyAmount := sharedDomain.Money{
		Amount:   totalAmount.Amount / 4,
		Currency: totalAmount.Currency,
	}

	// Quarterly due dates per UI_SKETCHES.md: Mar 15, Jun 15, Sep 15, Dec 15
	dueDates := []time.Time{
		time.Date(taxYear, time.March, 15, 0, 0, 0, 0, time.UTC),
		time.Date(taxYear, time.June, 15, 0, 0, 0, 0, time.UTC),
		time.Date(taxYear, time.September, 15, 0, 0, 0, 0, time.UTC),
		time.Date(taxYear, time.December, 15, 0, 0, 0, 0, time.UTC),
	}

	var installments []*domain.TaxInstallment
	for i := 0; i < 4; i++ {
		// Determine initial status based on due date
		status := domain.InstallmentStatusPending
		if time.Now().After(dueDates[i]) {
			status = domain.InstallmentStatusOverdue
		}

		installment := &domain.TaxInstallment{
			TaxAccountID:      taxAccountID,
			InstallmentNumber: i + 1, // Quarter 1-4
			TaxYear:           taxYear,
			DueDate:           dueDates[i],
			Amount:            quarterlyAmount,
			PaidAmount:        sharedDomain.Money{Amount: 0, Currency: quarterlyAmount.Currency},
			Status:            status,
			PenaltyAmount:     sharedDomain.Money{Amount: 0, Currency: quarterlyAmount.Currency},
		}
		installment.ID = sharedDomain.NewID()

		installments = append(installments, installment)
	}

	// Save all installments in batch
	if err := s.store.Installment.SaveBatch(ctx, installments); err != nil {
		return nil, fmt.Errorf("failed to save installments: %w", err)
	}

	// Map to responses
	responses := make([]*TaxInstallmentResponse, len(installments))
	for i, inst := range installments {
		responses[i] = s.mapTaxInstallmentToResponse(inst)
	}

	return responses, nil
}

// GetInstallmentsByTaxAccountAndYear retrieves installments for a tax account and year
func (s *ConsolidatedTaxService) GetInstallmentsByTaxAccountAndYear(ctx context.Context, taxAccountID sharedDomain.ID, taxYear int, tenantID sharedDomain.ID) ([]*TaxInstallmentResponse, error) {
	allInstallments, err := s.store.Installment.FindByTaxAccountID(ctx, taxAccountID)
	if err != nil {
		return nil, fmt.Errorf("failed to find installments: %w", err)
	}

	var yearInstallments []*TaxInstallmentResponse
	for _, inst := range allInstallments {
		if inst.TaxYear == taxYear {
			yearInstallments = append(yearInstallments, s.mapTaxInstallmentToResponse(inst))
		}
	}

	return yearInstallments, nil
}

// installmentPaymentStore records the payments applied to an instalment. The paid amount is recomputed from the
// instalment's payments under a row lock, never incremented (property tax redesign P0.4a): a replayed payment
// cannot pay an instalment twice.
type installmentPaymentStore interface {
	LinkPaymentAndRecompute(ctx context.Context, tenantID, paymentID, installmentID sharedDomain.ID) (*repositories.InstallmentPaid, error)
}

// errInstallmentPaymentsUnavailable is returned when the instalment payment store is not wired.
var errInstallmentPaymentsUnavailable = fmt.Errorf("installment payments are not available")

// applyRecordedPayment links a recorded tax payment to its instalment and recomputes the instalment's paid amount.
func (s *ConsolidatedTaxService) applyRecordedPayment(ctx context.Context, tenantID, paymentID, installmentID sharedDomain.ID) error {
	if s.installmentPayments == nil {
		return errInstallmentPaymentsUnavailable
	}
	_, err := s.installmentPayments.LinkPaymentAndRecompute(ctx, tenantID, paymentID, installmentID)
	return err
}

// GetOrCreateQuarterlyInstallments gets existing or creates new quarterly installments
func (s *ConsolidatedTaxService) GetOrCreateQuarterlyInstallments(ctx context.Context, taxAccountID sharedDomain.ID, taxYear int, totalAmount sharedDomain.Money, tenantID sharedDomain.ID) ([]*TaxInstallmentResponse, bool, error) {
	// Try to find existing installments
	existing, err := s.GetInstallmentsByTaxAccountAndYear(ctx, taxAccountID, taxYear, tenantID)
	if err == nil && len(existing) == 4 {
		return existing, false, nil // Found existing
	}

	// Create new installments
	created, err := s.CreateQuarterlyInstallments(ctx, taxAccountID, taxYear, totalAmount, tenantID)
	if err != nil {
		return nil, false, err
	}
	return created, true, nil
}
