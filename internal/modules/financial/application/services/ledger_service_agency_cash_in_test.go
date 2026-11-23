package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// Model B Phase 1b: PostAgencyCashIn credits the agency CASH account (kind=cash)
// — the counterpart to the owner-payout cash-OUT legs — and NEVER the commission
// account, so the commission/P&L balance stays clean.
func TestLedgerService_PostAgencyCashIn_CreditsCashAccount(t *testing.T) {
	db := setupLedgerServiceDB(t)
	renterRepo := newMockRenterAccountRepo()
	ownerRepo := newMockOwnerAccountRepo()
	ledgerRepo := newMockLedgerRepo()

	tenantID := sharedDomain.NewID()
	by := sharedDomain.NewID()
	agencyRepo := newMockAgencyAccountRepoWithCash(tenantID, by)

	svc := buildLedgerService(t, db, renterRepo, ownerRepo, ledgerRepo, nil)
	svc.agencyAcctPgx = agencyRepo
	svc.agencyAccountRepo = agencyRepo

	allocID := sharedDomain.NewID()
	err := svc.PostAgencyCashIn(context.Background(), PostAgencyCashInRequest{
		Amount:     sharedDomain.NewMoneyFromMinorUnits(500_000, "XOF"),
		Category:   "trust_cash_in",
		SourceType: "trust_cash_in",
		SourceID:   &allocID,
		OccurredAt: time.Now().UTC(),
	}, tenantID, by)
	require.NoError(t, err)

	require.Len(t, ledgerRepo.entries, 1, "exactly one cash-in leg")
	entry := ledgerRepo.entries[0]
	assert.Equal(t, domain.AccountTypeAgency, entry.AccountType)
	assert.Equal(t, domain.LedgerEntryTypeCredit, entry.EntryType)
	assert.Equal(t, int64(500_000), entry.Amount.Amount)

	// M2: the cash-in leg routes to the single canonical agency account
	// (GetByTenantID → commission_revenue), tagged with the cash bucket.
	canon, err := agencyRepo.GetByTenantID(context.Background(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(500_000), canon.Balance.Amount, "canonical agency account balance increased by the receipt")
	assert.Equal(t, canon.GetID(), entry.AccountID, "leg routes to the single canonical agency account")
	// The cash-in leg carries the cash bucket (kind defaults to cash). The
	// per-kind mapping for deposit_liability/commission is covered by the
	// BucketFromKind unit test; PostAgencyCashIn stamps via that same single
	// kind-agnostic line.
	require.NotNil(t, entry.AgencyBucket, "agency leg must carry a bucket (M2)")
	assert.Equal(t, domain.AgencyBucketCash, *entry.AgencyBucket)
}

// A zero/negative amount is a no-op (no leg, no balance change).
func TestLedgerService_PostAgencyCashIn_ZeroAmount_NoOp(t *testing.T) {
	db := setupLedgerServiceDB(t)
	renterRepo := newMockRenterAccountRepo()
	ownerRepo := newMockOwnerAccountRepo()
	ledgerRepo := newMockLedgerRepo()

	tenantID := sharedDomain.NewID()
	by := sharedDomain.NewID()
	agencyRepo := newMockAgencyAccountRepoWithCash(tenantID, by)

	svc := buildLedgerService(t, db, renterRepo, ownerRepo, ledgerRepo, nil)
	svc.agencyAcctPgx = agencyRepo
	svc.agencyAccountRepo = agencyRepo

	err := svc.PostAgencyCashIn(context.Background(), PostAgencyCashInRequest{
		Amount:     sharedDomain.NewMoneyFromMinorUnits(0, "XOF"),
		SourceType: "trust_cash_in",
	}, tenantID, by)
	require.NoError(t, err)
	assert.Len(t, ledgerRepo.entries, 0, "zero amount posts nothing")
}
