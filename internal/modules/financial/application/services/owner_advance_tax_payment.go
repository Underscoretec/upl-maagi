package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// owner_advance_tax_payment.go — property tax redesign P0.4c (docs/proposals/owner/tax/property-tax-management-
// redesign.md, "Shortfall: the reserve holds less than the owner's share"; decisions PC1, PC3). When an owner's tax
// reserve holds less than the instalments the agency pays for them, the agency may advance the rest, whatever the
// plan's shortfall rule, on the terms of other advances. The advance is requested with the draft payment (one per
// owner and payment, its id derived from both), approved like any other advance (approval pays nothing by itself),
// paid when the payment is sent, and withdrawn if the payment is cancelled or fails. It is paid from the agency's own
// money: the payment leaves the client account and the advanced part is the agency's until rent recovers it.

// ErrTaxAdvancePaidWithPayment refuses to pay a tax advance on its own: it is paid when its payment is sent.
var ErrTaxAdvancePaidWithPayment = sharedDomain.NewDomainError("advance_paid_with_tax_payment",
	"this advance is paid when its tax payment is sent")

// TaxAdvanceRequest asks for an advance for an owner's shortfall on a payment to the tax authority.
type TaxAdvanceRequest struct {
	TenantID       sharedDomain.ID
	DisbursementID sharedDomain.ID
	OwnerID        sharedDomain.ID
	PropertyID     *sharedDomain.ID
	Amount         sharedDomain.Money
	// Instalments names what the advance pays, e.g. "2/2026, 3/2026" (kept in the advance's reason).
	Instalments string
	RequestedBy sharedDomain.ID
}

// TaxAdvanceID is the id of an owner's advance on a payment to the tax authority.
func TaxAdvanceID(tenantID, disbursementID, ownerID sharedDomain.ID) sharedDomain.ID {
	return sharedDomain.IDFromName(fmt.Sprintf("tax_advance:%s:%s:%s", tenantID, disbursementID, ownerID))
}

// RequestTaxAdvanceTx saves the advance request in the caller's transaction.
func (s *OwnerAdvanceService) RequestTaxAdvanceTx(txCtx context.Context, req TaxAdvanceRequest) (*domain.OwnerAdvance, error) {
	reason := fmt.Sprintf("Property tax paid for the owner beyond their tax reserve (instalments %s)", req.Instalments)
	a, err := domain.NewOwnerAdvance(req.OwnerID, req.PropertyID, req.Amount, nil, domain.RecoupmentFull, nil, nil,
		reason, "", nil, req.TenantID, req.RequestedBy)
	if err != nil {
		return nil, err
	}
	a.ID = TaxAdvanceID(req.TenantID, req.DisbursementID, req.OwnerID)
	// Same terms as other advances (PC3), paid from the agency's own money: the tax payment itself moves the cash.
	terms := domain.AdvanceTerms{FundingSource: domain.FundingAgencyFunds}
	if err := a.SetTerms(terms); err != nil {
		return nil, err
	}
	a.Metadata["source"] = domain.AdvanceSourceTaxPayment
	a.Metadata["disbursement_id"] = req.DisbursementID.String()
	a.ClearEvents()
	a.AddEvent(domain.NewOwnerAdvanceRequestedEvent(a, req.RequestedBy))
	if err := s.pgxWriter.CreateCtx(txCtx, a); err != nil {
		return nil, fmt.Errorf("failed to persist the tax advance: %w", err)
	}
	return a, s.saveEventsTx(txCtx, a)
}

// TaxAdvanceTx reads an owner's advance on a payment, in the caller's transaction.
func (s *OwnerAdvanceService) TaxAdvanceTx(txCtx context.Context, tenantID, disbursementID, ownerID sharedDomain.ID) (*domain.OwnerAdvance, error) {
	return s.advanceRepo.GetByID(txCtx, TaxAdvanceID(tenantID, disbursementID, ownerID), tenantID)
}

// PayTaxAdvanceTx pays an approved tax advance when its payment is sent: from the agency's own money, so nothing
// posts here (the payment's transaction carries the advanced part; recovery from rent posts later).
func (s *OwnerAdvanceService) PayTaxAdvanceTx(txCtx context.Context, a *domain.OwnerAdvance, at time.Time, actorID sharedDomain.ID) error {
	if err := a.DisburseFromAgencyFunds(at); err != nil {
		return err
	}
	a.UpdatedBy = actorID
	a.UpdatedAt = time.Now().UTC()
	if err := s.pgxWriter.UpdateCtx(txCtx, a); err != nil {
		return fmt.Errorf("failed to update the tax advance: %w", err)
	}
	return s.saveEventsTx(txCtx, a)
}

// WithdrawTaxAdvanceTx ends a tax advance not paid yet because its payment was cancelled or failed. An advance
// already ended (rejected) is left as it is.
func (s *OwnerAdvanceService) WithdrawTaxAdvanceTx(txCtx context.Context, a *domain.OwnerAdvance, actorID sharedDomain.ID) error {
	if a.Status == domain.AdvanceRejected {
		return nil
	}
	if err := a.Withdraw(actorID, "The tax payment it funded was cancelled"); err != nil {
		return err
	}
	a.UpdatedBy = actorID
	a.UpdatedAt = time.Now().UTC()
	if err := s.pgxWriter.UpdateCtx(txCtx, a); err != nil {
		return fmt.Errorf("failed to update the tax advance: %w", err)
	}
	return s.saveEventsTx(txCtx, a)
}
