package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// invoice_ledger_poster_tax_set_aside.go — property tax redesign P0.3 part B (section 4.3): the owner's tax
// set-aside runs when a renter payment is allocated and the owner's share is credited, after the commission
// and before advances are recovered (priority: commission, tax set-aside, advance recovery).
//
// The financial module does not know the tax domain: the plan and its terms live behind TaxSetAsideCalculator,
// implemented by an adapter in the bootstrap over the tax service. The money posts through the owner tax
// reserve service in the same transaction as the allocation.

// TaxSetAsideRequest describes an allocation whose owner share was credited.
type TaxSetAsideRequest struct {
	TenantID     sharedDomain.ID
	OwnerID      sharedDomain.ID
	AllocationID sharedDomain.ID
	PropertyID   *sharedDomain.ID
	// RentCollected is the rent portion of the allocation; OwnerShare what the owner is credited after commission.
	RentCollected sharedDomain.Money
	OwnerShare    sharedDomain.Money
	// Reserved is the owner's tax reserve before this set-aside.
	Reserved   sharedDomain.Money
	OccurredAt time.Time
}

// TaxSetAsideDecision is what the plan sets aside. Hand the decision back to RecordTaxSetAside unchanged.
type TaxSetAsideDecision struct {
	Amount            sharedDomain.Money
	PlanID            sharedDomain.ID
	PlanVersionID     sharedDomain.ID
	PlanVersionNumber int
	// Replayed is true when the allocation was decided and posted before.
	Replayed bool
	// Token carries the calculator's own state to RecordTaxSetAside.
	Token any
}

// TaxSetAsideCalculator decides what an owner's approved funding plan sets aside from an allocation.
type TaxSetAsideCalculator interface {
	// CalculateTaxSetAside returns nil when no active approved plan applies. It writes nothing.
	CalculateTaxSetAside(ctx context.Context, req TaxSetAsideRequest) (*TaxSetAsideDecision, error)
	// RecordTaxSetAside stores the outcome once the money is posted; transactionID is the ledger transaction of
	// the set-aside, nil when nothing was posted.
	RecordTaxSetAside(ctx context.Context, decision *TaxSetAsideDecision, transactionID *sharedDomain.ID) error
}

// taxReservePoster is the port over OwnerTaxReserveService the poster posts through.
type taxReservePoster interface {
	SetAside(ctx context.Context, m TaxReserveMovement) (*TaxReservePosting, error)
	ReservedForAccount(ctx context.Context, ownerAccountID, tenantID sharedDomain.ID) (sharedDomain.Money, error)
}

// SetTaxSetAside wires the tax set-aside into rent collection. Unset, no tax is set aside here.
func (p *InvoiceLedgerPoster) SetTaxSetAside(calc TaxSetAsideCalculator, reserve taxReservePoster) {
	p.taxSetAside, p.taxReserve = calc, reserve
}

// TaxSetAsideIdempotencyKey is the ledger transaction id of the set-aside of one allocation: the same
// allocation posted again changes nothing.
func TaxSetAsideIdempotencyKey(allocationID sharedDomain.ID) sharedDomain.ID {
	return sharedDomain.IDFromName("tax_set_aside:" + allocationID.String())
}

// setAsideProperty is the property a collection sets tax aside for: the invoice's, else the renter account's.
// Invoices generated from a lease carry no property, while every renter account does.
func setAsideProperty(invoice *domain.Invoice, renterAccount *domain.RenterAccount) *sharedDomain.ID {
	if invoice.PropertyID != nil && !invoice.PropertyID.IsEmpty() {
		return invoice.PropertyID
	}
	if renterAccount != nil && !renterAccount.PropertyID.IsEmpty() {
		id := renterAccount.PropertyID
		return &id
	}
	return nil
}

// setAsideTax sets aside what the owner's plan asks for out of the owner's share and returns the amount, zero
// when no plan applies or the set-aside failed. A failure is logged and never blocks the collection: the
// renter and owner legs already posted must stand.
func (p *InvoiceLedgerPoster) setAsideTax(
	ctx context.Context,
	tenantID, postedBy, ownerID sharedDomain.ID,
	ownerAccount *domain.OwnerAccount,
	propertyID *sharedDomain.ID,
	alloc domain.PaymentAllocation,
	rentPortion, ownerShare sharedDomain.Money,
) sharedDomain.Money {
	zero := sharedDomain.NewMoneyFromMinorUnits(0, ownerShare.Currency)
	if p.taxSetAside == nil || p.taxReserve == nil || ownerShare.Amount <= 0 || propertyID == nil {
		return zero
	}
	fail := func(msg string, err error) sharedDomain.Money {
		p.warn("invoice ledger posting: tax set-aside "+msg+"; the owner share stays available",
			sharedDomain.Field{Key: "allocation_id", Value: alloc.ID.String()},
			sharedDomain.Field{Key: "owner_id", Value: ownerID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
		return zero
	}
	reserved, err := p.taxReserve.ReservedForAccount(ctx, ownerAccount.GetID(), tenantID)
	if err != nil {
		return fail("could not read the reserve", err)
	}
	decision, err := p.taxSetAside.CalculateTaxSetAside(ctx, TaxSetAsideRequest{
		TenantID: tenantID, OwnerID: ownerID, AllocationID: alloc.ID, PropertyID: propertyID,
		RentCollected: rentPortion, OwnerShare: ownerShare, Reserved: reserved, OccurredAt: alloc.AppliedAt,
	})
	if err != nil {
		return fail("could not be calculated", err)
	}
	if decision == nil {
		return zero
	}
	if decision.Replayed {
		return decision.Amount
	}
	var txID *sharedDomain.ID
	if decision.Amount.Amount > 0 {
		key := TaxSetAsideIdempotencyKey(alloc.ID)
		if _, err := p.taxReserve.SetAside(ctx, TaxReserveMovement{
			TenantID: tenantID, OwnerID: ownerID, PostedBy: postedBy, Amount: decision.Amount,
			PlanID: decision.PlanID, PlanVersionID: decision.PlanVersionID, PlanVersionNumber: decision.PlanVersionNumber,
			PropertyID: propertyID, OccurredAt: alloc.AppliedAt, IdempotencyKey: key,
		}); err != nil {
			return fail("could not be posted", fmt.Errorf("post: %w", err))
		}
		txID = &key
	}
	if err := p.taxSetAside.RecordTaxSetAside(ctx, decision, txID); err != nil {
		return fail("could not be recorded", err)
	}
	return decision.Amount
}
