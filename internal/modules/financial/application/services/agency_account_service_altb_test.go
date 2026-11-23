package services

// Wave 5 Alt-B unit tests for AgencyAccountService.PostIncome (P4.12) and
// AgencyAccountService.PostExpense (P4.13).  3 tests per writer = 6 total.

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sharedDomain "maagi/internal/shared/domain"
)

// Coverage note (Phase-B pgx flip): the PostExpense flag-ON routing test
// (TestPostExpense_FlagON_UsesTransactionServiceWithSyncProjection) was removed
// because the flag-ON path was flipped to run its unit-of-work on the pilot pgx
// pool + agency-account pgx writer, so the former mock/SQLite flag-ON unit test
// can no longer exercise it. Its parity, concurrency, and idempotency behaviour
// is covered with the flags ON against a real pgx pool by
// internal/shared/integration_tests/sqlc_pilot/expense_altb_pgx_flip_test.go
// (TestExpenseAltBPgxFlipIntegration — Parity_PostExpense_Agency). The
// mockAgencyTransactionService / mockAgencyLedgerInlineProjector mocks (and their
// *OnTx twins in altb_pgx_mock_helpers_test.go) were removed as now-orphaned.

// ─── P4.12 — PostIncome Alt-B feature flag unit tests ─────────────────────────

// NOTE: the PostIncome flag-ON path was flipped to pgx (Bundle 5b-5a-ii) and now
// runs its unit-of-work on the pilot pgx pool + agency-account pgx writer, so the
// former mock/SQLite flag-ON unit test cannot exercise it. Its parity, concurrency,
// and idempotency behaviour is covered by the shared testcontainers flip test
// (internal/shared/integration_tests/sqlc_pilot/account_services_altb_pgx_flip_test.go).

// TestPostIncome_NilPipeline_FailsLoud verifies that when the Alt-B pipeline is
// nil, PostIncome fails loud with ledger_pipeline_unwired — the legacy GORM body
// has been removed.
func TestPostIncome_NilPipeline_FailsLoud(t *testing.T) {
	db := setupOwnerTestDB(t)
	tenantID := sharedDomain.NewID()
	agencyRepo := newMockAgencyAccountRepo()
	ledgerRepo := newMockLedgerRepo()
	outboxStore := db
	service := NewAgencyAccountService(agencyRepo, ledgerRepo, &mockEventBus{}, &mockLogger{}, outboxStore)

	service.WithAltBPipeline(nil, nil)

	req := PostIncomeRequest{
		Amount:      sharedDomain.NewMoneyFromMinorUnits(150_000, "XOF"),
		Category:    "agency_commission_earned",
		Description: "commission from lease",
		OccurredAt:  time.Now().UTC(),
	}

	result, err := service.PostIncome(context.Background(), req, tenantID, sharedDomain.NewID())
	require.Error(t, err)
	require.Nil(t, result)
	assert.Contains(t, err.Error(), "ledger_pipeline_unwired")
	assert.Empty(t, ledgerRepo.entries, "nil pipeline must NOT write ledger entries")
}

// ─── P4.13 — PostExpense Alt-B feature flag unit tests ────────────────────────

// NOTE: the PostExpense flag-ON path was flipped to pgx (Bundle 5b-5a-ii) and now
// runs its unit-of-work on the pilot pgx pool + agency-account pgx writer, so the
// former mock/SQLite flag-ON unit test cannot exercise it. See the coverage note at
// the top of this file — the flag-ON routing is covered by TestExpenseAltBPgxFlipIntegration.

// TestPostExpense_NilPipeline_FailsLoud verifies that when the Alt-B pipeline is
// nil, PostExpense fails loud with ledger_pipeline_unwired — the legacy GORM body
// has been removed.
func TestPostExpense_NilPipeline_FailsLoud(t *testing.T) {
	db := setupOwnerTestDB(t)
	tenantID := sharedDomain.NewID()
	agencyRepo := newMockAgencyAccountRepo()
	ledgerRepo := newMockLedgerRepo()
	outboxStore := db
	service := NewAgencyAccountService(agencyRepo, ledgerRepo, &mockEventBus{}, &mockLogger{}, outboxStore)

	service.WithAltBPipeline(nil, nil)

	req := PostExpenseRequest{
		Amount:      sharedDomain.NewMoneyFromMinorUnits(50_000, "XOF"),
		Category:    "vendor_payment",
		Description: "office supplies",
		OccurredAt:  time.Now().UTC(),
	}

	result, err := service.PostExpense(context.Background(), req, tenantID, sharedDomain.NewID())
	require.Error(t, err)
	require.Nil(t, result)
	assert.Contains(t, err.Error(), "ledger_pipeline_unwired")
	assert.Empty(t, ledgerRepo.entries, "nil pipeline must NOT write ledger entries")
}
