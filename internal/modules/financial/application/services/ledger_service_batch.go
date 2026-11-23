package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// BatchLedgerEntryItem represents a single item in a batch posting request.
type BatchLedgerEntryItem struct {
	AccountID   sharedDomain.ID    `json:"account_id"`
	Amount      sharedDomain.Money `json:"amount"`
	Category    string             `json:"category"`
	Description string             `json:"description"`
	OccurredAt  time.Time          `json:"occurred_at"`
	PropertyID  *sharedDomain.ID   `json:"property_id,omitempty"`
	Notes       string             `json:"notes,omitempty"`
}

// BatchLedgerRequest represents a request to post multiple ledger entries at once.
type BatchLedgerRequest struct {
	EntryType string                 `json:"entry_type"` // charge, payment, credit, debit, payout
	Entries   []BatchLedgerEntryItem `json:"entries"`
}

// BatchEntryResult represents the result of a single entry in a batch operation.
type BatchEntryResult struct {
	AccountID string `json:"account_id"`
	Success   bool   `json:"success"`
	EntryID   string `json:"entry_id,omitempty"`
	Error     string `json:"error,omitempty"`
}

// BatchLedgerResponse represents the aggregate result of a batch posting.
type BatchLedgerResponse struct {
	TotalCount   int                `json:"total_count"`
	SuccessCount int                `json:"success_count"`
	FailureCount int                `json:"failure_count"`
	TotalAmount  sharedDomain.Money `json:"total_amount"`
	Results      []BatchEntryResult `json:"results"`
}

// PostBatchRenterEntries posts multiple ledger entries to renter accounts.
// Each entry is processed independently — partial success is supported.
func (s *LedgerService) PostBatchRenterEntries(ctx context.Context, req BatchLedgerRequest, tenantID, postedBy sharedDomain.ID) (*BatchLedgerResponse, error) {
	s.logger.Info("Posting batch renter entries",
		sharedDomain.Field{Key: "entry_type", Value: req.EntryType},
		sharedDomain.Field{Key: "count", Value: len(req.Entries)},
	)

	results := make([]BatchEntryResult, 0, len(req.Entries))
	successCount := 0
	var totalAmount int64
	currency := "XOF"

	for _, item := range req.Entries {
		result := BatchEntryResult{AccountID: item.AccountID.String()}

		var entry *domain.LedgerEntry
		var err error

		switch req.EntryType {
		case "charge":
			entry, err = s.PostChargeToRenter(ctx, PostChargeToRenterRequest{
				AccountID:   item.AccountID,
				Amount:      item.Amount,
				Category:    item.Category,
				Description: item.Description,
				OccurredAt:  item.OccurredAt,
				PropertyID:  item.PropertyID,
				Notes:       item.Notes,
			}, tenantID, postedBy)
		case "payment":
			entry, err = s.PostPaymentToRenter(ctx, PostPaymentToRenterRequest{
				AccountID:   item.AccountID,
				Amount:      item.Amount,
				Category:    item.Category,
				Description: item.Description,
				OccurredAt:  item.OccurredAt,
				PropertyID:  item.PropertyID,
				Notes:       item.Notes,
			}, tenantID, postedBy)
		default:
			err = sharedDomain.NewDomainError("invalid_entry_type",
				fmt.Sprintf("Invalid entry type '%s' for renter batch. Use 'charge' or 'payment'", req.EntryType))
		}

		if err != nil {
			result.Success = false
			result.Error = err.Error()
		} else {
			result.Success = true
			result.EntryID = entry.GetID().String()
			successCount++
			totalAmount += item.Amount.Amount
			currency = item.Amount.Currency
		}

		results = append(results, result)
	}

	return &BatchLedgerResponse{
		TotalCount:   len(req.Entries),
		SuccessCount: successCount,
		FailureCount: len(req.Entries) - successCount,
		TotalAmount:  sharedDomain.NewMoneyFromMinorUnits(totalAmount, currency),
		Results:      results,
	}, nil
}

// PostBatchOwnerEntries posts multiple ledger entries to owner accounts.
// Each entry is processed independently — partial success is supported.
func (s *LedgerService) PostBatchOwnerEntries(ctx context.Context, req BatchLedgerRequest, tenantID, postedBy sharedDomain.ID) (*BatchLedgerResponse, error) {
	s.logger.Info("Posting batch owner entries",
		sharedDomain.Field{Key: "entry_type", Value: req.EntryType},
		sharedDomain.Field{Key: "count", Value: len(req.Entries)},
	)

	results := make([]BatchEntryResult, 0, len(req.Entries))
	successCount := 0
	var totalAmount int64
	currency := "XOF"

	for _, item := range req.Entries {
		result := BatchEntryResult{AccountID: item.AccountID.String()}

		var entry *domain.LedgerEntry
		var err error

		switch req.EntryType {
		case "credit":
			entry, err = s.PostChargeToOwner(ctx, item.AccountID, item.Amount, item.Category, item.Description, item.PropertyID, item.OccurredAt, tenantID, postedBy)
		case "debit":
			// PostChargeToOwner adds to balance (credit). For debit we use PostPaymentToOwner (subtracts from balance).
			entry, err = s.PostPaymentToOwner(ctx, item.AccountID, item.Amount, item.Description, item.OccurredAt, tenantID, postedBy)
		case "payout":
			entry, err = s.PostPaymentToOwner(ctx, item.AccountID, item.Amount, item.Description, item.OccurredAt, tenantID, postedBy)
		default:
			err = sharedDomain.NewDomainError("invalid_entry_type",
				fmt.Sprintf("Invalid entry type '%s' for owner batch. Use 'credit', 'debit', or 'payout'", req.EntryType))
		}

		if err != nil {
			result.Success = false
			result.Error = err.Error()
		} else {
			result.Success = true
			result.EntryID = entry.GetID().String()
			successCount++
			totalAmount += item.Amount.Amount
			currency = item.Amount.Currency
		}

		results = append(results, result)
	}

	return &BatchLedgerResponse{
		TotalCount:   len(req.Entries),
		SuccessCount: successCount,
		FailureCount: len(req.Entries) - successCount,
		TotalAmount:  sharedDomain.NewMoneyFromMinorUnits(totalAmount, currency),
		Results:      results,
	}, nil
}
