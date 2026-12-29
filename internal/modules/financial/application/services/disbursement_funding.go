package services

import (
	"context"

	sharedDomain "maagi/internal/shared/domain"
)

// Where the money for a payment comes from (docs/proposals/agency/payments/owner-funds-before-payout.md
// §4: funding shown on every payable and payment).
const (
	FundingSourceOwnerFunds  = "owner_funds"  // the owner's collected rent
	FundingSourceAgencyFunds = "agency_funds" // the agency's own money
	FundingSourceDeposit     = "deposit"      // a deposit held for the renter
	// FundingSourceTaxReserve is the owners' tax reserves (property tax redesign P0.4): a payment to the tax
	// authority pays owners' property tax from the money set aside for it. It replaces tax_withheld, a leftover
	// of the dropped model in which the agency withheld tax from owners.
	FundingSourceTaxReserve = "tax_reserve"
)

// DisbursementFunding is how one disbursement is funded: its source, the agency advance paid with
// it (a batch row's advance), and its batch.
type DisbursementFunding struct {
	Source         string  `json:"source"`
	Advance        int64   `json:"advance"`
	AdvanceStatus  string  `json:"advance_status,omitempty"`
	BatchID        *string `json:"batch_id"`
	BatchReference string  `json:"batch_reference,omitempty"`
}

// DisbursementFundingReader looks up the funding of a page of disbursements.
// Implemented by *repositories.DisbursementBatchRepository.
type DisbursementFundingReader interface {
	ForDisbursements(ctx context.Context, tenantID sharedDomain.ID, ids []sharedDomain.ID) (map[string]DisbursementFunding, error)
}

// DisbursementFundingSource is where a payment to this payee type is paid from: an owner from their
// funds, a renter's refund from the deposit held, the tax authority from the owners' tax reserves, anyone else
// (a supplier paid directly) from agency funds.
func DisbursementFundingSource(payeeType string) string {
	switch payeeType {
	case "owner":
		return FundingSourceOwnerFunds
	case "renter":
		return FundingSourceDeposit
	case "tax_authority":
		return FundingSourceTaxReserve
	default:
		return FundingSourceAgencyFunds
	}
}
