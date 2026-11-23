package services

import (
	"context"
	"testing"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// fakeEvaluatorRepo implements promiseEvaluatorRepo for the evaluator test.
type fakeEvaluatorRepo struct {
	tenants  []sharedDomain.ID
	byTenant map[string][]*domain.PaymentPromise
	updated  []*domain.PaymentPromise
}

func (f *fakeEvaluatorRepo) ListTenantsWithOpenPromises(context.Context) ([]sharedDomain.ID, error) {
	return f.tenants, nil
}
func (f *fakeEvaluatorRepo) ListNonTerminal(_ context.Context, tenantID sharedDomain.ID) ([]*domain.PaymentPromise, error) {
	return f.byTenant[tenantID.String()], nil
}
func (f *fakeEvaluatorRepo) Update(_ context.Context, p *domain.PaymentPromise) error {
	f.updated = append(f.updated, p)
	return nil
}

// fakeOutstanding returns a configured outstanding per renter id.
type fakeOutstanding struct{ byRenter map[string]int64 }

func (f fakeOutstanding) GetScopedOutstanding(_ context.Context, _ sharedDomain.ID, renterID sharedDomain.ID, _, _ *sharedDomain.ID) (int64, string, error) {
	return f.byRenter[renterID.String()], "XOF", nil
}

func mkPromise(t *testing.T, renterID sharedDomain.ID, promised, snapshot int64, due time.Time) *domain.PaymentPromise {
	t.Helper()
	snap := sharedDomain.Money{Amount: snapshot, Currency: "XOF"}
	p, err := domain.NewPaymentPromise(
		sharedDomain.NewID(), sharedDomain.NewID(), renterID, sharedDomain.NewID(),
		nil, nil, sharedDomain.Money{Amount: promised, Currency: "XOF"}, due,
		domain.PromiseChannelPhone, "", &snap, time.Now(),
	)
	if err != nil {
		t.Fatalf("new promise: %v", err)
	}
	return p
}

func TestEvaluator_ResolvesKeptAndBroken(t *testing.T) {
	tenant := sharedDomain.NewID()
	paidRenter := sharedDomain.NewID()   // paid down fully
	unpaidRenter := sharedDomain.NewID() // past due, nothing paid

	kept := mkPromise(t, paidRenter, 100000, 100000, time.Now().AddDate(0, 0, 5)) // future date, but fully paid
	broken := mkPromise(t, unpaidRenter, 100000, 100000, time.Now().AddDate(0, 0, -2))

	repo := &fakeEvaluatorRepo{
		tenants:  []sharedDomain.ID{tenant},
		byTenant: map[string][]*domain.PaymentPromise{tenant.String(): {kept, broken}},
	}
	reader := fakeOutstanding{byRenter: map[string]int64{
		paidRenter.String():   0,      // cleared → kept
		unpaidRenter.String(): 100000, // unchanged, past due → broken
	}}

	ev := NewPaymentPromiseEvaluator(repo, reader)
	res, err := ev.Evaluate(context.Background())
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	if res.TenantsSwept != 1 || res.Evaluated != 2 || res.Resolved != 2 {
		t.Fatalf("unexpected result: %+v", res)
	}
	if kept.Status != domain.PromiseStatusKept {
		t.Fatalf("want kept, got %s", kept.Status)
	}
	if broken.Status != domain.PromiseStatusBroken {
		t.Fatalf("want broken, got %s", broken.Status)
	}
	if len(repo.updated) != 2 {
		t.Fatalf("want 2 updates persisted, got %d", len(repo.updated))
	}
}

func TestEvaluator_NoChangeIsNotPersisted(t *testing.T) {
	tenant := sharedDomain.NewID()
	renter := sharedDomain.NewID()
	// Future date, nothing paid → stays pending → no update.
	pending := mkPromise(t, renter, 100000, 100000, time.Now().AddDate(0, 0, 5))

	repo := &fakeEvaluatorRepo{
		tenants:  []sharedDomain.ID{tenant},
		byTenant: map[string][]*domain.PaymentPromise{tenant.String(): {pending}},
	}
	reader := fakeOutstanding{byRenter: map[string]int64{renter.String(): 100000}}

	res, err := NewPaymentPromiseEvaluator(repo, reader).Evaluate(context.Background())
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	if res.Resolved != 0 || len(repo.updated) != 0 {
		t.Fatalf("want no resolution, got resolved=%d updated=%d", res.Resolved, len(repo.updated))
	}
	if pending.Status != domain.PromiseStatusPending {
		t.Fatalf("want pending, got %s", pending.Status)
	}
}
