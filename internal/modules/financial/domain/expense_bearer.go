package domain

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
