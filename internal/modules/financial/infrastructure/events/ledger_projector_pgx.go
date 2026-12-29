package events

// ledger_projector_pgx.go — ADDITIVE, pgx-tx-native equivalent of the
// LedgerProjector's inline projection path (ProjectInline). It exists so the
// double-entry posting the projector performs — insert every ledger entry AND
// update each affected account balance — can run on the caller's single
// pgx.Tx instead of a GORM transaction.
//
// Why this matters (the whole point of this file): ProjectInline's account
// path reads each balance with SELECT ... FOR UPDATE and writes it back on the
// SAME GORM tx. When two concurrent projector workers touch the same account,
// the row lock serializes them so neither loses an update. ProjectInlineOnTx
// preserves that invariant on a pgx.Tx:
//
//   - the FOR-UPDATE account read (fetchAccountBalanceOnTx) and the balance
//     write (persistAccountBalancesOnTx) run on the SAME passed-in pgx.Tx →
//     concurrent workers serialize on the same connection, no lost-update, no
//     cross-connection deadlock;
//   - persistAccountBalancesOnTx UPDATEs accounts in the SAME globally-sorted
//     order (account_type asc, then account_id asc) as persistAccountBalances,
//     so two workers never lock account A→B vs B→A (the KCRA deadlock fix);
//   - renter persistence calls CheckArrearsStatus() after UpdateBalance and
//     before the write, exactly as the GORM path does;
//   - ledger inserts go through LedgerRepository.PostEntriesOnTx, whose per-entry
//     SAVEPOINT skips the idempotent (transaction_id, leg_index) unique-violation
//     without poisoning the caller's tx.
//
// Nothing here is wired to flip a caller: ProjectInline stays the live path.
// ProjectInlineOnTx is invoked only once the pgx tx-writer ports are set via
// WithPgxTxWriters and a future bundle flips a caller onto it.

import (
	"context"
	"fmt"
	"sort"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	financialDomain "maagi/internal/modules/financial/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// ---------------------------------------------------------------------------
// Narrow tx-writer ports
// ---------------------------------------------------------------------------
//
// Declared in the events package (not domain) to avoid an import cycle and to
// capture EXACTLY the *OnTx methods this path calls — nothing wider. The
// concrete repositories.{Ledger,Owner,Renter,Agency}AccountRepository types
// satisfy these structurally; bootstrap type-asserts to them.

// ledgerTxWriter is the ledger insert primitive on a pgx tx.
type ledgerTxWriter interface {
	PostEntriesOnTx(ctx context.Context, tx pgx.Tx, entries []*financialDomain.LedgerEntry) error
	// LedgerEntriesExistForTransactionOnTx reports whether this transaction was
	// already projected — the projector short-circuits before re-applying
	// balances (the per-leg unique index dedups legs but not balance deltas).
	LedgerEntriesExistForTransactionOnTx(ctx context.Context, tx pgx.Tx, transactionID, tenantID domain.ID) (bool, error)
}

// ownerAccountTxWriter is the owner-account lock+write pair on a pgx tx.
type ownerAccountTxWriter interface {
	GetByIDForUpdateOnTx(ctx context.Context, tx pgx.Tx, id, tenantID domain.ID) (*financialDomain.OwnerAccount, error)
	UpdateOnTx(ctx context.Context, tx pgx.Tx, a *financialDomain.OwnerAccount) error
}

// renterAccountTxWriter is the renter-account lock+write pair on a pgx tx.
// UpdateOnTx does NOT run CheckArrearsStatus — the projector calls it itself
// before the write, mirroring persistAccountBalances.
type renterAccountTxWriter interface {
	GetByIDForUpdateOnTx(ctx context.Context, tx pgx.Tx, id, tenantID domain.ID) (*financialDomain.RenterAccount, error)
	UpdateOnTx(ctx context.Context, tx pgx.Tx, a *financialDomain.RenterAccount) error
}

// agencyAccountTxWriter is the agency-account lock+write pair on a pgx tx.
type agencyAccountTxWriter interface {
	GetByIDForUpdateOnTx(ctx context.Context, tx pgx.Tx, id, tenantID domain.ID) (*financialDomain.AgencyAccount, error)
	UpdateOnTx(ctx context.Context, tx pgx.Tx, a *financialDomain.AgencyAccount) error
}

// vendorAccountTxWriter is the vendor-account lock+write pair on a pgx tx
// (Phase 3 #2 — vendor_payment leg resolution). Nil-safe: when unwired the
// vendor-leg balance update is skipped.
type vendorAccountTxWriter interface {
	GetByIDForUpdateOnTx(ctx context.Context, tx pgx.Tx, id, tenantID domain.ID) (*financialDomain.VendorAccount, error)
	UpdateOnTx(ctx context.Context, tx pgx.Tx, a *financialDomain.VendorAccount) error
}

// WithPgxTxWriters wires the pgx tx-writer ports used by ProjectInlineOnTx.
// Call this in bootstrap after the account + ledger repositories are
// constructed. When not called (any port nil), ProjectInlineOnTx degrades:
// entries are inserted with whatever account IDs resolution produced and
// balance updates are skipped. Returns the receiver for chaining.
func (p *LedgerProjector) WithPgxTxWriters(
	ledger ledgerTxWriter,
	owner ownerAccountTxWriter,
	renter renterAccountTxWriter,
	agency agencyAccountTxWriter,
	vendor vendorAccountTxWriter,
) *LedgerProjector {
	p.ledgerTx = ledger
	p.ownerAcctTx = owner
	p.renterAcctTx = renter
	p.vendorAcctTx = vendor
	p.agencyAcctTx = agency
	return p
}

// WithPilotPool wires the dedicated, RLS-fenced pgx pool the async Handle path
// uses to open a tenant-scoped pgx transaction (database.RunInTenantTx) and run
// insertEntriesOnTx on it. Call this in bootstrap; the async projector is the
// sole writer for transaction.created and has no GORM fallback once flipped, so
// bootstrap must fail loud when the pool is nil rather than degrade. Returns the
// receiver for chaining.
func (p *LedgerProjector) WithPilotPool(pool *pgxpool.Pool) *LedgerProjector {
	p.pilotPool = pool
	return p
}

// ProjectInlineOnTx is the pgx-tx-native twin of ProjectInline: it derives
// ledger entries from a Transaction and inserts them — plus updates each
// affected account balance — within the caller's existing pgx transaction. The
// caller owns the commit.
//
// Mirrors ProjectInline's pipeline step-for-step; the only differences are the
// transaction handle (pgx.Tx instead of *gorm.DB) and that inserts + account
// writes go through the pgx tx-writer ports.
func (p *LedgerProjector) ProjectInlineOnTx(ctx context.Context, tx pgx.Tx, transaction *financialDomain.Transaction) error {
	payload := buildPayloadFromTransaction(transaction)
	// enrich owner-bearer expense metadata with approval status before projection
	// (identical to ProjectInline).
	if payload.Metadata == nil {
		payload.Metadata = make(map[string]interface{})
	}
	p.enrichOwnerExpenseMetadata(ctx, payload, payload.Metadata)
	entries := p.deriveLedgerEntries(payload)
	if len(entries) == 0 {
		return nil
	}
	return p.insertEntriesOnTx(ctx, tx, payload, entries)
}

// ProjectInlineCtx is the driver-free (ctx-only) entry point used by the pgx
// cluster application services: it resolves the caller's open pgx transaction
// from the context (stashed by persistence.TxManager.WithinTenantTx /
// RunInTenantTx) and delegates to ProjectInlineOnTx, so a driver-free service
// can project ledger entries inside its unit-of-work without naming pgx.Tx.
//
// It MUST be called within a WithinTenantTx block; calling it with no tx in
// context is a programming error and returns an error rather than opening a
// fresh, non-atomic transaction.
func (p *LedgerProjector) ProjectInlineCtx(ctx context.Context, transaction *financialDomain.Transaction) error {
	tx := database.PgxTxFromContext(ctx)
	if tx == nil {
		return fmt.Errorf("ledger_projector: no tx in context (call within WithinTenantTx)")
	}
	return p.ProjectInlineOnTx(ctx, tx, transaction)
}

// insertEntriesOnTx is the pgx-tx-native twin of insertEntries. Pipeline order
// matches exactly: resolve account IDs, compute+apply balances (before the
// insert so each entry's running Balance is stamped), insert entries, then
// persist the account balances — all on the caller's single tx.
func (p *LedgerProjector) insertEntriesOnTx(ctx context.Context, tx pgx.Tx, t financialDomain.TransactionCreatedEvent, entries []*financialDomain.LedgerEntry) error {
	if p.ledgerTx == nil {
		// A wiring bug, not a degrade case: without the ledger port there is no
		// pgx insert primitive to call at all.
		return fmt.Errorf("ledger_projector: pgx ledger tx-writer not wired; call WithPgxTxWriters before using the pgx projection path")
	}

	// Transaction-level idempotency guard: if this transaction was already
	// projected — inline (ProjectInlineOnTx) and then delivered async, or an
	// async redelivery — short-circuit BEFORE computing/applying balances. The
	// per-leg unique index makes PostEntriesOnTx skip the duplicate legs, but
	// computeAndApplyBalancesOnTx/persistAccountBalancesOnTx are NOT skip-aware,
	// so a resolving category (owner_period_payout) would otherwise move the
	// owner/agency balances a second time. See the double-apply regression test.
	alreadyProjected, err := p.ledgerTx.LedgerEntriesExistForTransactionOnTx(ctx, tx, t.TransactionID, t.TenantID)
	if err != nil {
		return fmt.Errorf("ledger_projector: check transaction already projected: %w", err)
	}
	if alreadyProjected {
		return nil
	}

	// Stamp real account IDs on entries when the category/metadata allows it.
	// TEMPORARY BRIDGE: resolution still reads through the GORM identity repos
	// (ownerAccountRepo / renterAccountRepo / agencyAccountRepo) via the shared
	// resolveAccountIDs. Those are IDENTITY-only reads (GetByOwnerID /
	// GetByTenantID / metadata parsing), not balance mutations, so they do not
	// break the single-tx deadlock guarantee of the write path. Moving
	// resolution onto the pgx tx is deferred to a later bundle.
	resolved := p.resolveAccountIDs(ctx, t, entries)

	// Balances can only be computed/applied on the tx when all three pgx account
	// tx-writers are wired. If any is nil, degrade gracefully: still insert the
	// (resolved-or-placeholder) entries, skip balance updates — the same end
	// state as insertEntries when account repos aren't wired.
	pgxAccountsWired := p.ownerAcctTx != nil && p.renterAcctTx != nil && p.agencyAcctTx != nil

	var balancesApplied bool
	if resolved && pgxAccountsWired {
		var err error
		balancesApplied, err = p.computeAndApplyBalancesOnTx(ctx, tx, entries)
		if err != nil {
			return err
		}
	}

	// Renter charge/payment legs: the posting service is the sole authority for
	// the renter balance and moves it AFTER projecting, so the projector does not
	// apply balances here. Stamp the running balance the entry will leave the
	// account at, so it is not stored as 0.
	if p.renterAcctTx != nil && (t.Category == financialDomain.CategoryRenterCharge || t.Category == financialDomain.CategoryRenterPayment) {
		if err := p.stampRenterRunningBalanceOnTx(ctx, tx, t.TenantID, entries); err != nil {
			return err
		}
	}

	// Insert all entries on the caller's tx. PostEntriesOnTx wraps each insert
	// in a SAVEPOINT and treats the (transaction_id, leg_index) unique-violation
	// as an idempotent no-op — the pgx equivalent of insertEntries'
	// isUniqueConstraintViolation skip.
	if err := p.ledgerTx.PostEntriesOnTx(ctx, tx, entries); err != nil {
		return fmt.Errorf("ledger_projector: post ledger entries on tx: %w", err)
	}

	if balancesApplied {
		if err := p.persistAccountBalancesOnTx(ctx, tx, entries); err != nil {
			return err
		}
	}
	return nil
}

// computeAndApplyBalancesOnTx is the pgx-tx-native twin of
// computeAndApplyBalances: at most one FOR-UPDATE fetch per (account_type,
// account_id) within this projection, cumulative-delta application in entry
// order, and each entry's Balance stamped with the post-write running balance.
// Currency = entry.Amount.Currency when non-empty, else the fetched account
// currency — identical to the GORM path.
func (p *LedgerProjector) computeAndApplyBalancesOnTx(ctx context.Context, tx pgx.Tx, entries []*financialDomain.LedgerEntry) (bool, error) {
	if p.ownerAcctTx == nil || p.renterAcctTx == nil || p.agencyAcctTx == nil {
		return false, nil
	}
	if len(entries) == 0 {
		return false, nil
	}
	tenantID := entries[0].TenantID

	// Cache: at most one fetch per (account_type, account_id) within this projection.
	balances := make(map[accountKey]int64)
	currencies := make(map[accountKey]string)

	for _, entry := range entries {
		key := accountKey{accountType: entry.AccountType, accountID: entry.AccountID.String()}
		if _, ok := balances[key]; !ok {
			currentMinor, currency, err := p.fetchAccountBalanceOnTx(ctx, tx, key, tenantID)
			if err != nil {
				return false, err
			}
			balances[key] = currentMinor
			if entry.Amount.Currency != "" {
				currencies[key] = entry.Amount.Currency
			} else {
				currencies[key] = currency
			}
		}

		balances[key] += balanceDelta(entry)
		entry.Balance = domain.NewMoneyFromMinorUnits(balances[key], currencies[key])
	}
	return true, nil
}

// stampRenterRunningBalanceOnTx sets each renter entry's Balance to the
// account's current balance plus the entry's effect, in entry order. It only
// stamps the entry: the account balance itself is moved by the posting service.
func (p *LedgerProjector) stampRenterRunningBalanceOnTx(ctx context.Context, tx pgx.Tx, tenantID domain.ID, entries []*financialDomain.LedgerEntry) error {
	balances := make(map[accountKey]int64)
	currencies := make(map[accountKey]string)
	for _, entry := range entries {
		if entry.AccountType != financialDomain.AccountTypeRenter {
			continue
		}
		key := accountKey{accountType: entry.AccountType, accountID: entry.AccountID.String()}
		if _, ok := balances[key]; !ok {
			current, currency, err := p.fetchAccountBalanceOnTx(ctx, tx, key, tenantID)
			if err != nil {
				return err
			}
			balances[key] = current
			currencies[key] = currency
			if entry.Amount.Currency != "" {
				currencies[key] = entry.Amount.Currency
			}
		}
		balances[key] += balanceDelta(entry)
		entry.Balance = domain.NewMoneyFromMinorUnits(balances[key], currencies[key])
	}
	return nil
}

// fetchAccountBalanceOnTx is the pgx-tx-native twin of fetchAccountBalance: it
// dispatches on AccountType to the matching account tx-writer's
// GetByIDForUpdateOnTx, acquiring a SELECT ... FOR UPDATE row lock on the
// caller's tx. The lock releases on the caller's commit/rollback. This is the
// serialization point that prevents the lost-update race documented on
// fetchAccountBalance.
func (p *LedgerProjector) fetchAccountBalanceOnTx(ctx context.Context, tx pgx.Tx, key accountKey, tenantID domain.ID) (int64, string, error) {
	accountID, err := domain.ParseID(key.accountID)
	if err != nil {
		return 0, "", fmt.Errorf("ledger_projector: invalid account_id %q: %w", key.accountID, err)
	}
	switch key.accountType {
	case financialDomain.AccountTypeOwner:
		a, err := p.ownerAcctTx.GetByIDForUpdateOnTx(ctx, tx, accountID, tenantID)
		if err != nil {
			return 0, "", fmt.Errorf("ledger_projector: fetch owner account %s: %w", accountID.String(), err)
		}
		return a.Balance.Amount, a.Balance.Currency, nil
	case financialDomain.AccountTypeRenter:
		a, err := p.renterAcctTx.GetByIDForUpdateOnTx(ctx, tx, accountID, tenantID)
		if err != nil {
			return 0, "", fmt.Errorf("ledger_projector: fetch renter account %s: %w", accountID.String(), err)
		}
		return a.Balance.Amount, a.Balance.Currency, nil
	case financialDomain.AccountTypeAgency:
		a, err := p.agencyAcctTx.GetByIDForUpdateOnTx(ctx, tx, accountID, tenantID)
		if err != nil {
			return 0, "", fmt.Errorf("ledger_projector: fetch agency account %s: %w", accountID.String(), err)
		}
		return a.Balance.Amount, a.Balance.Currency, nil
	case financialDomain.AccountTypeVendor:
		a, err := p.vendorAcctTx.GetByIDForUpdateOnTx(ctx, tx, accountID, tenantID)
		if err != nil {
			return 0, "", fmt.Errorf("ledger_projector: fetch vendor account %s: %w", accountID.String(), err)
		}
		return a.Balance.Amount, a.Balance.Currency, nil
	}
	return 0, "", fmt.Errorf("ledger_projector: unknown account_type %q", key.accountType)
}

// persistAccountBalancesOnTx is the pgx-tx-native twin of
// persistAccountBalances. It writes the final running balance (from the last
// entry on each account) back to the account row, on the caller's tx, in the
// SAME globally-sorted key order (account_type asc, then account_id asc) — the
// deadlock-avoidance order concurrent workers must all agree on. Renter rows
// run CheckArrearsStatus() after UpdateBalance and before the write, exactly as
// the GORM path does.
func (p *LedgerProjector) persistAccountBalancesOnTx(ctx context.Context, tx pgx.Tx, entries []*financialDomain.LedgerEntry) error {
	if len(entries) == 0 {
		return nil
	}
	tenantID := entries[0].TenantID

	// Track the LAST entry per (account_type, account_id) — that entry's Balance
	// field is the final running balance to persist.
	finalBalances := make(map[accountKey]domain.Money)
	for _, entry := range entries {
		key := accountKey{accountType: entry.AccountType, accountID: entry.AccountID.String()}
		finalBalances[key] = entry.Balance
	}

	// Sort keys so every concurrent projector worker UPDATEs accounts in the
	// same global order — account_type asc, then account_id asc. Identical to
	// persistAccountBalances; without it two workers can lock A→B vs B→A and
	// Postgres surfaces a deadlock.
	keys := make([]accountKey, 0, len(finalBalances))
	for k := range finalBalances {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].accountType != keys[j].accountType {
			return string(keys[i].accountType) < string(keys[j].accountType)
		}
		return keys[i].accountID < keys[j].accountID
	})

	for _, key := range keys {
		newBalance := finalBalances[key]
		accountID, err := domain.ParseID(key.accountID)
		if err != nil {
			return fmt.Errorf("ledger_projector: invalid account_id %q: %w", key.accountID, err)
		}
		switch key.accountType {
		case financialDomain.AccountTypeOwner:
			a, err := p.ownerAcctTx.GetByIDForUpdateOnTx(ctx, tx, accountID, tenantID)
			if err != nil {
				return fmt.Errorf("ledger_projector: re-fetch owner account %s for update: %w", accountID.String(), err)
			}
			a.UpdateBalance(newBalance)
			if err := p.ownerAcctTx.UpdateOnTx(ctx, tx, a); err != nil {
				return fmt.Errorf("ledger_projector: update owner account %s balance: %w", accountID.String(), err)
			}
		case financialDomain.AccountTypeRenter:
			a, err := p.renterAcctTx.GetByIDForUpdateOnTx(ctx, tx, accountID, tenantID)
			if err != nil {
				return fmt.Errorf("ledger_projector: re-fetch renter account %s for update: %w", accountID.String(), err)
			}
			a.UpdateBalance(newBalance)
			if err := a.CheckArrearsStatus(); err != nil {
				return fmt.Errorf("ledger_projector: arrears check for renter account %s: %w", accountID.String(), err)
			}
			if err := p.renterAcctTx.UpdateOnTx(ctx, tx, a); err != nil {
				return fmt.Errorf("ledger_projector: update renter account %s balance: %w", accountID.String(), err)
			}
		case financialDomain.AccountTypeAgency:
			a, err := p.agencyAcctTx.GetByIDForUpdateOnTx(ctx, tx, accountID, tenantID)
			if err != nil {
				return fmt.Errorf("ledger_projector: re-fetch agency account %s for update: %w", accountID.String(), err)
			}
			a.UpdateBalance(newBalance)
			if err := p.agencyAcctTx.UpdateOnTx(ctx, tx, a); err != nil {
				return fmt.Errorf("ledger_projector: update agency account %s balance: %w", accountID.String(), err)
			}
		case financialDomain.AccountTypeVendor:
			a, err := p.vendorAcctTx.GetByIDForUpdateOnTx(ctx, tx, accountID, tenantID)
			if err != nil {
				return fmt.Errorf("ledger_projector: re-fetch vendor account %s for update: %w", accountID.String(), err)
			}
			a.Balance = newBalance // VendorAccount has no UpdateBalance; Balance is the materialised field
			if err := p.vendorAcctTx.UpdateOnTx(ctx, tx, a); err != nil {
				return fmt.Errorf("ledger_projector: update vendor account %s balance: %w", accountID.String(), err)
			}
		}
	}
	return nil
}
