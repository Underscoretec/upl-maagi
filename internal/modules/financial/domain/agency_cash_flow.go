package domain

// AgencyCashFlowLine is one category of money moving into or out of the agency's
// trust cash over a period. Amount is always positive: the line's side (in or out)
// says which way it moved.
type AgencyCashFlowLine struct {
	Category string
	Amount   int64
}

// AgencyCashFlow is the movement of the agency's trust cash (the cash bucket) over
// a period: OpeningCash + sum(MoneyIn) - sum(MoneyOut) = ClosingCash. Amounts are
// minor units in the cash bucket's currency.
type AgencyCashFlow struct {
	OpeningCash int64
	MoneyIn     []AgencyCashFlowLine
	MoneyOut    []AgencyCashFlowLine
	ClosingCash int64
}

// AgencyTrustTotals are the figures, beyond the bucket balances, needed to explain
// the trust cash the agency holds: what came in and went out to date, the owners'
// balances, and the owner opening balances carried over from a prior system.
type AgencyTrustTotals struct {
	// Collected is all money received into trust cash to date.
	Collected int64
	// PaidToOwners is the owner payouts to date (positive).
	PaidToOwners int64
	// OtherPaidOut is every other payment out of trust cash to date (positive).
	OtherPaidOut int64
	// OwnersInCredit is the sum of the owner balances above zero: what the agency
	// owes owners.
	OwnersInCredit int64
	// OwnersOwing is the sum of the owner balances below zero (zero or negative):
	// owners paid more than was collected for them.
	OwnersOwing int64
	// OwnerOpeningBalances is the opening balances owed to owners from before the
	// import. They are part of the owners' balances but no cash came in for them.
	OwnerOpeningBalances int64
}
