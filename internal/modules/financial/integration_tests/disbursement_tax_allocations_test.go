//go:build integration

package integration_tests

// Paying owners' property tax from their tax reserves through a Payment Center payment to the tax authority
// (property tax redesign P0.4b), against real Postgres with the real reserve service, disbursement service,
// transaction service and ledger projector. The tax module side (instalments) is an in-memory allocator here;
// its SQL is covered by the tax repository integration test.
//   - a draft is refused when the owner's part exceeds the reserve less what other open drafts hold;
//   - sending posts one owner leg out of the reserve per allocation and the agency cash leg, with no agency
//     cost for the part drawn from the reserve;
//   - cancelling a draft releases its allocations.

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialSvc "maagi/internal/modules/financial/application/services"
	sharedDomain "maagi/internal/shared/domain"
)

type memTaxAllocator struct {
	mu       sync.Mutex
	owner    sharedDomain.ID
	planned  map[sharedDomain.ID][]financialSvc.PlannedTaxAllocation
	sent     map[sharedDomain.ID][]financialSvc.SentTaxAllocation
	released map[sharedDomain.ID]bool
}

func (m *memTaxAllocator) Plan(_ context.Context, req financialSvc.TaxAllocationPlanRequest) ([]financialSvc.PlannedTaxAllocation, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []financialSvc.PlannedTaxAllocation
	for _, l := range req.Lines {
		out = append(out, financialSvc.PlannedTaxAllocation{ID: sharedDomain.NewID(), InstallmentID: l.ObligationID,
			DossierID: sharedDomain.NewID(), OwnerID: m.owner, Amount: l.FromReserve, FromReserve: l.FromReserve,
			Currency: req.Currency, FiscalYear: 2026, InstallmentNumber: 2})
	}
	m.planned[req.DisbursementID] = out
	return out, nil
}

func (m *memTaxAllocator) PlannedFromReserve(_ context.Context, _ sharedDomain.ID, exclude *sharedDomain.ID, owners []sharedDomain.ID) (map[sharedDomain.ID]int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := map[sharedDomain.ID]int64{}
	for disb, list := range m.planned {
		if exclude != nil && disb == *exclude {
			continue
		}
		for _, a := range list {
			out[a.OwnerID] += a.FromReserve
		}
	}
	return out, nil
}

func (m *memTaxAllocator) Open(_ context.Context, _ sharedDomain.ID, id sharedDomain.ID) ([]financialSvc.PlannedTaxAllocation, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.planned[id], nil
}

func (m *memTaxAllocator) MarkSent(_ context.Context, _ sharedDomain.ID, id sharedDomain.ID, sent []financialSvc.SentTaxAllocation, _ time.Time, _ sharedDomain.ID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent[id] = sent
	delete(m.planned, id)
	return nil
}

func (m *memTaxAllocator) Release(_ context.Context, _ sharedDomain.ID, id sharedDomain.ID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.planned[id]; ok {
		m.released[id] = true
	}
	delete(m.planned, id)
	return nil
}

func (m *memTaxAllocator) ForDisbursements(context.Context, sharedDomain.ID, []sharedDomain.ID) (map[string][]financialSvc.TaxAllocationView, error) {
	return map[string][]financialSvc.TaxAllocationView{}, nil
}

// rollback forgets the allocations of drafts whose transaction rolled back (the database forgets them itself).
func (m *memTaxAllocator) rollback(t *testing.T, r *reserveIT) {
	t.Helper()
	m.mu.Lock()
	defer m.mu.Unlock()
	for id := range m.planned {
		var n int
		require.NoError(t, r.db.QueryRow(`SELECT count(*) FROM financial.disbursement WHERE id = $1`, id.String()).Scan(&n))
		if n == 0 {
			delete(m.planned, id)
		}
	}
}

func TestDisbursement_TaxAllocations_PayFromReserve(t *testing.T) {
	r := newReserveIT(t)
	now := time.Now().UTC()
	r.rentIncome(t, 1_000_000, now.AddDate(0, 0, -1).Format("2006-01-02"))
	_, err := r.svc.SetAside(r.ctx, r.movement(300_000, sharedDomain.NewID(), now))
	require.NoError(t, err)
	seedAgencyAccountForTenant(t, r.tenantID, r.actorID, "XOF")
	locked, err := r.svc.LockOwnerReserve(r.ctx, r.tenantID, r.ownerID)
	require.NoError(t, err)
	require.Equal(t, int64(300_000), locked.Amount, "the reserve, read under the owner account lock")

	alloc := &memTaxAllocator{owner: r.ownerID, planned: map[sharedDomain.ID][]financialSvc.PlannedTaxAllocation{},
		sent: map[sharedDomain.ID][]financialSvc.SentTaxAllocation{}, released: map[sharedDomain.ID]bool{}}
	svc := buildDisbursementService(t).WithTaxAllocations(alloc, r.svc)
	ctx := context.Background()
	req := func(amount int64) financialSvc.CreateDisbursementRequest {
		return financialSvc.CreateDisbursementRequest{PayeeType: "tax_authority", PayeeID: sharedDomain.NewID(),
			Amount: sharedDomain.NewMoneyFromMinorUnits(amount, "XOF"), Method: "bank_transfer", PayeeNameHint: "DGI",
			TaxAllocations: []financialSvc.TaxAllocationLine{{ObligationID: sharedDomain.NewID(), FromReserve: amount}}}
	}

	_, err = svc.Create(ctx, req(300_001), r.tenantID, r.actorID)
	assert.ErrorIs(t, err, financialSvc.ErrTaxPaymentReserveInsufficient, "more than the reserve")
	alloc.rollback(t, r)

	d, err := svc.Create(ctx, req(250_000), r.tenantID, r.actorID)
	require.NoError(t, err)
	t.Cleanup(func() { cleanupDisbursement(t, r.tenantID, d.ID) })

	_, err = svc.Create(ctx, req(50_001), r.tenantID, r.actorID)
	assert.ErrorIs(t, err, financialSvc.ErrTaxPaymentReserveInsufficient, "the first draft holds 250 000 of the 300 000")
	alloc.rollback(t, r)
	second, err := svc.Create(ctx, req(50_000), r.tenantID, r.actorID)
	require.NoError(t, err)
	t.Cleanup(func() { cleanupDisbursement(t, r.tenantID, second.ID) })

	// Send the first: one owner leg out of the reserve, the agency cash leg, no agency cost.
	_, err = svc.Transition(ctx, d.ID, financialSvc.ActionRequestSignature, financialSvc.TransitionPayload{}, r.tenantID, r.actorID)
	require.NoError(t, err)
	sent, err := svc.Transition(ctx, d.ID, financialSvc.ActionMarkDeposited, financialSvc.TransitionPayload{DepositReference: "VIR-DGI-1"}, r.tenantID, r.actorID)
	require.NoError(t, err)
	require.NotNil(t, sent.LedgerTransactionID)

	after := r.summary(t, now.Add(time.Minute))
	assert.Equal(t, int64(50_000), after.TaxReserved, "the reserve paid 250 000")
	assert.Equal(t, int64(750_000), after.Balance, "and the balance with it")
	assert.Equal(t, int64(700_000), after.Available, "available funds do not move")

	require.Len(t, alloc.sent[d.ID], 1)
	ownerTx := alloc.sent[d.ID][0].LedgerTransactionID
	require.NotNil(t, ownerTx)
	var category, sourceID string
	require.NoError(t, r.db.QueryRow(`SELECT category, source_id::text FROM financial.ledger_entries WHERE tenant_id = $1 AND transaction_id = $2`,
		r.tenantID.String(), ownerTx.String()).Scan(&category, &sourceID))
	assert.Equal(t, "owner_tax_reserve_payment", category)
	assert.Equal(t, alloc.sent[d.ID][0].AllocationID.String(), sourceID, "sourced on the allocation")

	var cash, cost int
	require.NoError(t, r.db.QueryRow(`SELECT
		COUNT(*) FILTER (WHERE source_type = 'agency_tax_payment'), COUNT(*) FILTER (WHERE source_type = 'agency_tax_payment_cost')
		FROM financial.ledger_entries WHERE tenant_id = $1 AND transaction_id = $2`, r.tenantID.String(), sent.LedgerTransactionID.String()).Scan(&cash, &cost))
	assert.Equal(t, 1, cash, "the transfer leaves the client account")
	assert.Equal(t, 0, cost, "the whole amount came from the owner's reserve: no agency cost")

	// Cancel the second: released, the reserve untouched.
	_, err = svc.Transition(ctx, second.ID, financialSvc.ActionCancel, financialSvc.TransitionPayload{Reason: "wrong post"}, r.tenantID, r.actorID)
	require.NoError(t, err)
	assert.True(t, alloc.released[second.ID])
	assert.Equal(t, int64(50_000), r.summary(t, now.Add(time.Minute)).TaxReserved)
}
