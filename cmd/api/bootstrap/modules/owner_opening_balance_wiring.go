package modules

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	financialServices "maagi/internal/modules/financial/application/services"
	importServices "maagi/internal/modules/import/application/services"
	importProcessors "maagi/internal/modules/import/infrastructure/processors"
	legacyResolvers "maagi/internal/modules/import/infrastructure/resolvers"
	ownerServices "maagi/internal/modules/owner/application/services"
	"maagi/internal/shared/domain"
)

// newOwnerResolver builds the by-code/email owner lookup used by the owner-level import
// processors (disbursements + opening balances): UUID → email → owner_code. Shared helper so
// the fallback lives in one place. (legacy_owner_id resolves server-side, not here.)
func newOwnerResolver(ownerService *ownerServices.OwnerService) func(ctx context.Context, tenantID domain.ID, identifier string) (*domain.ID, error) {
	return func(ctx context.Context, tenantID domain.ID, identifier string) (*domain.ID, error) {
		if id, err := domain.ParseID(identifier); err == nil {
			return &id, nil
		}
		if owner, err := ownerService.GetOwnerByEmail(ctx, tenantID, identifier); err == nil && owner != nil {
			return &owner.ID, nil
		}
		if owner, err := ownerService.GetOwnerByCode(ctx, tenantID, identifier); err == nil && owner != nil {
			return &owner.ID, nil
		}
		return nil, fmt.Errorf("owner not found: %s", identifier)
	}
}

// registerOwnerOpeningBalanceProcessor builds the owner opening-balance import processor (A2 solde
// propriétaires → owner-account credit/debit via OwnerAccountService) and registers it. Kept here
// (not inline in import.go) for cohesion + the god-file size budget. resolveOwner is the shared
// by-code/email fallback (reused from the disbursement wiring); legacy_owner_id resolves server-side.
func registerOwnerOpeningBalanceProcessor(
	registry *importServices.ImportProcessorRegistry,
	logger domain.Logger,
	pool *pgxpool.Pool,
	ownerAccounts *financialServices.OwnerAccountService,
	resolveOwner func(ctx context.Context, tenantID domain.ID, identifier string) (*domain.ID, error),
) error {
	p := importProcessors.NewOwnerOpeningBalanceImportProcessor(
		ownerOpeningBalanceSeeder{ownerAccounts: ownerAccounts},
		resolveOwner,
	).WithLegacyResolver(legacyResolvers.NewPgxLegacyEntityResolver(pool))
	if err := registry.Register(p); err != nil {
		return fmt.Errorf("failed to register owner_opening_balances processor: %w", err)
	}
	logger.Info("✅ Registered OwnerOpeningBalance import processor (A2 pre-window owner balances via OwnerAccountService)")
	return nil
}

// owner_opening_balance_wiring.go — the bootstrap implementation of
// importProcessors.OwnerOpeningBalanceSeeder (CFG legacy-migration: owner_opening_balances).
// Posts a pre-window owner opening balance to the owner's financial account through
// OwnerAccountService (the sole owner_accounts.balance authority): credit=true (agency owes
// owner) increases the balance via PostCredit; credit=false (owner owes agency) decreases it
// via PostDebit. category="opening_balance", source_type="owner_opening_balance", with a
// deterministic source id. Idempotency relies on the re-import wipe (clear_tenant_data clears
// financial.owner_accounts + ledger_entries), matching the rest of the re-import.

type ownerOpeningBalanceSeeder struct {
	ownerAccounts *financialServices.OwnerAccountService
}

func (s ownerOpeningBalanceSeeder) SeedOwnerOpeningBalance(ctx context.Context, tenantID, by, ownerID domain.ID, amount domain.Money, credit bool, occurredAt time.Time, sourceRef string) error {
	if amount.Amount <= 0 {
		return nil
	}
	if s.ownerAccounts == nil {
		return fmt.Errorf("owner account service not wired")
	}
	acct, err := s.ownerAccounts.GetAccountByOwner(ctx, ownerID, tenantID)
	if err != nil {
		return fmt.Errorf("resolve owner account for %s: %w", ownerID, err)
	}
	if acct == nil || acct.Account == nil {
		return fmt.Errorf("owner %s has no financial account", ownerID)
	}
	srcID := deterministicOwnerOpeningBalanceID(tenantID, sourceRef)
	const (
		category = "opening_balance"
		srcType  = "owner_opening_balance"
		desc     = "Owner opening balance (pre-window)"
	)
	if credit {
		_, err = s.ownerAccounts.PostCredit(ctx, financialServices.PostCreditRequest{
			AccountID: acct.Account.ID, Amount: amount, Category: category,
			Description: desc, OccurredAt: occurredAt, SourceType: srcType, SourceID: &srcID,
		}, tenantID, by)
		return err
	}
	_, err = s.ownerAccounts.PostDebit(ctx, financialServices.PostDebitRequest{
		AccountID: acct.Account.ID, Amount: amount, Category: category,
		Description: desc, OccurredAt: occurredAt, SourceType: srcType, SourceID: &srcID,
	}, tenantID, by)
	return err
}

// deterministicOwnerOpeningBalanceID derives a stable source id from (tenant, ref) so the posted
// ledger entry is traceable + re-derivable (mirrors deterministicOpeningCreditID).
func deterministicOwnerOpeningBalanceID(tenantID domain.ID, ref string) domain.ID {
	ns := uuid.NewSHA1(uuid.Nil, []byte("maagi-owner-opening-balance"))
	u := uuid.NewSHA1(ns, []byte(tenantID.String()+"|"+ref))
	id, _ := domain.ParseID(u.String())
	return id
}
