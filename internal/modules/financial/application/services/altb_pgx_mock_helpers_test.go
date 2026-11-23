package services

// altb_pgx_mock_helpers_test.go — Phase B (Bundle 5b-5a-i).
//
// The PayoutTransactionCreator and LedgerInlineProjector interfaces were widened
// (additively) with the pgx-tx-native twins CreateTransactionOnTx and
// ProjectInlineOnTx. The existing package test mocks already implement the GORM
// methods (CreateTransactionInTx / ProjectInline); this file adds the *OnTx
// twins on the SAME mock types (Go allows a type's methods to live in any file
// of the package) so those mocks still satisfy the widened interfaces. Behaviour
// mirrors each mock's GORM method exactly (same counters / capture / error
// injection) so any test that switches a caller onto the pgx path observes the
// same recorded effect.

import (
	"context"

	"github.com/jackc/pgx/v5"

	domain "maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// fakeTxManager is a persistence.TxManager that runs fn(ctx) directly (no real
// DB) — for unit tests that drive the ctx-only write closures. The ctx-only
// port mocks are invoked with the same ctx and record their effects in-memory.
type fakeTxManager struct{}

func (fakeTxManager) WithinTenantTx(ctx context.Context, _ string, fn func(context.Context) error) error {
	return fn(ctx)
}

// --- ctx-only twins (driver-free ports) ---
// The ledger/account service ports were narrowed to ctx-only methods
// (CreateTransactionCtx / ProjectInlineCtx). These twins mirror each mock's
// existing recorded effect so the same tests observe identical behaviour on the
// ctx path.

func (m *mockPayoutTransactionService) CreateTransactionCtx(
	_ context.Context,
	_ CreateTransactionRequest,
	_ sharedDomain.ID,
	_ sharedDomain.ID,
) (*domain.Transaction, error) {
	m.called++
	return m.result, nil
}

func (c *capturingTransactionSvc) CreateTransactionCtx(
	_ context.Context,
	req CreateTransactionRequest,
	_ sharedDomain.ID,
	_ sharedDomain.ID,
) (*domain.Transaction, error) {
	c.called++
	c.lastReq = req
	tx := &domain.Transaction{}
	tx.AggregateRoot.ID = sharedDomain.NewID()
	return tx, nil
}

func (m *mockLedgerInlineProjector) ProjectInlineCtx(_ context.Context, _ *domain.Transaction) error {
	m.called++
	if m.shouldFail {
		return sharedDomain.NewDomainError("projection_failed", "mock projector error")
	}
	return nil
}

// --- PayoutTransactionCreator.CreateTransactionOnTx twins ---

func (m *mockPayoutTransactionService) CreateTransactionOnTx(
	_ context.Context,
	_ pgx.Tx,
	_ CreateTransactionRequest,
	_ sharedDomain.ID,
	_ sharedDomain.ID,
) (*domain.Transaction, error) {
	m.called++
	return m.result, nil
}

func (c *capturingTransactionSvc) CreateTransactionOnTx(
	_ context.Context,
	_ pgx.Tx,
	req CreateTransactionRequest,
	_ sharedDomain.ID,
	_ sharedDomain.ID,
) (*domain.Transaction, error) {
	c.called++
	c.lastReq = req
	tx := &domain.Transaction{}
	tx.AggregateRoot.ID = sharedDomain.NewID()
	return tx, nil
}

// The mockDisbTransactionSvc.CreateTransactionOnTx twin was removed when
// DisbursementService was converted to the driver-free ctx-only ports
// (CreateTransactionCtx / ProjectInlineCtx). See disbursement_service_test.go.

// --- RenterTransactionCreator.CreateTransactionOnTx twins ---
// (Bundle 5b-5a-ii) The RenterTransactionCreator interface was widened additively
// with CreateTransactionOnTx for the RecordRefund flip. This twin mirrors the
// mock's GORM method (same counter) so the mock still satisfies the widened
// interface.
//
// The mockAgencyTransactionService twin was removed alongside its type when the
// PostExpense flag-ON unit test was retired (see agency_account_service_altb_test.go).

func (m *mockRenterTransactionService) CreateTransactionOnTx(
	_ context.Context,
	_ pgx.Tx,
	_ CreateTransactionRequest,
	_ sharedDomain.ID,
	_ sharedDomain.ID,
) (*domain.Transaction, error) {
	m.called++
	return m.result, nil
}

// --- LedgerInlineProjector.ProjectInlineOnTx twins ---

func (m *mockLedgerInlineProjector) ProjectInlineOnTx(_ context.Context, _ pgx.Tx, _ *domain.Transaction) error {
	m.called++
	if m.shouldFail {
		return sharedDomain.NewDomainError("projection_failed", "mock projector error")
	}
	return nil
}

// The mockDisbLedgerProjector.ProjectInlineOnTx twin was removed when
// DisbursementService moved to the driver-free ProjectInlineCtx port.

func (m *mockRenterLedgerInlineProjector) ProjectInlineOnTx(_ context.Context, _ pgx.Tx, _ *domain.Transaction) error {
	m.called++
	return nil
}

// The mockAgencyLedgerInlineProjector twin was removed alongside its type when the
// PostExpense flag-ON unit test was retired (see agency_account_service_altb_test.go).
