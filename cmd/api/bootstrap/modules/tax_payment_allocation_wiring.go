package modules

import (
	"context"
	"errors"
	"strings"
	"time"

	"maagi/cmd/api/bootstrap"
	financialServices "maagi/internal/modules/financial/application/services"
	taxServices "maagi/internal/modules/tax/application/services"
	taxDomain "maagi/internal/modules/tax/domain"
	taxRepositories "maagi/internal/modules/tax/infrastructure/repositories"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// tax_payment_allocation_wiring.go — property tax redesign P0.4b: the two ports between a Payment Center payment
// to the tax authority (financial module) and the instalments it pays (tax module). The financial module never
// imports the tax domain; both adapters resolve the other module when used, so module start order does not
// matter, and every call joins the caller's tenant transaction (same pool, ambient pgx tx).

// taxPaymentAllocations returns the module's allocation service, building it on first use.
func (m *TaxModule) taxPaymentAllocations(app *bootstrap.Application) *taxServices.TaxPaymentAllocationService {
	if m.taxPaymentAllocationSvc == nil {
		pool := app.PilotPgxPool
		var tx persistence.TxManager = database.NewPgxTxManager(pool)
		plans := taxRepositories.NewSqlcFundingPlanRepository(pool)
		recorder := taxServices.NewFundingPlanService(plans, plans, tx, nil).WithReserve(taxRepositories.NewSqlcSetAsideRepository(pool), nil)
		var events taxServices.EventSaver
		if app.OutboxStore != nil {
			events = app.OutboxStore
		}
		m.taxPaymentAllocationSvc = taxServices.NewTaxPaymentAllocationService(
			taxRepositories.NewSqlcTaxPaymentAllocationRepository(pool), tx, recorder, events).
			WithTaskSync(m.taxTaskSyncQueue(app))
	}
	return m.taxPaymentAllocationSvc
}

// taxPaymentAllocatorAdapter gives the disbursement service the tax module's instalment allocations.
type taxPaymentAllocatorAdapter struct {
	app     *bootstrap.Application
	country func(ctx context.Context, tenantID sharedDomain.ID) string
}

var _ financialServices.TaxPaymentAllocator = taxPaymentAllocatorAdapter{}

func (a taxPaymentAllocatorAdapter) service() (*taxServices.TaxPaymentAllocationService, error) {
	tax, ok := a.app.ModuleRegistry.GetModule("Tax").(*TaxModule)
	if !ok || tax == nil {
		return nil, financialServices.ErrTaxPaymentUnavailable
	}
	return tax.taxPaymentAllocations(a.app), nil
}

// allocationError words a tax module error in the disbursement API's style: tax.payment.obligation_overallocated
// becomes the domain error tax_payment_obligation_overallocated.
func allocationError(err error) error {
	var fe *taxDomain.FiscalError
	if errors.As(err, &fe) && strings.HasPrefix(fe.Code, "tax.payment.") {
		return sharedDomain.NewDomainError(strings.ReplaceAll(fe.Code, ".", "_"), fe.Message)
	}
	return err
}

func plannedFrom(list []*taxDomain.TaxPaymentAllocation) []financialServices.PlannedTaxAllocation {
	out := make([]financialServices.PlannedTaxAllocation, 0, len(list))
	for _, x := range list {
		out = append(out, financialServices.PlannedTaxAllocation{
			ID: x.ID, InstallmentID: x.InstallmentID, DossierID: x.DossierID, OwnerID: x.OwnerID, PropertyID: x.PropertyID,
			Amount: x.Amount, FromReserve: x.FromReserve, Advance: x.Advance, Currency: x.Currency,
			FiscalYear: x.FiscalYear, InstallmentNumber: x.InstallmentNumber,
		})
	}
	return out
}

func (a taxPaymentAllocatorAdapter) Plan(ctx context.Context, req financialServices.TaxAllocationPlanRequest) ([]financialServices.PlannedTaxAllocation, error) {
	svc, err := a.service()
	if err != nil {
		return nil, err
	}
	lines := make([]taxServices.TaxAllocationLine, len(req.Lines))
	for i, l := range req.Lines {
		lines[i] = taxServices.TaxAllocationLine{InstallmentID: l.ObligationID, FromReserve: l.FromReserve, Advance: l.Advance}
	}
	country := ""
	if a.country != nil {
		country = a.country(ctx, req.TenantID)
	}
	list, err := svc.Plan(ctx, taxServices.PlanTaxAllocationsRequest{
		TenantID: req.TenantID, DisbursementID: req.DisbursementID, AccountingPost: req.AccountingPost,
		Currency: req.Currency, CountryCode: country, Lines: lines, CreatedBy: req.CreatedBy,
	})
	if err != nil {
		return nil, allocationError(err)
	}
	return plannedFrom(list), nil
}

func (a taxPaymentAllocatorAdapter) PlannedFromReserve(ctx context.Context, tenantID sharedDomain.ID, exclude *sharedDomain.ID, ownerIDs []sharedDomain.ID) (map[sharedDomain.ID]int64, error) {
	svc, err := a.service()
	if err != nil {
		return nil, err
	}
	return svc.PlannedFromReserve(ctx, tenantID, exclude, ownerIDs)
}

func (a taxPaymentAllocatorAdapter) Open(ctx context.Context, tenantID, disbursementID sharedDomain.ID) ([]financialServices.PlannedTaxAllocation, error) {
	svc, err := a.service()
	if err != nil {
		return nil, err
	}
	list, err := svc.Open(ctx, tenantID, disbursementID)
	if err != nil {
		return nil, err
	}
	return plannedFrom(list), nil
}

func (a taxPaymentAllocatorAdapter) MarkSent(ctx context.Context, tenantID, disbursementID sharedDomain.ID, sent []financialServices.SentTaxAllocation, at time.Time, by sharedDomain.ID) error {
	svc, err := a.service()
	if err != nil {
		return err
	}
	rows := make([]taxServices.SentTaxAllocation, len(sent))
	for i, s := range sent {
		rows[i] = taxServices.SentTaxAllocation{AllocationID: s.AllocationID, LedgerTransactionID: s.LedgerTransactionID}
	}
	return allocationError(svc.MarkSent(ctx, tenantID, disbursementID, rows, at, by))
}

func (a taxPaymentAllocatorAdapter) Release(ctx context.Context, tenantID, disbursementID sharedDomain.ID) error {
	svc, err := a.service()
	if err != nil {
		return err
	}
	return svc.Release(ctx, tenantID, disbursementID)
}

func (a taxPaymentAllocatorAdapter) ForDisbursements(ctx context.Context, tenantID sharedDomain.ID, ids []sharedDomain.ID) (map[string][]financialServices.TaxAllocationView, error) {
	svc, err := a.service()
	if err != nil {
		return nil, err
	}
	byID, err := svc.ForDisbursements(ctx, tenantID, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[string][]financialServices.TaxAllocationView, len(byID))
	for k, list := range byID {
		views := make([]financialServices.TaxAllocationView, 0, len(list))
		for _, v := range list {
			receiptID := ""
			if v.ReceiptID != nil {
				receiptID = v.ReceiptID.String()
			}
			views = append(views, financialServices.TaxAllocationView{
				ID: v.ID.String(), DisbursementID: v.DisbursementID.String(), DossierID: v.DossierID.String(),
				InstallmentID: v.InstallmentID.String(), OwnerID: v.OwnerID.String(), OwnerName: v.OwnerName,
				OwnerSalutation: v.OwnerSalutation, AssetLabel: v.AssetLabel, FiscalYear: v.FiscalYear,
				InstallmentNumber: v.InstallmentNumber, DueDate: v.DueDate, AccountingPost: v.AccountingPost, Amount: v.Amount,
				FromReserve: v.FromReserve, Advance: v.Advance, Currency: v.Currency, Status: v.Status,
				ReceiptStatus: v.ReceiptStatus, ReceiptID: receiptID, ReceiptNumber: v.ReceiptNumber, SentAt: v.SentAt, ReleasedAt: v.ReleasedAt, CreatedAt: v.CreatedAt,
			})
		}
		out[k] = views
	}
	return out, nil
}

// ownerReserveReaderAdapter gives the tax module the owners' tax reserves, read from the financial ledger.
type ownerReserveReaderAdapter struct {
	app *bootstrap.Application
}

var _ taxServices.OwnerReserveReader = ownerReserveReaderAdapter{}

func (r ownerReserveReaderAdapter) ReservedForOwners(ctx context.Context, tenantID sharedDomain.ID, ownerIDs []sharedDomain.ID) (map[sharedDomain.ID]int64, error) {
	fin, ok := r.app.ModuleRegistry.GetModule("Financial").(*FinancialModule)
	if !ok || fin == nil || fin.GetOwnerTaxReserveService() == nil {
		return map[sharedDomain.ID]int64{}, nil // no ledger: no reserve to show
	}
	return fin.GetOwnerTaxReserveService().ReservedForOwners(ctx, tenantID, ownerIDs)
}
