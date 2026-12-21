package modules

import (
	"context"
	"fmt"
	"math"

	engagementServices "maagi/internal/modules/engagement/application/services"
	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// engagementTaxFeePosterAdapter charges a tax engagement's yearly fee to the
// owner as an agency_fee transaction (engagement → financial bridge, in the
// composition root): the owner's balance goes down, the agency's commission
// revenue goes up, and the owner statement lists it with the expenses. The
// idempotency key makes it once per engagement and year.
type engagementTaxFeePosterAdapter struct {
	tx       *financialServices.TransactionService
	currency tenantCurrencyReader
}

func (a engagementTaxFeePosterAdapter) PostTaxFee(ctx context.Context, tenantID sharedDomain.ID, c engagementServices.TaxFeeCharge) error {
	currency := "XOF"
	if a.currency != nil {
		if cur, err := a.currency.GetTenantCurrency(ctx, tenantID); err == nil && cur != "" {
			currency = cur
		}
	}
	unit, err := sharedDomain.NewMoney(1, currency) // minor units per major unit
	if err != nil {
		return err
	}
	minor := int64(math.Round(c.Fee.Amount * float64(unit.Amount)))
	if minor <= 0 {
		return nil
	}
	from, to := c.Fee.From, c.Fee.To
	engagementID := c.EngagementID
	system := sharedDomain.MustParseID(sharedDomain.SystemUserID)
	// The owner statement prints the description as-is, and statements are in French.
	description := fmt.Sprintf("Frais de gestion fiscale %d (du %s au %s) — %s",
		c.Fee.Year, from.Format("02/01/2006"), to.Format("02/01/2006"), c.Reference)

	_, err = a.tx.CreateTransaction(ctx, financialServices.CreateTransactionRequest{
		TransactionType: "agency_fee",
		Category:        financialDomain.CategoryAgencyFee,
		Description:     description,
		Amount:          sharedDomain.NewMoneyFromMinorUnits(minor, currency),
		ClientID:        c.OwnerID,
		ClientName:      "Propriétaire",
		AgentID:         system,
		AgentName:       "MAAGI",
		PropertyID:      c.PropertyID,
		PropertyTitle:   c.Reference,
		TransactionDate: &from,
		EffectiveDate:   &from,
		Metadata: map[string]interface{}{
			"engagement_id": engagementID.String(),
			"fee_year":      fmt.Sprintf("%d", c.Fee.Year),
			// period_start/period_end reach the ledger entries (the ledger tab shows them).
			"period_start": from.Format("2006-01-02"),
			"period_end":   to.Format("2006-01-02"),
		},
		Source:         "engagement_tax_fee",
		SourceType:     "engagement_tax_fee",
		SourceID:       &engagementID,
		IdempotencyKey: fmt.Sprintf("engagement_tax_fee:%s:%d", engagementID, c.Fee.Year),
	}, tenantID, system)
	return err
}

var _ engagementServices.TaxFeePoster = engagementTaxFeePosterAdapter{}
