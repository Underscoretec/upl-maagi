package domain

import (
	"context"

	sharedDomain "maagi/internal/shared/domain"
)

// ExpenseBearerType identifies which party bears the cost of an expense.
type ExpenseBearerType string

const (
	// ExpenseBearerOwner means the property owner bears the expense.
	// Ledger effect: debit OwnerAccount.
	ExpenseBearerOwner ExpenseBearerType = "owner"

	// ExpenseBearerRenter means the renter bears the expense (e.g. damages).
	// Ledger effect: debit RenterAccount.
	ExpenseBearerRenter ExpenseBearerType = "renter"

	// ExpenseBearerAgency means the agency bears the expense (operating costs).
	// Ledger effect: debit AgencyAccount.
	ExpenseBearerAgency ExpenseBearerType = "agency"

	// ExpenseBearerPassthrough means the agency paid upfront and will bill back the owner.
	// Two-step: agency cash-out first, then reclassify to owner on reimbursement.
	ExpenseBearerPassthrough ExpenseBearerType = "passthrough"
)

var validExpenseBearerTypes = map[ExpenseBearerType]struct{}{
	ExpenseBearerOwner:       {},
	ExpenseBearerRenter:      {},
	ExpenseBearerAgency:      {},
	ExpenseBearerPassthrough: {},
}

// IsValid returns true if b is a known ExpenseBearerType value.
func (b ExpenseBearerType) IsValid() bool {
	_, ok := validExpenseBearerTypes[b]
	return ok
}

type expenseBearerScopeKey struct{}

type expenseBearerScope struct {
	bearerType ExpenseBearerType
	bearerID   *sharedDomain.ID
}

// WithExpenseBearerScope returns a context that narrows the expense statistics reads to the expenses one
// bearer carries (bearerType, and bearerID when given). Without it the statistics cover every expense of
// the tenant. An empty bearerType and a nil bearerID leave the context unchanged.
func WithExpenseBearerScope(ctx context.Context, bearerType ExpenseBearerType, bearerID *sharedDomain.ID) context.Context {
	if bearerType == "" && bearerID == nil {
		return ctx
	}
	return context.WithValue(ctx, expenseBearerScopeKey{}, expenseBearerScope{bearerType: bearerType, bearerID: bearerID})
}

// ExpenseBearerScopeFromContext returns the bearer scope set by WithExpenseBearerScope: an empty type and a
// nil id when there is none.
func ExpenseBearerScopeFromContext(ctx context.Context) (ExpenseBearerType, *sharedDomain.ID) {
	s, _ := ctx.Value(expenseBearerScopeKey{}).(expenseBearerScope)
	return s.bearerType, s.bearerID
}
