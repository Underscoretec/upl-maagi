package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// statusFilteringDisbursementRepo is a dedicated List double for
// GetKPIAggregate: unlike mockDisbursementRepo (disbursement_service_test.go),
// which ignores domain.DisbursementFilters.Status entirely, this one actually
// filters by status — GetKPIAggregate issues one List call per status bucket
// and needs each call to see only that bucket's rows to be tested meaningfully.
type statusFilteringDisbursementRepo struct {
	disbursements []*domain.Disbursement
}

func (m *statusFilteringDisbursementRepo) Create(_ context.Context, d *domain.Disbursement) error {
	m.disbursements = append(m.disbursements, d)
	return nil
}

func (m *statusFilteringDisbursementRepo) FindByID(_ context.Context, id, tenantID sharedDomain.ID) (*domain.Disbursement, error) {
	for _, d := range m.disbursements {
		if d.ID == id && d.TenantID == tenantID {
			return d, nil
		}
	}
	return nil, domain.ErrDisbursementNotFound
}

func (m *statusFilteringDisbursementRepo) Update(_ context.Context, d *domain.Disbursement) error {
	return nil
}

func (m *statusFilteringDisbursementRepo) List(_ context.Context, filters domain.DisbursementFilters, tenantID sharedDomain.ID) ([]*domain.Disbursement, int64, error) {
	var out []*domain.Disbursement
	for _, d := range m.disbursements {
		if d.TenantID != tenantID {
			continue
		}
		if filters.Status != nil && d.Status != *filters.Status {
			continue
		}
		out = append(out, d)
	}
	return out, int64(len(out)), nil
}

func newTestDisbursement(t *testing.T, tenantID sharedDomain.ID, status domain.DisbursementStatus, amount int64, currency string) *domain.Disbursement {
	t.Helper()
	return newTestDisbursementWithPayee(t, tenantID, domain.PayeeTypeOwner, status, amount, currency)
}

// newTestDisbursementWithPayee is newTestDisbursement with an explicit
// payee_type — used by TestDisbursementService_GetKPIAggregate_OwnerSupplierBreakdown
// to exercise the owner/vendor sub-count split.
func newTestDisbursementWithPayee(t *testing.T, tenantID sharedDomain.ID, payeeType domain.PayeeType, status domain.DisbursementStatus, amount int64, currency string) *domain.Disbursement {
	t.Helper()
	d, err := domain.NewDisbursement(
		tenantID, sharedDomain.NewID(),
		payeeType, sharedDomain.NewID(), nil,
		sharedDomain.Money{Amount: amount, Currency: currency},
		domain.DisbursementMethodBankTransfer, nil, nil,
	)
	require.NoError(t, err)
	d.Status = status
	return d
}

func TestDisbursementService_GetKPIAggregate(t *testing.T) {
	tenantID := sharedDomain.NewID()
	otherTenant := sharedDomain.NewID()

	repo := &statusFilteringDisbursementRepo{disbursements: []*domain.Disbursement{
		newTestDisbursement(t, tenantID, domain.DisbursementStatusDraft, 10000, "XOF"),            // pending signature
		newTestDisbursement(t, tenantID, domain.DisbursementStatusPendingSignature, 20000, "XOF"), // pending deposit
		newTestDisbursement(t, tenantID, domain.DisbursementStatusPendingSignature, 5000, "XOF"),  // pending deposit (2nd)
		newTestDisbursement(t, tenantID, domain.DisbursementStatusDeposited, 7000, "XOF"),         // pending confirmation
		newTestDisbursement(t, tenantID, domain.DisbursementStatusConfirmed, 3000, "XOF"),         // pending validation
		newTestDisbursement(t, tenantID, domain.DisbursementStatusFailed, 9000, "XOF"),            // blocked
		newTestDisbursement(t, tenantID, domain.DisbursementStatusValidated, 99999, "XOF"),        // terminal — must not count anywhere
		newTestDisbursement(t, otherTenant, domain.DisbursementStatusDraft, 42, "XOF"),            // other tenant — must not leak in
	}}

	svc := NewDisbursementService(repo, newMockDestinationRepoForDisb(), nil, nil, &mockLogger{}, &mockPayeeResolver{})

	agg, err := svc.GetKPIAggregate(context.Background(), tenantID)
	require.NoError(t, err)
	require.NotNil(t, agg)

	assert.EqualValues(t, 1, agg.PendingSignatureCount)
	assert.EqualValues(t, 10000, agg.PendingSignatureTotal)

	assert.EqualValues(t, 2, agg.PendingDepositCount)
	assert.EqualValues(t, 25000, agg.PendingDepositTotal)

	assert.EqualValues(t, 1, agg.PendingConfirmationCount)
	assert.EqualValues(t, 7000, agg.PendingConfirmationTotal)

	assert.EqualValues(t, 1, agg.PendingValidationCount)
	assert.EqualValues(t, 3000, agg.PendingValidationTotal)

	assert.EqualValues(t, 1, agg.BlockedCount)
	assert.EqualValues(t, 9000, agg.BlockedTotal)

	assert.Equal(t, "XOF", agg.Currency)
}

func TestDisbursementService_GetKPIAggregate_EmptyTenant(t *testing.T) {
	repo := &statusFilteringDisbursementRepo{}
	svc := NewDisbursementService(repo, newMockDestinationRepoForDisb(), nil, nil, &mockLogger{}, &mockPayeeResolver{})

	agg, err := svc.GetKPIAggregate(context.Background(), sharedDomain.NewID())
	require.NoError(t, err)
	require.NotNil(t, agg)
	assert.Zero(t, agg.PendingSignatureCount)
	assert.Zero(t, agg.BlockedCount)
	assert.Equal(t, "XOF", agg.Currency) // default when nothing seen
}

// TestDisbursementService_GetKPIAggregate_OwnerSupplierBreakdown covers the
// Financial Control Center's Payables panel sub-counts (mockup page 31):
// OwnersReadyCount/SuppliersReadyCount split the "ready" population (draft/
// pending_signature/deposited/confirmed) by payee_type, and
// BatchesAwaitingApprovalCount mirrors PendingDepositCount (status=
// pending_signature) exactly.
func TestDisbursementService_GetKPIAggregate_OwnerSupplierBreakdown(t *testing.T) {
	tenantID := sharedDomain.NewID()

	repo := &statusFilteringDisbursementRepo{disbursements: []*domain.Disbursement{
		newTestDisbursementWithPayee(t, tenantID, domain.PayeeTypeOwner, domain.DisbursementStatusDraft, 10000, "XOF"),
		newTestDisbursementWithPayee(t, tenantID, domain.PayeeTypeOwner, domain.DisbursementStatusPendingSignature, 20000, "XOF"),
		newTestDisbursementWithPayee(t, tenantID, domain.PayeeTypeVendor, domain.DisbursementStatusPendingSignature, 5000, "XOF"),
		newTestDisbursementWithPayee(t, tenantID, domain.PayeeTypeVendor, domain.DisbursementStatusDeposited, 7000, "XOF"),
		newTestDisbursementWithPayee(t, tenantID, domain.PayeeTypeOwner, domain.DisbursementStatusConfirmed, 3000, "XOF"),
		// Blocked (failed) rows are NOT part of the "ready" population —
		// must not count toward Owners/SuppliersReadyCount.
		newTestDisbursementWithPayee(t, tenantID, domain.PayeeTypeOwner, domain.DisbursementStatusFailed, 9000, "XOF"),
		newTestDisbursementWithPayee(t, tenantID, domain.PayeeTypeVendor, domain.DisbursementStatusFailed, 1000, "XOF"),
		// A non-owner/vendor payee in a "ready" status — must not count
		// toward either sub-count.
		newTestDisbursementWithPayee(t, tenantID, domain.PayeeTypeTaxAuthority, domain.DisbursementStatusDraft, 500, "XOF"),
	}}

	svc := NewDisbursementService(repo, newMockDestinationRepoForDisb(), nil, nil, &mockLogger{}, &mockPayeeResolver{})

	agg, err := svc.GetKPIAggregate(context.Background(), tenantID)
	require.NoError(t, err)
	require.NotNil(t, agg)

	// Owner: draft(1) + pending_signature(1) + confirmed(1) = 3.
	// Vendor: pending_signature(1) + deposited(1) = 2.
	assert.EqualValues(t, 3, agg.OwnersReadyCount)
	assert.EqualValues(t, 2, agg.SuppliersReadyCount)

	// batches_awaiting_approval == PendingDepositCount == count of
	// status=pending_signature rows (owner + vendor) == 2.
	assert.EqualValues(t, 2, agg.PendingDepositCount)
	assert.EqualValues(t, agg.PendingDepositCount, agg.BatchesAwaitingApprovalCount)
}
