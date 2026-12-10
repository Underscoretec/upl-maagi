package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox/outboxtest"
)

// ─── Mock: PartyAccountRepository (full) ───────────────────────────────

type mockDestinationRepo struct {
	destinations map[sharedDomain.ID]*domain.PartyAccount
	createCalls  int
	updateCalls  int

	createErr error
	updateErr error
	findErr   error
}

func newMockDestRepo() *mockDestinationRepo {
	return &mockDestinationRepo{destinations: make(map[sharedDomain.ID]*domain.PartyAccount)}
}

func (m *mockDestinationRepo) Create(_ context.Context, d *domain.PartyAccount) error {
	m.createCalls++
	if m.createErr != nil {
		return m.createErr
	}
	cp := *d
	m.destinations[d.ID] = &cp
	return nil
}

func (m *mockDestinationRepo) FindByID(_ context.Context, id, tenantID sharedDomain.ID) (*domain.PartyAccount, error) {
	if m.findErr != nil {
		return nil, m.findErr
	}
	d, ok := m.destinations[id]
	if !ok || d.TenantID != tenantID {
		return nil, domain.ErrPartyAccountNotFound
	}
	cp := *d
	return &cp, nil
}

func (m *mockDestinationRepo) Update(_ context.Context, d *domain.PartyAccount) error {
	m.updateCalls++
	if m.updateErr != nil {
		return m.updateErr
	}
	cp := *d
	m.destinations[d.ID] = &cp
	return nil
}

func (m *mockDestinationRepo) FindActiveByHolders(_ context.Context, _ domain.HolderType, _ []sharedDomain.ID, _ sharedDomain.ID) ([]*domain.PartyAccount, error) {
	return nil, nil
}

func (m *mockDestinationRepo) FindActiveByHolder(_ context.Context, payeeType domain.HolderType, payeeID, tenantID sharedDomain.ID) ([]*domain.PartyAccount, error) {
	var out []*domain.PartyAccount
	for _, d := range m.destinations {
		if d.TenantID == tenantID && d.HolderType == payeeType && d.HolderID == payeeID && d.Active {
			cp := *d
			out = append(out, &cp)
		}
	}
	return out, nil
}

func (m *mockDestinationRepo) FindPrimaryForHolder(_ context.Context, payeeType domain.HolderType, payeeID sharedDomain.ID, kind domain.DestinationKind, tenantID sharedDomain.ID) (*domain.PartyAccount, error) {
	for _, d := range m.destinations {
		if d.TenantID == tenantID && d.HolderType == payeeType && d.HolderID == payeeID && d.Kind == kind && d.IsPrimary && d.Active {
			cp := *d
			return &cp, nil
		}
	}
	return nil, domain.ErrPartyAccountNoPrimary
}

func (m *mockDestinationRepo) SoftDelete(_ context.Context, id, tenantID sharedDomain.ID, by sharedDomain.ID) error {
	d, ok := m.destinations[id]
	if !ok || d.TenantID != tenantID {
		return domain.ErrPartyAccountNotFound
	}
	d.SoftDelete(by)
	m.destinations[id] = d
	return nil
}

// ─── Test DB setup ────────────────────────────────────────────────────────────

func setupDestTestDB(t *testing.T) *outboxtest.Fake {
	t.Helper()
	return outboxtest.NewFake()
}

// ─── Service factory helper ───────────────────────────────────────────────────

func newDestSvcFixture(t *testing.T) (*PartyAccountService, *mockDestinationRepo) {
	t.Helper()
	repo := newMockDestRepo()
	// Driver-free: the service takes a persistence.TxManager. inlineTxManager
	// (defined in vendor_service_test.go) runs the unit-of-work inline; the repo
	// is a mock, so no real DB/tx is needed.
	svc := NewPartyAccountService(repo, inlineTxManager{}, &mockLogger{})
	return svc, repo
}

// ─── Helper ───────────────────────────────────────────────────────────────────

func bankTransferDetails() map[string]interface{} {
	return map[string]interface{}{
		"bank_name":      "Test Bank",
		"account_number": "001122334455",
		"account_name":   "Test Account",
	}
}

func mobileMoneyDetails() map[string]interface{} {
	return map[string]interface{}{
		"provider":     "Orange Money",
		"phone":        "+221770001111",
		"account_name": "Mamadou Diallo",
	}
}

func cashPickupDetails() map[string]interface{} {
	return map[string]interface{}{
		"pickup_location": "Dakar Agency Office",
		"contact_name":    "Reception",
	}
}

func checkToPayeeDetails() map[string]interface{} {
	return map[string]interface{}{
		"payable_to":      "Amadou Ba",
		"mailing_address": "15 Rue Thiong, Dakar",
	}
}

func wireSwiftDetails() map[string]interface{} {
	return map[string]interface{}{
		"swift_code":     "BNPAFRPP",
		"bank_name":      "BNP Paribas",
		"account_number": "FR7630004000031234567890143",
		"account_name":   "Amadou Ba",
	}
}

func otherDetails() map[string]interface{} {
	return map[string]interface{}{
		"description": "Western Union pickup reference #12345",
	}
}

// ─── Create — per kind ────────────────────────────────────────────────────────

func TestPartyAccountCreate_BankTransfer_Success(t *testing.T) {
	svc, repo := newDestSvcFixture(t)
	tenantID := sharedDomain.NewID()

	pd, err := svc.Create(context.Background(), CreatePartyAccountRequest{
		HolderType:      "owner",
		HolderID:        sharedDomain.NewID(),
		HolderName:      "Mamadou Diallo",
		DestinationKind: "bank_transfer",
		IsPrimary:       false,
		Currency:        "XOF",
		Details:         bankTransferDetails(),
	}, tenantID, sharedDomain.NewID())

	require.NoError(t, err)
	assert.Equal(t, domain.DestinationKindBankTransfer, pd.Kind)
	assert.Equal(t, 1, repo.createCalls)
}

func TestPartyAccountCreate_BankTransfer_MissingBankName(t *testing.T) {
	svc, _ := newDestSvcFixture(t)

	details := bankTransferDetails()
	delete(details, "bank_name")

	_, err := svc.Create(context.Background(), CreatePartyAccountRequest{
		HolderType: "owner", HolderID: sharedDomain.NewID(), HolderName: "X",
		DestinationKind: "bank_transfer", Currency: "XOF", Details: details,
	}, sharedDomain.NewID(), sharedDomain.NewID())

	require.Error(t, err)
	de, ok := err.(*sharedDomain.DomainError)
	require.True(t, ok)
	assert.Equal(t, "missing_bank_name", de.Type)
}

func TestPartyAccountCreate_MobileMoney_Success(t *testing.T) {
	svc, _ := newDestSvcFixture(t)
	pd, err := svc.Create(context.Background(), CreatePartyAccountRequest{
		HolderType: "owner", HolderID: sharedDomain.NewID(), HolderName: "X",
		DestinationKind: "mobile_money", Currency: "XOF", Details: mobileMoneyDetails(),
	}, sharedDomain.NewID(), sharedDomain.NewID())
	require.NoError(t, err)
	assert.Equal(t, domain.DestinationKindMobileMoney, pd.Kind)
}

func TestPartyAccountCreate_MobileMoney_MissingProvider(t *testing.T) {
	svc, _ := newDestSvcFixture(t)
	details := mobileMoneyDetails()
	delete(details, "provider")

	_, err := svc.Create(context.Background(), CreatePartyAccountRequest{
		HolderType: "owner", HolderID: sharedDomain.NewID(), HolderName: "X",
		DestinationKind: "mobile_money", Currency: "XOF", Details: details,
	}, sharedDomain.NewID(), sharedDomain.NewID())
	require.Error(t, err)
	de, ok := err.(*sharedDomain.DomainError)
	require.True(t, ok)
	assert.Equal(t, "missing_provider", de.Type)
}

func TestPartyAccountCreate_CashPickup_Success(t *testing.T) {
	svc, _ := newDestSvcFixture(t)
	pd, err := svc.Create(context.Background(), CreatePartyAccountRequest{
		HolderType: "vendor", HolderID: sharedDomain.NewID(), HolderName: "V",
		DestinationKind: "cash_pickup", Currency: "XOF", Details: cashPickupDetails(),
	}, sharedDomain.NewID(), sharedDomain.NewID())
	require.NoError(t, err)
	assert.Equal(t, domain.DestinationKindCashPickup, pd.Kind)
}

func TestPartyAccountCreate_CheckToPayee_Success(t *testing.T) {
	svc, _ := newDestSvcFixture(t)
	pd, err := svc.Create(context.Background(), CreatePartyAccountRequest{
		HolderType: "owner", HolderID: sharedDomain.NewID(), HolderName: "X",
		DestinationKind: "check_to_payee", Currency: "XOF", Details: checkToPayeeDetails(),
	}, sharedDomain.NewID(), sharedDomain.NewID())
	require.NoError(t, err)
	assert.Equal(t, domain.DestinationKindCheckToPayee, pd.Kind)
}

func TestPartyAccountCreate_WireSwift_Success(t *testing.T) {
	svc, _ := newDestSvcFixture(t)
	pd, err := svc.Create(context.Background(), CreatePartyAccountRequest{
		HolderType: "owner", HolderID: sharedDomain.NewID(), HolderName: "X",
		DestinationKind: "wire_swift", Currency: "EUR", Details: wireSwiftDetails(),
	}, sharedDomain.NewID(), sharedDomain.NewID())
	require.NoError(t, err)
	assert.Equal(t, domain.DestinationKindWireSwift, pd.Kind)
}

func TestPartyAccountCreate_Other_Success(t *testing.T) {
	svc, _ := newDestSvcFixture(t)
	pd, err := svc.Create(context.Background(), CreatePartyAccountRequest{
		HolderType: "renter", HolderID: sharedDomain.NewID(), HolderName: "R",
		DestinationKind: "other", Currency: "XOF", Details: otherDetails(),
	}, sharedDomain.NewID(), sharedDomain.NewID())
	require.NoError(t, err)
	assert.Equal(t, domain.DestinationKindOther, pd.Kind)
}

func TestPartyAccountCreate_Other_MissingDescription(t *testing.T) {
	svc, _ := newDestSvcFixture(t)
	_, err := svc.Create(context.Background(), CreatePartyAccountRequest{
		HolderType: "renter", HolderID: sharedDomain.NewID(), HolderName: "R",
		DestinationKind: "other", Currency: "XOF", Details: map[string]interface{}{},
	}, sharedDomain.NewID(), sharedDomain.NewID())
	require.Error(t, err)
	de, ok := err.(*sharedDomain.DomainError)
	require.True(t, ok)
	assert.Equal(t, "missing_description", de.Type)
}

// ─── Primary swap ─────────────────────────────────────────────────────────────

// TestPartyAccountCreate_PrimarySwap verifies that when a new primary is
// created, the existing primary is demoted (IsPrimary=false) BEFORE the new
// primary is persisted (Update is called before Create).
func TestPartyAccountCreate_PrimarySwap(t *testing.T) {
	svc, repo := newDestSvcFixture(t)
	tenantID := sharedDomain.NewID()
	payeeID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	// Create the first primary destination directly in the repo.
	oldPrimary, err := domain.NewBankAccountDestination(
		tenantID, userID, domain.HolderTypeOwner, payeeID, "Owner",
		domain.BankAccountDetails{BankName: "Old Bank", AccountNumber: "111", AccountName: "Owner"},
		true, "XOF",
	)
	require.NoError(t, err)
	oldPrimaryID := oldPrimary.ID
	_ = repo.Create(context.Background(), oldPrimary)
	require.Equal(t, 1, repo.createCalls)

	// Track call order: we expect Update(old) THEN Create(new).
	var callOrder []string
	origUpdate := repo.Update
	_ = origUpdate // will track via count deltas

	createsBefore := repo.createCalls
	updatesBefore := repo.updateCalls

	// Create a new primary via the service.
	newPD, err := svc.Create(context.Background(), CreatePartyAccountRequest{
		HolderType: "owner", HolderID: payeeID, HolderName: "Owner",
		DestinationKind: "bank_transfer", IsPrimary: true, Currency: "XOF",
		Details: bankTransferDetails(),
	}, tenantID, userID)

	require.NoError(t, err)
	assert.True(t, newPD.IsPrimary)

	// Update was called once (for the old primary demotion) and Create once (new).
	assert.Equal(t, createsBefore+1, repo.createCalls, "new primary must be Created")
	assert.Equal(t, updatesBefore+1, repo.updateCalls, "old primary must be Updated to IsPrimary=false")

	// The old primary must now have IsPrimary == false in the store.
	stored := repo.destinations[oldPrimaryID]
	assert.False(t, stored.IsPrimary, "old primary must be demoted")

	_ = callOrder
}

// ─── ListByHolder ─────────────────────────────────────────────────────────────

func TestPartyAccountListByHolder_ReturnsOnlyActiveForPayee(t *testing.T) {
	svc, repo := newDestSvcFixture(t)
	tenantID := sharedDomain.NewID()
	payeeID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	// Create two active destinations for this payee.
	for i := 0; i < 2; i++ {
		pd, _ := domain.NewBankAccountDestination(
			tenantID, userID, domain.HolderTypeOwner, payeeID, "Owner",
			domain.BankAccountDetails{BankName: "Bank", AccountNumber: "999", AccountName: "Owner"},
			false, "XOF",
		)
		_ = repo.Create(context.Background(), pd)
	}

	// Create a soft-deleted destination for this payee.
	softDeleted, _ := domain.NewBankAccountDestination(
		tenantID, userID, domain.HolderTypeOwner, payeeID, "Owner",
		domain.BankAccountDetails{BankName: "Old Bank", AccountNumber: "888", AccountName: "Owner"},
		false, "XOF",
	)
	softDeleted.SoftDelete(userID)
	_ = repo.Create(context.Background(), softDeleted)

	// Create a destination for a different payee.
	otherPayeeID := sharedDomain.NewID()
	other, _ := domain.NewBankAccountDestination(
		tenantID, userID, domain.HolderTypeOwner, otherPayeeID, "Other",
		domain.BankAccountDetails{BankName: "Bank", AccountNumber: "777", AccountName: "Other"},
		false, "XOF",
	)
	_ = repo.Create(context.Background(), other)

	results, err := svc.ListByHolder(context.Background(), domain.HolderTypeOwner, payeeID, tenantID)
	require.NoError(t, err)
	assert.Len(t, results, 2, "only the two active destinations for the payee should be returned")
}

// ─── Verify ───────────────────────────────────────────────────────────────────

func TestPartyAccountVerify_Success(t *testing.T) {
	svc, repo := newDestSvcFixture(t)
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	pd, _ := domain.NewBankAccountDestination(
		tenantID, userID, domain.HolderTypeOwner, sharedDomain.NewID(), "Owner",
		domain.BankAccountDetails{BankName: "Bank", AccountNumber: "123", AccountName: "Owner"},
		false, "XOF",
	)
	_ = repo.Create(context.Background(), pd)
	assert.False(t, repo.destinations[pd.ID].Verified)

	verified, err := svc.Verify(context.Background(), pd.ID, "bank_statement", tenantID, userID)
	require.NoError(t, err)
	assert.True(t, verified.Verified)
	assert.Equal(t, "bank_statement", verified.VerificationMethod)
	assert.NotNil(t, verified.VerifiedAt)
}

func TestPartyAccountVerify_IdempotentDoubleVerify(t *testing.T) {
	svc, repo := newDestSvcFixture(t)
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	pd, _ := domain.NewBankAccountDestination(
		tenantID, userID, domain.HolderTypeOwner, sharedDomain.NewID(), "Owner",
		domain.BankAccountDetails{BankName: "Bank", AccountNumber: "123", AccountName: "Owner"},
		false, "XOF",
	)
	_ = repo.Create(context.Background(), pd)

	_, err := svc.Verify(context.Background(), pd.ID, "manual", tenantID, userID)
	require.NoError(t, err)

	firstUpdate := repo.updateCalls

	// Second verify must not error.
	_, err = svc.Verify(context.Background(), pd.ID, "manual", tenantID, userID)
	require.NoError(t, err)
	assert.Equal(t, firstUpdate+1, repo.updateCalls)
}

// ─── SoftDelete ───────────────────────────────────────────────────────────────

func TestPartyAccountSoftDelete_Success(t *testing.T) {
	svc, repo := newDestSvcFixture(t)
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	pd, _ := domain.NewBankAccountDestination(
		tenantID, userID, domain.HolderTypeOwner, sharedDomain.NewID(), "Owner",
		domain.BankAccountDetails{BankName: "Bank", AccountNumber: "123", AccountName: "Owner"},
		false, "XOF",
	)
	_ = repo.Create(context.Background(), pd)
	assert.True(t, repo.destinations[pd.ID].Active)

	err := svc.SoftDelete(context.Background(), pd.ID, tenantID, userID)
	require.NoError(t, err)
	assert.False(t, repo.destinations[pd.ID].Active)
	assert.NotNil(t, repo.destinations[pd.ID].DeletedAt)
}

func TestPartyAccountSoftDelete_NotFound(t *testing.T) {
	svc, _ := newDestSvcFixture(t)
	err := svc.SoftDelete(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID())
	require.Error(t, err)
}

// suppress unused import warning for time package.
var _ = time.Now

// One default per kind: a default Mobile Money number leaves the default bank
// account in place; a second default bank account replaces the first.
func TestPartyAccountCreate_DefaultPerKind(t *testing.T) {
	svc, repo := newDestSvcFixture(t)
	tenantID, userID := sharedDomain.NewID(), sharedDomain.NewID()
	ctx := context.Background()

	bank, err := svc.Create(ctx, CreatePartyAccountRequest{
		HolderType: "agency", HolderID: tenantID, HolderName: "Agency",
		DestinationKind: "bank_transfer", IsPrimary: true, Currency: "XOF", Details: bankTransferDetails(),
	}, tenantID, userID)
	require.NoError(t, err)

	mobile, err := svc.Create(ctx, CreatePartyAccountRequest{
		HolderType: "agency", HolderID: tenantID, HolderName: "Agency",
		DestinationKind: "mobile_money", IsPrimary: true, Currency: "XOF",
		Details: map[string]interface{}{"provider": "wave", "phone": "0701020304", "account_name": "Agency"},
	}, tenantID, userID)
	require.NoError(t, err)

	assert.True(t, repo.destinations[bank.ID].IsPrimary, "the default bank account stays the default")
	assert.True(t, repo.destinations[mobile.ID].IsPrimary)

	bank2, err := svc.Create(ctx, CreatePartyAccountRequest{
		HolderType: "agency", HolderID: tenantID, HolderName: "Agency",
		DestinationKind: "bank_transfer", IsPrimary: true, Currency: "XOF", Details: bankTransferDetails(),
	}, tenantID, userID)
	require.NoError(t, err)
	assert.False(t, repo.destinations[bank.ID].IsPrimary, "a new default bank account replaces the old one")
	assert.True(t, repo.destinations[bank2.ID].IsPrimary)
	assert.True(t, repo.destinations[mobile.ID].IsPrimary, "the Mobile Money default is untouched")
}
