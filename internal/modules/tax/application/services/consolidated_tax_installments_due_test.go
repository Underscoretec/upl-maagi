package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// fakeInstallmentDueStore is an in-memory installmentDueStore.
type fakeInstallmentDueStore struct {
	pending   []*domain.TaxInstallment
	accounts  map[sharedDomain.ID]*domain.PropertyTaxAccount
	lookupErr error

	lookedUp     []sharedDomain.ID
	persisted    []*domain.TaxInstallment
	persistedEvs []sharedDomain.DomainEvent
	persistCalls int
}

func (f *fakeInstallmentDueStore) FindPendingInstallmentsDueWithin(_ context.Context, _ int) ([]*domain.TaxInstallment, error) {
	return f.pending, nil
}

func (f *fakeInstallmentDueStore) FindPropertyTaxAccountsByIDsCrossTenant(_ context.Context, ids []sharedDomain.ID) (map[sharedDomain.ID]*domain.PropertyTaxAccount, error) {
	f.lookedUp = append(f.lookedUp, ids...)
	if f.lookupErr != nil {
		return nil, f.lookupErr
	}
	out := make(map[sharedDomain.ID]*domain.PropertyTaxAccount)
	for _, id := range ids {
		if a, ok := f.accounts[id]; ok {
			out[id] = a
		}
	}
	return out, nil
}

func (f *fakeInstallmentDueStore) MarkInstallmentsDue(_ context.Context, insts []*domain.TaxInstallment, evs []sharedDomain.DomainEvent) error {
	f.persistCalls++
	f.persisted = append(f.persisted, insts...)
	f.persistedEvs = append(f.persistedEvs, evs...)
	return nil
}

func newPendingInstallment(tenantID, accountID sharedDomain.ID, number int) *domain.TaxInstallment {
	inst := &domain.TaxInstallment{
		TaxAccountID:      accountID,
		InstallmentNumber: number,
		TaxYear:           2026,
		DueDate:           time.Now().UTC().AddDate(0, 0, 10),
		Amount:            sharedDomain.Money{Amount: 250000, Currency: "XOF"},
		Status:            domain.InstallmentStatusPending,
	}
	inst.ID = sharedDomain.NewID()
	inst.TenantID = tenantID
	return inst
}

func newPropertyTaxAccount(tenantID, ownerID sharedDomain.ID, taxCenter *string) *domain.PropertyTaxAccount {
	a := &domain.PropertyTaxAccount{OwnerID: ownerID, TaxCenter: taxCenter, JurisdictionCode: "CI"}
	a.ID = sharedDomain.NewID()
	a.TenantID = tenantID
	return a
}

func strPtr(s string) *string { return &s }

func TestMarkInstallmentsDue_EmitsEventFromPropertyTaxAccount(t *testing.T) {
	tenantID, ownerID := sharedDomain.NewID(), sharedDomain.NewID()
	acct := newPropertyTaxAccount(tenantID, ownerID, strPtr("  Centre des impôts Cocody "))
	inst1 := newPendingInstallment(tenantID, acct.ID, 1)
	inst2 := newPendingInstallment(tenantID, acct.ID, 2)
	store := &fakeInstallmentDueStore{
		pending:  []*domain.TaxInstallment{inst1, inst2},
		accounts: map[sharedDomain.ID]*domain.PropertyTaxAccount{acct.ID: acct},
	}
	svc := &ConsolidatedTaxService{dueStore: store}

	n, err := svc.MarkInstallmentsDue(context.Background(), 30)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n != 2 {
		t.Fatalf("transitioned = %d, want 2", n)
	}
	if len(store.lookedUp) != 1 {
		t.Fatalf("account ids looked up = %d, want 1 (deduplicated)", len(store.lookedUp))
	}
	if len(store.persistedEvs) != 2 {
		t.Fatalf("events = %d, want 2", len(store.persistedEvs))
	}
	for _, inst := range store.persisted {
		if inst.Status != domain.InstallmentStatusDue || inst.MarkedDueAt == nil {
			t.Errorf("installment %s not marked due", inst.ID)
		}
	}
	evt, ok := store.persistedEvs[0].(domain.TaxInstallmentDueEvent)
	if !ok {
		t.Fatalf("event type = %T, want domain.TaxInstallmentDueEvent", store.persistedEvs[0])
	}
	if evt.GetTenantID() != tenantID {
		t.Errorf("tenant = %s, want %s", evt.GetTenantID(), tenantID)
	}
	if evt.OwnerID == nil || *evt.OwnerID != ownerID {
		t.Errorf("owner = %v, want %s", evt.OwnerID, ownerID)
	}
	if evt.PropertyID != nil {
		t.Errorf("property = %v, want nil (installments carry no property link)", evt.PropertyID)
	}
	if evt.TaxAuthority != "Centre des impôts Cocody" {
		t.Errorf("tax authority = %q, want the trimmed tax centre", evt.TaxAuthority)
	}
	if evt.TaxAccountID != acct.ID || evt.InstallmentID != inst1.ID {
		t.Errorf("event ids not carried through: %+v", evt)
	}
}

func TestMarkInstallmentsDue_FallsBackToDefaultAuthority(t *testing.T) {
	tenantID := sharedDomain.NewID()
	acct := newPropertyTaxAccount(tenantID, sharedDomain.NewID(), nil)
	store := &fakeInstallmentDueStore{
		pending:  []*domain.TaxInstallment{newPendingInstallment(tenantID, acct.ID, 1)},
		accounts: map[sharedDomain.ID]*domain.PropertyTaxAccount{acct.ID: acct},
	}
	svc := &ConsolidatedTaxService{dueStore: store}

	if _, err := svc.MarkInstallmentsDue(context.Background(), 30); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	evt := store.persistedEvs[0].(domain.TaxInstallmentDueEvent)
	if evt.TaxAuthority != defaultTaxAuthorityLabel {
		t.Errorf("tax authority = %q, want %q", evt.TaxAuthority, defaultTaxAuthorityLabel)
	}
}

func TestMarkInstallmentsDue_SkipsUnresolvableInstallments(t *testing.T) {
	tenantID, otherTenant := sharedDomain.NewID(), sharedDomain.NewID()
	good := newPropertyTaxAccount(tenantID, sharedDomain.NewID(), nil)
	noOwner := newPropertyTaxAccount(tenantID, sharedDomain.ID{}, nil)
	noTenant := newPropertyTaxAccount(sharedDomain.ID{}, sharedDomain.NewID(), nil)
	foreign := newPropertyTaxAccount(otherTenant, sharedDomain.NewID(), nil)

	okInst := newPendingInstallment(tenantID, good.ID, 1)
	missing := newPendingInstallment(tenantID, sharedDomain.NewID(), 1)
	ownerless := newPendingInstallment(tenantID, noOwner.ID, 1)
	tenantless := newPendingInstallment(tenantID, noTenant.ID, 1)
	mismatched := newPendingInstallment(tenantID, foreign.ID, 1)

	store := &fakeInstallmentDueStore{
		pending: []*domain.TaxInstallment{okInst, missing, ownerless, tenantless, mismatched},
		accounts: map[sharedDomain.ID]*domain.PropertyTaxAccount{
			good.ID: good, noOwner.ID: noOwner, noTenant.ID: noTenant, foreign.ID: foreign,
		},
	}
	svc := &ConsolidatedTaxService{dueStore: store}

	n, err := svc.MarkInstallmentsDue(context.Background(), 30)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n != 1 || len(store.persisted) != 1 || store.persisted[0].ID != okInst.ID {
		t.Fatalf("transitioned = %d (%d persisted), want only the resolvable installment", n, len(store.persisted))
	}
	for _, ev := range store.persistedEvs {
		if ev.GetTenantID().IsEmpty() {
			t.Fatal("an event with an empty tenant was emitted")
		}
	}
	for _, skipped := range []*domain.TaxInstallment{missing, ownerless, tenantless, mismatched} {
		if skipped.Status != domain.InstallmentStatusPending {
			t.Errorf("skipped installment %s changed status to %s; it must stay pending", skipped.ID, skipped.Status)
		}
	}
}

func TestMarkInstallmentsDue_NothingResolvableDoesNotPersist(t *testing.T) {
	store := &fakeInstallmentDueStore{
		pending: []*domain.TaxInstallment{newPendingInstallment(sharedDomain.NewID(), sharedDomain.NewID(), 1)},
	}
	svc := &ConsolidatedTaxService{dueStore: store}

	n, err := svc.MarkInstallmentsDue(context.Background(), 30)
	if err != nil || n != 0 {
		t.Fatalf("got (%d, %v), want (0, nil)", n, err)
	}
	if store.persistCalls != 0 {
		t.Errorf("MarkInstallmentsDue persisted %d times, want 0", store.persistCalls)
	}
}

func TestMarkInstallmentsDue_AccountLookupErrorAborts(t *testing.T) {
	store := &fakeInstallmentDueStore{
		pending:   []*domain.TaxInstallment{newPendingInstallment(sharedDomain.NewID(), sharedDomain.NewID(), 1)},
		lookupErr: errors.New("boom"),
	}
	svc := &ConsolidatedTaxService{dueStore: store}

	if _, err := svc.MarkInstallmentsDue(context.Background(), 30); err == nil {
		t.Fatal("expected the account lookup error to be returned")
	}
	if store.persistCalls != 0 {
		t.Error("nothing should be persisted when the account lookup fails")
	}
}
