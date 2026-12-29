package services

import (
	"context"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ActiveRentalEngagementReader resolves a property's active rental engagement for
// commission purposes — its id (for the commission scope chain) and its
// commission rate (nil = unset). `set` is false when the property has no active
// rental engagement. This is a consumer-owned port so financial services does not
// import the engagement module's domain; the adapter over EngagementRepository
// lives in the bootstrap layer.
type ActiveRentalEngagementReader interface {
	ActiveRentalEngagement(ctx context.Context, propertyID, tenantID sharedDomain.ID) (engagementID *sharedDomain.ID, rate *float64, set bool, err error)
}

// LeaseScopeReader resolves where a lease sits in the commission scope chain: its
// unit and the engagement it was signed under. Optional: an engagement reader that
// also implements it lets unit-scope rules apply, and lets a lease under a closed
// engagement still match its engagement's rule.
type LeaseScopeReader interface {
	LeaseScope(ctx context.Context, leaseID, tenantID sharedDomain.ID) (unitID, engagementID *sharedDomain.ID, err error)
}

// rentCommissionResult is the resolved agency commission for a rent allocation.
type rentCommissionResult struct {
	Amount        sharedDomain.Money
	EffectiveRate float64 // for display/description only (percentage)
	Source        string  // "commission_rule" | "engagement" | "owner_account"
}

// resolveRentCommission computes the agency commission for one rent allocation —
// the SINGLE definition of that math, shared by InvoiceLedgerPoster (which posts
// it) and InvoiceLedgerReconciliationService (which re-derives the expected
// value), so the two can never diverge (commission-resolution.md §14).
//
// Precedence, matching the poster exactly:
//  1. an authored commission_rules rule over the lease/property/engagement chain
//     (percentage, fixed or tiered, incl. per-unit/per-lease overrides) —
//     CommissionResolver.Commission on rentPortion, fixed and tiered prorated
//     against the lease's monthly rent;
//  2. else the active rental engagement's rate (#1171, per-property);
//  3. else the owner-account rate.
//
// engagementReader and resolver are nil-safe. warn may be nil (the reconciliation
// re-derives silently). The legacy percentage branches use the same truncating
// int64 cast as ledger_service.go's split.
func resolveRentCommission(
	ctx context.Context,
	tenantID sharedDomain.ID,
	invoice *domain.Invoice,
	rentPortion sharedDomain.Money,
	ownerAccountRate float64,
	asOf time.Time,
	engagementReader ActiveRentalEngagementReader,
	resolver *CommissionResolver,
	warn func(msg string, fields ...sharedDomain.Field),
) rentCommissionResult {
	warnf := func(msg string, fields ...sharedDomain.Field) {
		if warn != nil {
			warn(msg, fields...)
		}
	}
	// Commission is on the full rent: with renter withholding the cash portion is grossed up to the rent
	// it settles (Invoice.RentCommissionBase); the owner still gets the cash portion less commission.
	base := invoice.RentCommissionBase(rentPortion)

	commissionRate := ownerAccountRate
	source := "owner_account"
	var engagementID *sharedDomain.ID
	if engagementReader != nil && invoice.PropertyID != nil && !invoice.PropertyID.IsEmpty() {
		id, rate, set, engErr := engagementReader.ActiveRentalEngagement(ctx, *invoice.PropertyID, tenantID)
		switch {
		case engErr != nil:
			warnf("rent commission: engagement rate lookup failed — using owner-account rate",
				sharedDomain.Field{Key: "property_id", Value: invoice.PropertyID.String()},
				sharedDomain.Field{Key: "error", Value: engErr.Error()})
		case set:
			if id != nil {
				engagementID = id
			}
			if rate != nil {
				commissionRate = *rate
				source = "engagement"
			}
		}
	}

	if resolver != nil {
		chain := domain.CommissionScopeChain{
			LeaseID:      invoice.LeaseID,
			PropertyID:   invoice.PropertyID,
			EngagementID: engagementID,
		}
		if ls, ok := engagementReader.(LeaseScopeReader); ok && invoice.LeaseID != nil && !invoice.LeaseID.IsEmpty() {
			unitID, leaseEngagementID, lerr := ls.LeaseScope(ctx, *invoice.LeaseID, tenantID)
			if lerr != nil {
				warnf("rent commission: lease scope lookup failed — unit rules skipped",
					sharedDomain.Field{Key: "lease_id", Value: invoice.LeaseID.String()},
					sharedDomain.Field{Key: "error", Value: lerr.Error()})
			} else {
				chain.UnitID = unitID
				if leaseEngagementID != nil {
					chain.EngagementID = leaseEngagementID // the lease's own engagement, even once closed
				}
			}
		}
		rule, rerr := resolver.Resolve(ctx, tenantID, chain, domain.CommissionKindManagement, asOf)
		switch {
		case rerr != nil:
			warnf("rent commission: rule resolve failed — using legacy rate",
				sharedDomain.Field{Key: "invoice_id", Value: invoice.ID.String()},
				sharedDomain.Field{Key: "error", Value: rerr.Error()})
		case rule != nil:
			// Fixed and tiered are prorated on the rent the invoice bills; the commission never exceeds the cash
			// collected, so the owner's share is never negative.
			amt := capCommission(resolver.CommissionForInvoice(ctx, tenantID, rule, invoice, base.Amount), rentPortion.Amount)
			eff := 0.0
			if base.Amount > 0 {
				eff = float64(amt) / float64(base.Amount) * 100
			}
			return rentCommissionResult{
				Amount:        sharedDomain.NewMoneyFromMinorUnits(amt, rentPortion.Currency),
				EffectiveRate: eff,
				Source:        "commission_rule",
			}
		}
	}

	return rentCommissionResult{
		Amount: sharedDomain.NewMoneyFromMinorUnits(
			int64(float64(base.Amount)*commissionRate/100), rentPortion.Currency),
		EffectiveRate: commissionRate,
		Source:        source,
	}
}
