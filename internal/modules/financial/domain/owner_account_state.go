package domain

import (
	"fmt"

	sharedDomain "maagi/internal/shared/domain"
)

// OwnerAccountState is the ACCOUNTING axis of the owner account (Model B
// two-axis status model). It describes the money / posting state only — the
// relationship lifecycle (draft/active/dormant/inactive) is a separate,
// projected concern (see OwnerLifecycle).
//
// Stored in financial.owner_accounts.account_state (migration
// 20261007180000_split_owner_account_state.sql). Supersedes the accounting role
// of the legacy OwnerAccountStatus.
type OwnerAccountState string

const (
	// OwnerAccountStateGoodStanding is the normal, postable state.
	OwnerAccountStateGoodStanding OwnerAccountState = "good_standing"
	// OwnerAccountStatePendingPayout — balance accumulated, awaiting a payout wave.
	OwnerAccountStatePendingPayout OwnerAccountState = "pending_payout"
	// OwnerAccountStatePayoutProcessing — a payout wave is in progress.
	OwnerAccountStatePayoutProcessing OwnerAccountState = "payout_processing"
	// OwnerAccountStateOverpaid — the owner was paid more than earned (negative balance).
	OwnerAccountStateOverpaid OwnerAccountState = "overpaid"
	// OwnerAccountStateFrozen — no new postings accepted (e.g. a dormant owner,
	// all engagements paused, or an administrative hold). Distinct from closed:
	// the relationship is intact, posting is temporarily blocked.
	OwnerAccountStateFrozen OwnerAccountState = "frozen"
	// OwnerAccountStateClosed — the account is wound down; no further postings.
	OwnerAccountStateClosed OwnerAccountState = "closed"
)

// Validate reports whether the account state is a known value.
func (s OwnerAccountState) Validate() error {
	switch s {
	case OwnerAccountStateGoodStanding,
		OwnerAccountStatePendingPayout,
		OwnerAccountStatePayoutProcessing,
		OwnerAccountStateOverpaid,
		OwnerAccountStateFrozen,
		OwnerAccountStateClosed:
		return nil
	default:
		return sharedDomain.NewDomainError("invalid_account_state",
			fmt.Sprintf("unknown owner account state: %q", string(s)))
	}
}

// AcceptsPostings reports whether new ledger postings are allowed. Frozen and
// closed accounts reject new postings; all other states accept them.
func (s OwnerAccountState) AcceptsPostings() bool {
	return s != OwnerAccountStateFrozen && s != OwnerAccountStateClosed
}

// AccountStateFromLegacyStatus maps a legacy OwnerAccountStatus to the new
// accounting axis — the same mapping the migration backfill used, so code paths
// that still carry the legacy status can derive account_state consistently.
func AccountStateFromLegacyStatus(status OwnerAccountStatus) OwnerAccountState {
	switch status {
	case OwnerAccountStatusActive:
		return OwnerAccountStateGoodStanding
	case OwnerAccountStatusPendingPayout:
		return OwnerAccountStatePendingPayout
	case OwnerAccountStatusPayoutProcessing:
		return OwnerAccountStatePayoutProcessing
	case OwnerAccountStatusOverpaid:
		return OwnerAccountStateOverpaid
	case OwnerAccountStatusSuspended:
		return OwnerAccountStateFrozen
	case OwnerAccountStatusClosed:
		return OwnerAccountStateClosed
	default:
		return OwnerAccountStateGoodStanding
	}
}
