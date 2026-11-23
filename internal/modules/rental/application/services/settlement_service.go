package services

import (
	"context"
	"fmt"
	"time"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/events"
)

// SettlementService handles settlement calculations for terminated leases.
// This is a value-object-based service — SettlementCalculation is not persisted,
// it is computed on demand and published as a domain event when finalized.
type SettlementService struct {
	leaseRepo      rentalDomain.LeaseRepository
	paymentRepo    rentalDomain.RentPaymentRepository
	eventPublisher *events.EventPublisherService
	// invoiceOutstanding (IF-11 G1) sources an invoice-mode lease's outstanding
	// balance from the invoice ledger so move-out deposit deductions reflect
	// unpaid rent that lives in invoices, not rent_payments. Optional; nil →
	// every lease uses the rent_payments path (legacy behaviour).
	invoiceOutstanding InvoiceOutstandingReader
}

// NewSettlementService creates a new settlement service
func NewSettlementService(
	leaseRepo rentalDomain.LeaseRepository,
	paymentRepo rentalDomain.RentPaymentRepository,
	eventPublisher *events.EventPublisherService,
) *SettlementService {
	return &SettlementService{
		leaseRepo:      leaseRepo,
		paymentRepo:    paymentRepo,
		eventPublisher: eventPublisher,
	}
}

// WithInvoiceOutstandingReader wires the invoice-native outstanding reader so
// invoice-mode leases' move-out deductions come from invoices (IF-11 G1). Nil-safe.
func (s *SettlementService) WithInvoiceOutstandingReader(inv InvoiceOutstandingReader) *SettlementService {
	s.invoiceOutstanding = inv
	return s
}

// CalculateSettlement builds a settlement calculation for a terminated lease.
// It gathers outstanding rent, late fees, and the early termination fee (if applicable),
// then returns the calculation for the caller to add manual deductions before finalizing.
func (s *SettlementService) CalculateSettlement(
	ctx context.Context,
	leaseID, tenantID, calculatedBy domain.ID,
	exitInventoryDate *time.Time,
) (*rentalDomain.SettlementCalculation, error) {
	// 1. Retrieve lease with tenant isolation
	lease, err := s.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("lease_not_found: %w", err)
	}

	// 2. Lease must be terminated
	if lease.Status != rentalDomain.LeaseStatusTerminated {
		return nil, fmt.Errorf("lease_not_terminated: lease status is %s, expected terminated", lease.Status)
	}

	// 3. Determine renter ID
	renterID := domain.ID{}
	if lease.RenterID != nil {
		renterID = *lease.RenterID
	}
	if renterID.IsEmpty() {
		return nil, fmt.Errorf("lease_has_no_renter")
	}

	// 4. Determine owner from property context (not stored on lease directly)
	// For now we use the CreatedBy as the owner placeholder — the financial module
	// will resolve the actual owner via the renter account's OwnerID field.
	ownerID := lease.CreatedBy

	// 5. Get termination date
	terminationDate := time.Now()
	if lease.TerminationDate != nil {
		terminationDate = *lease.TerminationDate
	}

	// 6. Create settlement calculation
	calc, err := rentalDomain.NewSettlementCalculation(
		leaseID, renterID, ownerID, lease.PropertyID,
		lease.UnitID, terminationDate, exitInventoryDate,
		lease.SecurityDeposit, calculatedBy,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create settlement: %w", err)
	}

	// 7. Auto-populate deductions from outstanding payments
	if err := s.addOutstandingPayments(ctx, calc, lease, tenantID); err != nil {
		return nil, fmt.Errorf("failed to gather outstanding payments: %w", err)
	}

	// 8. Add early termination fee if applicable
	earlyTermCost := lease.CalculateEarlyTerminationCost()
	if earlyTermCost.Amount > 0 {
		_ = calc.AddDeduction(rentalDomain.SettlementDeduction{
			Type:        rentalDomain.DeductionTypeLeaseBreakFee,
			Description: "Early termination fee per lease terms",
			Amount:      earlyTermCost,
		})
	}

	return calc, nil
}

// addOutstandingPayments adds deductions for unpaid rent and late fees
func (s *SettlementService) addOutstandingPayments(
	ctx context.Context,
	calc *rentalDomain.SettlementCalculation,
	lease *rentalDomain.Lease,
	tenantID domain.ID,
) error {
	// IF-11 (G1): an invoice-mode lease has no rent_payments — its unpaid rent
	// (and any invoiced penalties) live in the invoice ledger. Add a single
	// outstanding deduction sourced from invoices so the deposit refund reflects
	// what the tenant actually owes. billing_mode is the gate; with the flag OFF
	// this never fires. Falls back to the rent_payments path on a reader error.
	if lease.BillingMode == rentalDomain.BillingModeInvoice && s.invoiceOutstanding != nil {
		outstanding, oerr := s.invoiceOutstanding.OutstandingForLease(ctx, lease.GetID(), tenantID)
		if oerr == nil {
			if outstanding.Amount > 0 {
				_ = calc.AddDeduction(rentalDomain.SettlementDeduction{
					Type:        rentalDomain.DeductionTypeUnpaidRent,
					Description: "Unpaid balance on outstanding invoices",
					Amount:      outstanding,
					Reference:   lease.GetID().String(),
				})
			}
			return nil
		}
		// Reader error — fall through to the rent_payments path (defensive; an
		// invoice-mode lease will typically have no rows, yielding no deduction).
	}

	// Find unpaid/overdue payments for this lease
	payments, err := s.paymentRepo.FindByLease(ctx, lease.GetID(), tenantID)
	if err != nil {
		return fmt.Errorf("failed to find payments: %w", err)
	}

	for _, payment := range payments {
		// Add unpaid rent amounts
		remaining := payment.GetRemainingBalance()
		if remaining.Amount > 0 && payment.Status != rentalDomain.PaymentStatusCancelled && payment.Status != rentalDomain.PaymentStatusRefunded {
			description := fmt.Sprintf("Unpaid rent due %s", payment.DueDate.Format("2006-01-02"))
			_ = calc.AddDeduction(rentalDomain.SettlementDeduction{
				Type:        rentalDomain.DeductionTypeUnpaidRent,
				Description: description,
				Amount:      remaining,
				Reference:   payment.GetID().String(),
			})
		}

		// Add unpaid late fees
		if payment.LateFeeApplied && payment.LateFeeAmount.Amount > 0 {
			// Check if late fee has been covered by the paid amount
			totalDue := payment.GetTotalAmountDue()
			if payment.AmountPaid.Amount < totalDue.Amount {
				// Late fee portion still outstanding (after rent is covered first)
				lateFeeOutstanding := payment.LateFeeAmount.Amount
				rentCovered := payment.AmountPaid.Amount - payment.AmountDue.Amount
				if rentCovered > 0 {
					// Some payment went to late fees
					lateFeeOutstanding -= rentCovered
				}
				if lateFeeOutstanding > 0 {
					_ = calc.AddDeduction(rentalDomain.SettlementDeduction{
						Type:        rentalDomain.DeductionTypeLateFees,
						Description: fmt.Sprintf("Late fee for payment due %s", payment.DueDate.Format("2006-01-02")),
						Amount:      domain.Money{Amount: lateFeeOutstanding, Currency: payment.AmountDue.Currency},
						Reference:   payment.GetID().String(),
					})
				}
			}
		}
	}

	return nil
}

// AddDeduction adds a manual deduction to an existing settlement calculation
func (s *SettlementService) AddDeduction(
	calc *rentalDomain.SettlementCalculation,
	deduction rentalDomain.SettlementDeduction,
) error {
	return calc.AddDeduction(deduction)
}

// FinalizeSettlement finalizes the settlement and publishes the domain event
func (s *SettlementService) FinalizeSettlement(
	ctx context.Context,
	calc *rentalDomain.SettlementCalculation,
	tenantID domain.ID,
) error {
	if err := calc.Finalize(); err != nil {
		return err
	}

	// Publish the settlement calculated event
	event := rentalDomain.LeaseSettlementCalculatedEvent{
		LeaseID:             calc.LeaseID,
		RenterID:            calc.RenterID,
		OwnerID:             calc.OwnerID,
		PropertyID:          calc.PropertyID,
		UnitID:              calc.UnitID,
		TenantID:            tenantID,
		TerminationDate:     calc.TerminationDate,
		SecurityDepositHeld: calc.SecurityDepositHeld,
		Deductions:          calc.Deductions,
		DeductionsTotal:     calc.DeductionsTotal,
		NetBalance:          calc.NetBalance,
		CalculatedBy:        calc.CalculatedBy,
		CalculatedAt:        calc.CalculatedAt,
		Notes:               calc.Notes,
	}

	if s.eventPublisher != nil {
		if err := s.eventPublisher.PublishEvent(ctx, event); err != nil {
			return fmt.Errorf("failed to publish settlement event: %w", err)
		}
	}

	return nil
}
