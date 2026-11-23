package services

// OwnerBalanceReconciliationService is the ONE-TIME, OPERATOR-INVOKED
// remediation for the KCRA production defect fixed in
// applyRentCollectionSplit (ledger_service_rent.go): before the fix,
// financial.owner_accounts.balance was maintained incrementally
// (ownerAccount.Balance.Add(...)) from a read (OwnerAccountRepository.GetByID)
// that always opened its own fresh database.RunInTenantTx transaction,
// regardless of any ambient transaction already open on ctx. During a bulk
// invoice-first rent-collection import — which holds one whole-job
// transaction open across many PostRentCollectionSplit calls for the same
// owner — every rent_income leg's read therefore missed the prior leg's
// not-yet-committed write, and each leg OVERWROTE the account's balance
// instead of accumulating. The result: owner_accounts.balance tracked only
// the LAST rent_income leg ever posted for that owner, drifting arbitrarily
// far from the ledger's true total.
//
// This service does NOT touch financial.ledger_entries (which was always
// correct — every leg was posted, just never summed correctly into the
// cache). It recomputes each owner account's balance as
// Σ(financial.ledger_entries WHERE account_type='owner' AND
// account_id=<account>) — exactly what RecomputeOwnerBalanceFromLedger does,
// and what applyRentCollectionSplit now persists on every new posting — and
// overwrites owner_accounts.balance with that sum.
//
// NOT run automatically on startup. An operator invokes it explicitly — see
// AdminHandler.ReconcileOwnerBalances (POST
// /api/v1/outbox/reconcile-owner-balances?tenant_id=<uuid>), platform-admin
// only, mirroring the existing P5 ledger-rebuild admin endpoint.
//
// IDEMPOTENT: re-running it after it has already converged a tenant's
// accounts is a no-op (recompute reads the same ledger rows and yields the
// same sum), so it is safe to retry after a partial failure or to run
// periodically as a health check.
import (
	"context"
	"fmt"

	financialDomain "maagi/internal/modules/financial/domain"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
)

// OwnerBalanceReconciliationService recomputes and persists
// financial.owner_accounts.balance from financial.ledger_entries, account by
// account, for every owner account in a tenant.
type OwnerBalanceReconciliationService struct {
	ownerAccountRepo financialDomain.OwnerAccountRepository
	ownerAcctPgx     OwnerAccountPgxWriter
	ledgerPgx        LedgerPgxWriter
	tx               persistence.TxManager
	logger           sharedDomain.Logger
}

// NewOwnerBalanceReconciliationService wires the read-only account lister
// (ownerAccountRepo.FindAll, used only to enumerate accounts — a stale list is
// harmless since each account is still re-read with a lock before being
// adjusted) plus the balance-authority ports (ownerAcctPgx / ledgerPgx) and
// the unit-of-work boundary (tx). All five arguments are mandatory —
// ReconcileForTenant fails loud if tx/ownerAcctPgx/ledgerPgx is nil, exactly
// like LedgerRebuildService's wiring contract.
func NewOwnerBalanceReconciliationService(
	ownerAccountRepo financialDomain.OwnerAccountRepository,
	ownerAcctPgx OwnerAccountPgxWriter,
	ledgerPgx LedgerPgxWriter,
	tx persistence.TxManager,
	logger sharedDomain.Logger,
) *OwnerBalanceReconciliationService {
	return &OwnerBalanceReconciliationService{
		ownerAccountRepo: ownerAccountRepo,
		ownerAcctPgx:     ownerAcctPgx,
		ledgerPgx:        ledgerPgx,
		tx:               tx,
		logger:           logger,
	}
}

// OwnerBalanceAdjustment records one owner account's before/after balance —
// only accounts whose cached balance did NOT already match the ledger are
// included in OwnerBalanceReconciliationReport.Adjustments, so an
// already-healthy tenant reports an empty list.
type OwnerBalanceAdjustment struct {
	OwnerAccountID     sharedDomain.ID `json:"owner_account_id"`
	OwnerID            sharedDomain.ID `json:"owner_id"`
	BeforeBalanceMinor int64           `json:"before_balance_minor"`
	AfterBalanceMinor  int64           `json:"after_balance_minor"`
	Currency           string          `json:"currency"`
}

// OwnerBalanceReconciliationReport summarizes one ReconcileForTenant run.
type OwnerBalanceReconciliationReport struct {
	TenantID        sharedDomain.ID          `json:"tenant_id"`
	AccountsScanned int                      `json:"accounts_scanned"`
	AccountsFixed   int                      `json:"accounts_fixed"`
	Adjustments     []OwnerBalanceAdjustment `json:"adjustments,omitempty"`
}

// reconcilePageSize bounds each FindAll page — large tenants are paginated so
// the account list itself never requires an unbounded read.
const reconcilePageSize = 200

// ReconcileForTenant recomputes and persists the balance of every owner
// account in tenantID from the ledger. Each account is adjusted in its OWN
// WithinTenantTx unit-of-work (row-locked via ownerAcctPgx.GetByIDForUpdate,
// recomputed via ledgerPgx.RecomputeOwnerBalanceFromLedger, written via
// ownerAcctPgx.UpdateCtx only when it actually changed) — so a failure on one
// account never aborts the accounts already fixed, and the whole run can be
// safely re-invoked to pick up where it left off.
func (s *OwnerBalanceReconciliationService) ReconcileForTenant(ctx context.Context, tenantID sharedDomain.ID) (*OwnerBalanceReconciliationReport, error) {
	if s.tx == nil || s.ownerAcctPgx == nil || s.ledgerPgx == nil || s.ownerAccountRepo == nil {
		return nil, fmt.Errorf("OwnerBalanceReconciliationService.ReconcileForTenant: not fully wired (tx/ownerAccountRepo/ownerAcctPgx/ledgerPgx)")
	}

	report := &OwnerBalanceReconciliationReport{TenantID: tenantID}

	offset := 0
	for {
		accounts, total, err := s.ownerAccountRepo.FindAll(ctx, tenantID, reconcilePageSize, offset)
		if err != nil {
			return report, fmt.Errorf("list owner accounts (offset %d): %w", offset, err)
		}
		if len(accounts) == 0 {
			break
		}

		for _, acct := range accounts {
			report.AccountsScanned++
			accountID := acct.GetID()
			ownerID := acct.OwnerID
			beforeBalance := acct.Balance.Amount
			beforeCurrency := acct.Balance.Currency

			var after sharedDomain.Money
			var changed bool
			txErr := s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
				live, getErr := s.ownerAcctPgx.GetByIDForUpdate(txCtx, accountID, tenantID)
				if getErr != nil {
					return fmt.Errorf("get owner account %s for update: %w", accountID.String(), getErr)
				}
				recomputed, recErr := s.ledgerPgx.RecomputeOwnerBalanceFromLedger(txCtx, accountID, tenantID)
				if recErr != nil {
					return fmt.Errorf("recompute owner balance for %s: %w", accountID.String(), recErr)
				}
				after = recomputed
				if live.Balance.Amount == recomputed.Amount && live.Balance.Currency == recomputed.Currency {
					changed = false
					return nil
				}
				changed = true
				live.UpdateBalance(recomputed)
				if updErr := s.ownerAcctPgx.UpdateCtx(txCtx, live); updErr != nil {
					return fmt.Errorf("persist reconciled balance for owner account %s: %w", accountID.String(), updErr)
				}
				return nil
			})
			if txErr != nil {
				return report, fmt.Errorf("reconcile owner account %s (owner %s): %w", accountID.String(), ownerID.String(), txErr)
			}

			if changed {
				report.AccountsFixed++
				report.Adjustments = append(report.Adjustments, OwnerBalanceAdjustment{
					OwnerAccountID:     accountID,
					OwnerID:            ownerID,
					BeforeBalanceMinor: beforeBalance,
					AfterBalanceMinor:  after.Amount,
					Currency:           after.Currency,
				})
				if s.logger != nil {
					s.logger.Info("owner balance reconciled",
						sharedDomain.Field{Key: "owner_account_id", Value: accountID.String()},
						sharedDomain.Field{Key: "owner_id", Value: ownerID.String()},
						sharedDomain.Field{Key: "before_balance_minor", Value: beforeBalance},
						sharedDomain.Field{Key: "before_currency", Value: beforeCurrency},
						sharedDomain.Field{Key: "after_balance_minor", Value: after.Amount},
						sharedDomain.Field{Key: "after_currency", Value: after.Currency},
					)
				}
			}
		}

		offset += len(accounts)
		if int64(offset) >= total {
			break
		}
	}

	if s.logger != nil {
		s.logger.Info("owner balance reconciliation completed",
			sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
			sharedDomain.Field{Key: "accounts_scanned", Value: report.AccountsScanned},
			sharedDomain.Field{Key: "accounts_fixed", Value: report.AccountsFixed},
		)
	}
	return report, nil
}
