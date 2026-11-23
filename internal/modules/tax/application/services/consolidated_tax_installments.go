package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/tax/domain"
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

// UpdateInstallmentPayment updates the paid amount for an installment
func (s *ConsolidatedTaxService) UpdateInstallmentPayment(ctx context.Context, installmentID sharedDomain.ID, paidAmount sharedDomain.Money, paymentDate time.Time, paymentRef string, tenantID sharedDomain.ID) error {
	installment, err := s.store.Installment.FindByID(ctx, installmentID)
	if err != nil {
		return fmt.Errorf("failed to find installment: %w", err)
	}

	// Update paid amount
	installment.PaidAmount.Amount += paidAmount.Amount
	installment.PaymentDate = &paymentDate
	installment.PaymentReference = &paymentRef

	// Update status based on payment
	if installment.PaidAmount.Amount >= installment.Amount.Amount {
		installment.Status = domain.InstallmentStatusPaid
	} else if installment.PaidAmount.Amount > 0 {
		installment.Status = domain.InstallmentStatusPartial
	}

	if err := s.store.Installment.Update(ctx, installment); err != nil {
		return fmt.Errorf("failed to update installment: %w", err)
	}

	return nil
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

// MarkInstallmentsDue is the core of the Phase 6 daily cron job.
// It queries all pending installments whose due_date falls within the next
// withinDays days (default 30), transitions each one to 'due', persists the
// batch in a single transaction, and saves TaxInstallmentDueEvent entries to
// the outbox so the financial module can auto-create property_tax expenses.
//
// Returns the number of installments transitioned and any error.
func (s *ConsolidatedTaxService) MarkInstallmentsDue(ctx context.Context, withinDays int) (int, error) {
	if withinDays <= 0 {
		withinDays = 30
	}

	// 1. Fetch all pending installments due within the window (cross-tenant).
	installments, err := s.store.Installment.FindPendingDueWithin(ctx, withinDays)
	if err != nil {
		return 0, fmt.Errorf("failed to query pending installments: %w", err)
	}
	if len(installments) == 0 {
		return 0, nil
	}

	// systemActorID is used as the actorID for system-initiated transitions.
	systemActorID := sharedDomain.ID{}

	// 2. Collect the account IDs we need to look up so we can populate the event payload.
	accountIDs := make([]sharedDomain.ID, 0, len(installments))
	seen := make(map[sharedDomain.ID]bool)
	for _, inst := range installments {
		if !seen[inst.TaxAccountID] {
			accountIDs = append(accountIDs, inst.TaxAccountID)
			seen[inst.TaxAccountID] = true
		}
	}

	// 3. Fetch all required tax accounts in a single query.
	accountMap := make(map[sharedDomain.ID]*domain.TaxAccount, len(accountIDs))
	for _, aid := range accountIDs {
		// GetTaxAccountByID requires tenant scoping; for cron we load by ID
		// directly (no tenant filtering) via the store.
		acct, err := s.store.FindTaxAccountByID(ctx, aid)
		if err != nil {
			// Skip installments whose account can't be loaded rather than aborting.
			continue
		}
		acct.LoadMoneyFields()
		accountMap[aid] = acct
	}

	// 4. Transition each installment and collect events.
	type pendingEvent struct {
		event domain.TaxInstallmentDueEvent
	}
	transitioned := make([]*domain.TaxInstallment, 0, len(installments))
	events := make([]pendingEvent, 0, len(installments))

	for _, inst := range installments {
		if err := inst.MarkDue(systemActorID); err != nil {
			// Already non-pending (race condition); skip silently.
			continue
		}

		acct := accountMap[inst.TaxAccountID]
		var (
			propertyID   *sharedDomain.ID
			ownerID      *sharedDomain.ID
			taxAuthority string
			tenantID     sharedDomain.ID
			description  string
		)
		if acct != nil {
			pid := acct.PropertyID
			propertyID = &pid
			oid := acct.OwnerID
			ownerID = &oid
			taxAuthority = acct.TaxJurisdiction
			tenantID = acct.TenantID
		}
		if taxAuthority == "" {
			taxAuthority = "Tax Authority"
		}
		description = fmt.Sprintf(
			"Tax installment #%d for year %d",
			inst.InstallmentNumber, inst.TaxYear,
		)

		evt := domain.NewTaxInstallmentDueEvent(
			inst.ID,
			inst.TaxAccountID,
			tenantID,
			systemActorID,
			propertyID,
			ownerID,
			inst.Amount,
			inst.DueDate,
			inst.TaxYear,
			inst.InstallmentNumber,
			taxAuthority,
			description,
		)

		transitioned = append(transitioned, inst)
		events = append(events, pendingEvent{event: evt})
	}

	if len(transitioned) == 0 {
		return 0, nil
	}

	// 5. Persist everything in a single transaction.
	dueEvents := make([]sharedDomain.DomainEvent, 0, len(events))
	for _, pe := range events {
		dueEvents = append(dueEvents, pe.event)
	}
	if err = s.store.MarkInstallmentsDue(ctx, transitioned, dueEvents); err != nil {
		return 0, fmt.Errorf("MarkInstallmentsDue transaction failed: %w", err)
	}

	return len(transitioned), nil
}
