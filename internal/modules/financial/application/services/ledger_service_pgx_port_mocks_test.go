package services

// ledger_service_pgx_port_mocks_test.go — ctx-only port twins for the account/
// ledger mocks used by LedgerService unit tests. After LedgerService moved onto
// the ctx-only write ports (GetByIDForUpdate / UpdateCtx / GetOrCreateCtx /
// PostEntriesCtx), these delegating methods let the existing domain-repo mocks
// satisfy those ports — each simply forwards to the mock's domain method, so the
// tests observe the same recorded effect (the fakeTxManager runs the closure
// in-process, so "ctx-only" and "on the ambient tx" collapse to the same call).

import (
	"context"

	domain "maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// --- mockOwnerAccountRepo ---
func (m *mockOwnerAccountRepo) GetByIDForUpdate(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.OwnerAccount, error) {
	return m.GetByID(ctx, id, tenantID)
}
func (m *mockOwnerAccountRepo) UpdateCtx(ctx context.Context, a *domain.OwnerAccount) error {
	return m.Update(ctx, a)
}

// --- mockRenterAccountRepo ---
func (m *mockRenterAccountRepo) GetByIDForUpdate(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.RenterAccount, error) {
	return m.GetByID(ctx, id, tenantID)
}
func (m *mockRenterAccountRepo) UpdateCtx(ctx context.Context, a *domain.RenterAccount) error {
	return m.Update(ctx, a)
}

// --- mockAgencyAccountRepo ---
func (m *mockAgencyAccountRepo) GetByIDForUpdate(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.AgencyAccount, error) {
	return m.GetByID(ctx, id, tenantID)
}
func (m *mockAgencyAccountRepo) GetOrCreateCtx(ctx context.Context, tenantID, createdBy sharedDomain.ID, currency string) (*domain.AgencyAccount, error) {
	return m.GetOrCreate(ctx, tenantID, createdBy, currency)
}
func (m *mockAgencyAccountRepo) UpdateCtx(ctx context.Context, a *domain.AgencyAccount) error {
	return m.Update(ctx, a)
}

// --- mockVendorAccountRepo ---
func (m *mockVendorAccountRepo) GetByIDForUpdate(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.VendorAccount, error) {
	return m.GetByID(ctx, id, tenantID)
}
func (m *mockVendorAccountRepo) GetByVendorIDForUpdate(ctx context.Context, vendorID, tenantID sharedDomain.ID) (*domain.VendorAccount, error) {
	return m.GetByVendorID(ctx, vendorID, tenantID)
}
func (m *mockVendorAccountRepo) UpdateCtx(ctx context.Context, a *domain.VendorAccount) error {
	return m.Update(ctx, a)
}

// --- mockLedgerRepoForExpense ---
// GetEntriesByTransactionID already exists on the mock (satisfies the read side).
func (m *mockLedgerRepoForExpense) PostEntriesCtx(ctx context.Context, entries []*domain.LedgerEntry) error {
	return m.PostEntries(ctx, entries)
}

// RecomputeOwnerBalanceFromLedger mirrors the real
// SumOwnerLedgerBalance query: the unconditional sum of every posted leg for
// this owner account, over everything the mock has ever recorded in
// m.entries (across all PostEntry/PostEntries calls) — exactly what the real
// financial.ledger_entries table accumulates. This lets tests exercise the
// ledger-derived balance recompute without a real database.
func (m *mockLedgerRepoForExpense) RecomputeOwnerBalanceFromLedger(ctx context.Context, ownerAccountID, tenantID sharedDomain.ID) (sharedDomain.Money, error) {
	return sumLedgerEntriesForOwnerAccount(m.entries, ownerAccountID, tenantID)
}

// --- mockLedgerRepo (renter_account_settlement_test.go) ---
// GetEntriesByTransactionID already exists on the mock (satisfies the read side).
func (m *mockLedgerRepo) PostEntriesCtx(ctx context.Context, entries []*domain.LedgerEntry) error {
	return m.PostEntries(ctx, entries)
}

// RecomputeOwnerBalanceFromLedger mirrors the real SumOwnerLedgerBalance
// query — see mockLedgerRepoForExpense's twin above for the rationale.
func (m *mockLedgerRepo) RecomputeOwnerBalanceFromLedger(ctx context.Context, ownerAccountID, tenantID sharedDomain.ID) (sharedDomain.Money, error) {
	return sumLedgerEntriesForOwnerAccount(m.entries, ownerAccountID, tenantID)
}

// sumLedgerEntriesForOwnerAccount sums every entry's signed Amount where
// AccountType == owner, AccountID == ownerAccountID, and TenantID ==
// tenantID — the in-memory twin of the real SumOwnerLedgerBalance SQL query
// (COALESCE(SUM((amount->>'amount')::bigint),0) WHERE account_type='owner'
// AND account_id=$1 AND tenant_id=$2). Currency defaults to "XOF" when no
// entries match, mirroring the query's COALESCE/NULLIF-to-'XOF' default.
func sumLedgerEntriesForOwnerAccount(entries []*domain.LedgerEntry, ownerAccountID, tenantID sharedDomain.ID) (sharedDomain.Money, error) {
	var total int64
	currency := "XOF"
	for _, e := range entries {
		if e.AccountType != domain.AccountTypeOwner {
			continue
		}
		if e.AccountID != ownerAccountID {
			continue
		}
		if e.GetTenantID() != tenantID {
			continue
		}
		total += e.Amount.Amount
		if e.Amount.Currency != "" {
			currency = e.Amount.Currency
		}
	}
	return sharedDomain.NewMoneyFromMinorUnits(total, currency), nil
}
