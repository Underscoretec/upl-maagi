package adapters

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	financialServices "maagi/internal/modules/financial/application/services"
	sharedDomain "maagi/internal/shared/domain"
)

// PostSaleCommissionRequest contains the data needed to post sale commission ledger entries.
type PostSaleCommissionRequest struct {
	OwnerAccountID sharedDomain.ID `json:"owner_account_id"`
	EngagementID   sharedDomain.ID `json:"engagement_id"`
	PropertyID     sharedDomain.ID `json:"property_id"`
	TransactionID  sharedDomain.ID `json:"transaction_id"`
	SalePrice      json.RawMessage `json:"sale_price"`
	CommissionRate float64         `json:"commission_rate"`
	Description    string          `json:"description"`
	OccurredAt     time.Time       `json:"occurred_at"`
	PostedBy       sharedDomain.ID `json:"posted_by"`
}

// SalesFinancialAdapter bridges the sales module to the financial ledger.
// When a sale completes, it posts commission entries to the owner's account.
type SalesFinancialAdapter struct {
	ledgerService *financialServices.LedgerService
	logger        sharedDomain.Logger
}

// NewSalesFinancialAdapter creates a new SalesFinancialAdapter.
func NewSalesFinancialAdapter(
	ledgerService *financialServices.LedgerService,
	logger sharedDomain.Logger,
) *SalesFinancialAdapter {
	return &SalesFinancialAdapter{
		ledgerService: ledgerService,
		logger:        logger,
	}
}

// PostSaleCommissionEntry posts a sale commission entry to the owner's account ledger.
// It credits the owner with the net sale proceeds (sale price minus commission).
// The commission is retained by the agency (implied by the difference).
func (a *SalesFinancialAdapter) PostSaleCommissionEntry(
	ctx context.Context,
	req PostSaleCommissionRequest,
	tenantID sharedDomain.ID,
) error {
	a.logger.Info("Posting sale commission to owner account",
		sharedDomain.Field{Key: "owner_account_id", Value: req.OwnerAccountID},
		sharedDomain.Field{Key: "engagement_id", Value: req.EngagementID},
		sharedDomain.Field{Key: "commission_rate", Value: req.CommissionRate},
	)

	// Parse the sale price from JSON to Money
	salePrice, err := parseMoney(req.SalePrice)
	if err != nil {
		return fmt.Errorf("failed to parse sale price: %w", err)
	}

	// Calculate commission amount
	commissionAmount := sharedDomain.NewMoneyFromMinorUnits(
		int64(float64(salePrice.Amount)*req.CommissionRate/100),
		salePrice.Currency,
	)

	// Net proceeds = sale price - commission
	netProceeds, err := salePrice.Subtract(commissionAmount)
	if err != nil {
		return fmt.Errorf("failed to calculate net proceeds: %w", err)
	}

	// Post net proceeds to owner account (what agency owes owner)
	description := req.Description
	if description == "" {
		description = fmt.Sprintf("Sale proceeds (net of %.1f%% commission)", req.CommissionRate)
	}

	propertyID := req.PropertyID
	_, err = a.ledgerService.PostChargeToOwner(
		ctx,
		req.OwnerAccountID,
		netProceeds,
		"sale_proceeds",
		description,
		&propertyID,
		req.OccurredAt,
		tenantID,
		req.PostedBy,
	)
	if err != nil {
		return fmt.Errorf("failed to post sale proceeds to owner account: %w", err)
	}

	a.logger.Info("Sale commission posted successfully",
		sharedDomain.Field{Key: "sale_price", Value: salePrice.Amount},
		sharedDomain.Field{Key: "commission", Value: commissionAmount.Amount},
		sharedDomain.Field{Key: "net_proceeds", Value: netProceeds.Amount},
	)

	return nil
}

// parseMoney converts a JSON-encoded money value to a sharedDomain.Money.
func parseMoney(raw json.RawMessage) (sharedDomain.Money, error) {
	if raw == nil || len(raw) == 0 {
		return sharedDomain.Money{}, fmt.Errorf("empty money value")
	}

	var money sharedDomain.Money
	if err := json.Unmarshal(raw, &money); err != nil {
		return sharedDomain.Money{}, fmt.Errorf("failed to unmarshal money: %w", err)
	}

	return money, nil
}
