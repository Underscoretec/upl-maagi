package modules

import (
	"context"
	"errors"

	"maagi/cmd/api/bootstrap"
	financialServices "maagi/internal/modules/financial/application/services"
	taxServices "maagi/internal/modules/tax/application/services"
	sharedDomain "maagi/internal/shared/domain"
)

// tax_set_aside_wiring.go — property tax redesign P0.3 part B: the two ports between the financial module and
// the owner funding plans of the tax module. The financial module never imports the tax domain; both adapters
// resolve the other module when used, so module start order does not matter.

// taxSetAsideAdapter gives the invoice ledger poster the tax module's deduction run.
type taxSetAsideAdapter struct {
	app *bootstrap.Application
}

var _ financialServices.TaxSetAsideCalculator = taxSetAsideAdapter{}

func (a taxSetAsideAdapter) service() (*taxServices.TaxSetAsideService, error) {
	tax, ok := a.app.ModuleRegistry.GetModule("Tax").(*TaxModule)
	if !ok || tax == nil {
		return nil, errors.New("the tax module is not available to set money aside for property tax")
	}
	return tax.setAsideService(a.app), nil
}

func (a taxSetAsideAdapter) CalculateTaxSetAside(ctx context.Context, req financialServices.TaxSetAsideRequest) (*financialServices.TaxSetAsideDecision, error) {
	svc, err := a.service()
	if err != nil {
		return nil, err
	}
	d, err := svc.Decide(ctx, taxServices.SetAsideRequest{
		TenantID: req.TenantID, OwnerID: req.OwnerID, AllocationID: req.AllocationID, PropertyID: req.PropertyID,
		Currency: req.OwnerShare.Currency, RentCollected: req.RentCollected.Amount, OwnerShare: req.OwnerShare.Amount,
		Reserved: req.Reserved.Amount, OccurredAt: req.OccurredAt,
	})
	if err != nil || d == nil {
		return nil, err
	}
	return &financialServices.TaxSetAsideDecision{
		Amount:        sharedDomain.NewMoneyFromMinorUnits(d.Amount, d.Currency),
		PlanID:        d.PlanID,
		PlanVersionID: d.VersionID, PlanVersionNumber: d.VersionNumber,
		Replayed: d.Replayed, Token: d,
	}, nil
}

func (a taxSetAsideAdapter) RecordTaxSetAside(ctx context.Context, decision *financialServices.TaxSetAsideDecision, transactionID *sharedDomain.ID) error {
	svc, err := a.service()
	if err != nil {
		return err
	}
	d, ok := decision.Token.(*taxServices.SetAsideDecision)
	if !ok {
		return errors.New("tax set-aside decision does not come from the tax module")
	}
	return svc.Record(ctx, d, transactionID)
}

// taxReserveReleaser gives the funding plan service the financial module's tax reserve release.
type taxReserveReleaser struct {
	app *bootstrap.Application
}

var _ taxServices.ReserveReleaser = taxReserveReleaser{}

func (r taxReserveReleaser) ReleaseTaxReserve(ctx context.Context, rel taxServices.ReserveRelease) (*taxServices.ReserveReleaseResult, error) {
	fin, ok := r.app.ModuleRegistry.GetModule("Financial").(*FinancialModule)
	if !ok || fin == nil || fin.GetOwnerTaxReserveService() == nil {
		return nil, errors.New("the financial module is not available to release the tax reserve")
	}
	svc := fin.GetOwnerTaxReserveService()
	// Never release more than the owner's reserve holds (it may have paid an obligation since).
	reserved, err := svc.ReservedForOwner(ctx, rel.OwnerID, rel.TenantID)
	if err != nil {
		return nil, err
	}
	amount := rel.Amount
	if reserved.Amount < amount {
		amount = reserved.Amount
	}
	if amount <= 0 {
		return &taxServices.ReserveReleaseResult{}, nil
	}
	res, err := svc.Release(ctx, financialServices.TaxReserveMovement{
		TenantID: rel.TenantID, OwnerID: rel.OwnerID, PostedBy: rel.PostedBy,
		Amount: sharedDomain.NewMoneyFromMinorUnits(amount, rel.Currency),
		PlanID: rel.PlanID, PlanVersionID: rel.VersionID, PlanVersionNumber: rel.VersionNumber,
		OccurredAt: rel.OccurredAt, IdempotencyKey: rel.TransactionID,
	})
	if err != nil {
		return nil, err
	}
	if res.Replayed {
		return &taxServices.ReserveReleaseResult{Replayed: true}, nil
	}
	return &taxServices.ReserveReleaseResult{Released: amount}, nil
}
