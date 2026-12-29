package modules

import (
	"context"
	"fmt"

	"maagi/cmd/api/bootstrap"
	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	taxInterfaces "maagi/internal/modules/tax/application/interfaces"
	taxServices "maagi/internal/modules/tax/application/services"
	sharedDomain "maagi/internal/shared/domain"
)

// tax_service_charge_adapter.go — the expanded tax service's charges (property tax redesign P0.5e). Work the owner
// signed for is charged as an agency_fee transaction (tax → financial bridge, in the composition root), like the
// yearly tax fee: the owner's balance goes down, the agency's fee revenue goes up, the owner statement lists it with
// the expenses. The idempotency key makes it once per piece of work. The financial module is resolved per call.
type taxServiceChargeAdapter struct {
	tx func() *financialServices.TransactionService
}

// newTaxServiceChargeAdapter resolves the financial module's transaction service per call.
func newTaxServiceChargeAdapter(app *bootstrap.Application) taxServiceChargeAdapter {
	return taxServiceChargeAdapter{tx: func() *financialServices.TransactionService {
		if fm, ok := app.ModuleRegistry.GetModule("Financial").(*FinancialModule); ok && fm != nil {
			return fm.GetTransactionService()
		}
		return nil
	}}
}

var _ taxServices.TaxServiceChargePoster = taxServiceChargeAdapter{}

func (a taxServiceChargeAdapter) PostTaxServiceCharge(ctx context.Context, tenantID sharedDomain.ID, c taxServices.TaxServiceCharge) (sharedDomain.ID, error) {
	txs := a.tx()
	if txs == nil {
		return sharedDomain.ID{}, fmt.Errorf("tax service charge: the financial module is unavailable")
	}
	system := sharedDomain.MustParseID(sharedDomain.SystemUserID)
	itemID := c.ItemID
	performed := c.PerformedOn
	// The owner statement prints the description as-is, and statements are in French.
	description := "Service fiscal : " + c.Description
	if c.Description == "" {
		description = "Service fiscal : " + c.Service
	}
	tx, err := txs.CreateTransaction(ctx, financialServices.CreateTransactionRequest{
		TransactionType: "agency_fee",
		Category:        financialDomain.CategoryAgencyFee,
		Description:     description,
		Amount:          sharedDomain.NewMoneyFromMinorUnits(c.Amount, c.Currency),
		ClientID:        c.OwnerID,
		ClientName:      "Propriétaire",
		AgentID:         system,
		AgentName:       "MAAGI",
		PropertyID:      c.PropertyID,
		TransactionDate: &performed,
		EffectiveDate:   &performed,
		Metadata: map[string]interface{}{
			"tax_service":      c.Service,
			"tax_service_item": itemID.String(),
			"period_start":     performed.Format("2006-01-02"),
			"period_end":       performed.Format("2006-01-02"),
		},
		Source:         "tax_service",
		SourceType:     "tax_service",
		SourceID:       &itemID,
		IdempotencyKey: fmt.Sprintf("tax_service:%s", itemID),
	}, tenantID, system)
	if err != nil {
		return sharedDomain.ID{}, err
	}
	return tx.ID, nil
}

var _ taxInterfaces.DeclarationFeePoster = taxServiceChargeAdapter{}

// PostDeclarationFee charges a filed property declaration's fee to the owner (property tax redesign P1.3), as an
// agency_fee transaction once per declaration.
func (a taxServiceChargeAdapter) PostDeclarationFee(ctx context.Context, tenantID sharedDomain.ID, c taxInterfaces.DeclarationFeeCharge) error {
	txs := a.tx()
	if txs == nil {
		return fmt.Errorf("declaration fee: the financial module is unavailable")
	}
	system := sharedDomain.MustParseID(sharedDomain.SystemUserID)
	declarationID := c.DeclarationID
	on := c.On
	propertyID := sharedDomain.ID{}
	if c.PropertyID != nil {
		propertyID = *c.PropertyID
	}
	// The owner statement prints the description as-is, and statements are in French.
	description := fmt.Sprintf("Frais de déclaration foncière %d — %s", c.FiscalYear, c.AssetLabel)
	_, err := txs.CreateTransaction(ctx, financialServices.CreateTransactionRequest{
		TransactionType: "agency_fee",
		Category:        financialDomain.CategoryAgencyFee,
		Description:     description,
		Amount:          sharedDomain.NewMoneyFromMinorUnits(c.Total, c.Currency),
		ClientID:        c.OwnerID,
		ClientName:      "Propriétaire",
		AgentID:         system,
		AgentName:       "MAAGI",
		PropertyID:      propertyID,
		PropertyTitle:   c.AssetLabel,
		TransactionDate: &on,
		EffectiveDate:   &on,
		Metadata: map[string]interface{}{
			"property_declaration": declarationID.String(),
			"fiscal_year":          fmt.Sprintf("%d", c.FiscalYear),
			"period_start":         on.Format("2006-01-02"),
			"period_end":           on.Format("2006-01-02"),
		},
		Source:         "tax_declaration_fee",
		SourceType:     "tax_declaration_fee",
		SourceID:       &declarationID,
		IdempotencyKey: fmt.Sprintf("tax_declaration_fee:%s", declarationID),
	}, tenantID, system)
	return err
}
