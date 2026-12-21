package modules

import (
	"context"
	"fmt"

	"maagi/cmd/api/bootstrap"
	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	importProcessors "maagi/internal/modules/import/infrastructure/processors"
	legacyResolvers "maagi/internal/modules/import/infrastructure/resolvers"
	ownerServices "maagi/internal/modules/owner/application/services"
	propertyServices "maagi/internal/modules/property/application/services"
	"maagi/internal/shared/domain"
)

// registerStatementLineProcessors registers the owner statement-line imports:
// expenses (linked to existing vendors only, advanced through their
// lifecycle), lines held in the review bucket, and historical loans with their
// paybacks (split_statement_lines.py). The review and advance services are
// reached through the FinancialModule when an import runs, since the review
// service is built at route registration.
func (m *ImportModule) registerStatementLineProcessors(
	app *bootstrap.Application,
	fm *FinancialModule,
	ownerService *ownerServices.OwnerService,
	propertyService *propertyServices.PropertyService,
) error {
	expenses := importProcessors.NewExpenseImportProcessorWithServices(
		fm.GetExpenseService(), fm.GetVendorService(), ownerService, propertyService,
	).WithLegacyResolver(legacyResolvers.NewPgxLegacyEntityResolver(app.PilotPgxPool))
	if err := m.registry.Register(expenses); err != nil {
		return fmt.Errorf("failed to register expenses processor: %w", err)
	}
	app.Logger.Info("✅ Registered Expense import processor (bulk historical expense import; links existing vendors, never creates them; lifecycle advancement)")

	review := importProcessors.NewReviewItemImportProcessor(reviewHolderAdapter{fm}).
		WithLegacyResolver(legacyResolvers.NewPgxLegacyEntityResolver(app.PilotPgxPool))
	if err := m.registry.Register(review); err != nil {
		return fmt.Errorf("failed to register review_items processor: %w", err)
	}
	advances := importProcessors.NewOwnerAdvanceImportProcessor(loanPaybackAdapter{fm}).
		WithLegacyResolver(legacyResolvers.NewPgxLegacyEntityResolver(app.PilotPgxPool))
	if err := m.registry.Register(advances); err != nil {
		return fmt.Errorf("failed to register owner_advances processor: %w", err)
	}
	app.Logger.Info("✅ Registered review_items and owner_advances import processors")
	return nil
}

// reviewHolderAdapter satisfies the import's ReviewHolder port with the review bucket.
type reviewHolderAdapter struct{ fm *FinancialModule }

func (a reviewHolderAdapter) HoldImportedLine(ctx context.Context, r importProcessors.ReviewHoldRequest, tenantID, actorID domain.ID) (domain.ID, error) {
	item, err := a.fm.HoldForReview(ctx, financialServices.HoldInput{
		Reason: financialDomain.ReviewReason(r.Reason), ReasonDetail: r.ReasonDetail,
		SourceType: "import", SourceRef: r.SourceRef, OwnerID: r.OwnerID,
		Amount: r.Amount, OccurredOn: r.OccurredOn, Description: r.Description, Proposed: r.Proposed,
	}, tenantID, actorID)
	if err != nil {
		return domain.ID{}, err
	}
	return item.ID, nil
}

// loanPaybackAdapter satisfies the import's LoanPaybackImporter port with the advance register.
type loanPaybackAdapter struct{ fm *FinancialModule }

func (a loanPaybackAdapter) ImportLoanPayback(ctx context.Context, r importProcessors.LoanPaybackRequest, tenantID, actorID domain.ID) (domain.ID, bool, error) {
	adv, created, err := a.fm.ImportLoanPayback(ctx, financialServices.LoanPaybackInput{
		OwnerID: r.OwnerID, Amount: r.Amount, PaidOn: r.PaidOn, RecoveredOn: r.RecoveredOn,
		Description: r.Description, SourceRef: r.SourceRef,
	}, tenantID, actorID)
	if err != nil {
		return domain.ID{}, false, err
	}
	return adv.ID, created, nil
}
