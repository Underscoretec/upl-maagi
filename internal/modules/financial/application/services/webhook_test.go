package services_test

import (
	"context"
	"testing"
	"time"

	services "maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ─── fakes ──────────────────────────────────────────────────────────────────

type noopLogger struct{}

func (noopLogger) Debug(string, ...sharedDomain.Field)             {}
func (noopLogger) Info(string, ...sharedDomain.Field)              {}
func (noopLogger) Warn(string, ...sharedDomain.Field)              {}
func (noopLogger) Error(string, ...sharedDomain.Field)             {}
func (noopLogger) Fatal(string, ...sharedDomain.Field)             {}
func (l noopLogger) With(...sharedDomain.Field) sharedDomain.Logger { return l }

type stubGateway struct {
	validateErr  error
	statusResult *services.PaymentStatus
	statusErr    error
}

func (stubGateway) ProcessPayment(context.Context, services.PaymentRequest) (*services.PaymentResult, error) {
	return nil, nil
}
func (stubGateway) RefundPayment(context.Context, string, sharedDomain.Money) (*services.RefundResult, error) {
	return nil, nil
}
func (s stubGateway) GetPaymentStatus(context.Context, string) (*services.PaymentStatus, error) {
	return s.statusResult, s.statusErr
}
func (s stubGateway) ValidateWebhook([]byte, string) error { return s.validateErr }

type fakeResolver struct {
	gw  services.PaymentGateway
	err error
}

func (f fakeResolver) For(context.Context, sharedDomain.ID, domain.PaymentProvider, domain.ProviderEnvironment) (services.PaymentGateway, error) {
	return f.gw, f.err
}

type fakeTenantResolver struct {
	tenant  sharedDomain.ID
	payment sharedDomain.ID
	err     error
}

func (f fakeTenantResolver) TenantForPaymentReference(context.Context, string) (sharedDomain.ID, sharedDomain.ID, error) {
	return f.tenant, f.payment, f.err
}

// fakePaymentRepo embeds the interface (unimplemented methods panic if hit) and
// overrides only what ProcessWebhook touches.
type fakePaymentRepo struct {
	domain.PaymentRepository
	payment  *domain.Payment
	updated  *domain.Payment
	getByID  func() (*domain.Payment, error)
}

func (f *fakePaymentRepo) GetByID(context.Context, sharedDomain.ID) (*domain.Payment, error) {
	if f.getByID != nil {
		return f.getByID()
	}
	return f.payment, nil
}
func (f *fakePaymentRepo) Update(_ context.Context, p *domain.Payment) error {
	f.updated = p
	return nil
}
func (f *fakePaymentRepo) UpdateCtx(_ context.Context, p *domain.Payment) error {
	f.updated = p
	return nil
}
func (f *fakePaymentRepo) Create(_ context.Context, p *domain.Payment) error {
	f.payment = p
	return nil
}

// recordingGateway captures the PaymentRequest it received.
type recordingGateway struct {
	got services.PaymentRequest
}

func (r *recordingGateway) ProcessPayment(_ context.Context, req services.PaymentRequest) (*services.PaymentResult, error) {
	r.got = req
	return &services.PaymentResult{ExternalID: "MOCK-approve-x", Status: domain.PaymentStatusPending, Amount: req.Amount}, nil
}
func (r *recordingGateway) RefundPayment(context.Context, string, sharedDomain.Money) (*services.RefundResult, error) {
	return nil, nil
}
func (r *recordingGateway) GetPaymentStatus(context.Context, string) (*services.PaymentStatus, error) {
	return nil, nil
}
func (r *recordingGateway) ValidateWebhook([]byte, string) error { return nil }

func newTestPayment(tenant sharedDomain.ID) *domain.Payment {
	return domain.NewPayment(
		sharedDomain.Money{Amount: 1000, Currency: "XOF"},
		"test",
		sharedDomain.NewID(), sharedDomain.NewID(), tenant,
		domain.PaymentMethodOrangeMoney, string(domain.PaymentProviderOrangeMoney), domain.PaymentTypeRent,
	)
}

func newServiceUnderTest(repo domain.PaymentRepository, resolver services.GatewayResolver, tenant services.WebhookTenantResolver) *services.PaymentService {
	s := services.NewPaymentService(repo, nil, noopLogger{}, nil, nil)
	s.SetWebhookHardening(resolver, tenant, services.DefaultWebhookParsers())
	return s
}

// fakeTxManager runs fn inline with the same ctx — no real transaction.
type fakeTxManager struct{ called bool }

func (f *fakeTxManager) WithinTenantTx(ctx context.Context, _ string, fn func(ctx context.Context) error) error {
	f.called = true
	return fn(ctx)
}

type fakeOutbox struct{ saved []sharedDomain.DomainEvent }

func (f *fakeOutbox) SaveEventCtx(_ context.Context, event sharedDomain.DomainEvent) error {
	f.saved = append(f.saved, event)
	return nil
}

// ─── tests ──────────────────────────────────────────────────────────────────

func TestProcessWebhook_HappyPath_ResolvesTenantValidatesAndUpdates(t *testing.T) {
	tenant := sharedDomain.NewID()
	payment := newTestPayment(tenant)
	repo := &fakePaymentRepo{payment: payment}
	svc := newServiceUnderTest(repo, fakeResolver{gw: stubGateway{}}, fakeTenantResolver{tenant: tenant, payment: payment.ID})

	body := []byte(`{"reference":"PAY-123","transaction_id":"OM-999","status":"completed"}`)
	ev, err := svc.ProcessWebhook(context.Background(), string(domain.PaymentProviderMock), body, "sig")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ev.TenantID != tenant {
		t.Fatalf("event tenant = %v, want %v", ev.TenantID, tenant)
	}
	if ev.UpdatedStatus != domain.PaymentStatusCompleted {
		t.Fatalf("updated status = %q, want completed", ev.UpdatedStatus)
	}
	if repo.updated == nil || repo.updated.Status != domain.PaymentStatusCompleted {
		t.Fatalf("payment was not persisted as completed: %+v", repo.updated)
	}
	if repo.updated.ExternalReference != "OM-999" {
		t.Fatalf("provider txn id not recorded: %q", repo.updated.ExternalReference)
	}
}

func TestProcessWebhook_SettleThenPost_EmitsEventInTx(t *testing.T) {
	tenant := sharedDomain.NewID()
	payment := newTestPayment(tenant)
	repo := &fakePaymentRepo{payment: payment}
	svc := newServiceUnderTest(repo, fakeResolver{gw: stubGateway{}}, fakeTenantResolver{tenant: tenant, payment: payment.ID})

	tx := &fakeTxManager{}
	ob := &fakeOutbox{}
	svc.WithSettlement(tx, ob)

	body := []byte(`{"reference":"PAY-1","transaction_id":"OM-1","status":"completed"}`)
	_, err := svc.ProcessWebhook(context.Background(), string(domain.PaymentProviderMock), body, "sig")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !tx.called {
		t.Fatalf("settle-then-post must run inside WithinTenantTx")
	}
	if len(ob.saved) != 1 {
		t.Fatalf("expected exactly one settlement event, got %d", len(ob.saved))
	}
	if ob.saved[0].GetEventType() != "payment.completed" {
		t.Fatalf("expected payment.completed event, got %q", ob.saved[0].GetEventType())
	}
	if repo.updated == nil || repo.updated.Status != domain.PaymentStatusCompleted {
		t.Fatalf("payment not persisted as completed in the tx")
	}
}

func TestProcessWebhook_Pending_EmitsNoSettlementEvent(t *testing.T) {
	tenant := sharedDomain.NewID()
	payment := newTestPayment(tenant)
	repo := &fakePaymentRepo{payment: payment}
	svc := newServiceUnderTest(repo, fakeResolver{gw: stubGateway{}}, fakeTenantResolver{tenant: tenant, payment: payment.ID})

	tx := &fakeTxManager{}
	ob := &fakeOutbox{}
	svc.WithSettlement(tx, ob)

	// pending status must NOT settle-then-post (no money recognized before settlement)
	body := []byte(`{"reference":"PAY-2","transaction_id":"OM-2","status":"pending"}`)
	_, err := svc.ProcessWebhook(context.Background(), string(domain.PaymentProviderMock), body, "sig")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tx.called {
		t.Fatalf("pending webhook must NOT open the settlement tx")
	}
	if len(ob.saved) != 0 {
		t.Fatalf("pending webhook must emit no settlement event, got %d", len(ob.saved))
	}
}

func TestProcessWebhook_UnsupportedProvider(t *testing.T) {
	svc := newServiceUnderTest(&fakePaymentRepo{}, fakeResolver{gw: stubGateway{}}, fakeTenantResolver{})
	_, err := svc.ProcessWebhook(context.Background(), "definitely-not-a-provider", []byte(`{}`), "sig")
	assertDomainErr(t, err, "unsupported_webhook_provider")
}

func TestProcessWebhook_NoReference(t *testing.T) {
	svc := newServiceUnderTest(&fakePaymentRepo{}, fakeResolver{gw: stubGateway{}}, fakeTenantResolver{})
	_, err := svc.ProcessWebhook(context.Background(), string(domain.PaymentProviderMock), []byte(`{"status":"completed"}`), "sig")
	assertDomainErr(t, err, "payment_not_found")
}

func TestProcessWebhook_TenantNotFound(t *testing.T) {
	svc := newServiceUnderTest(&fakePaymentRepo{}, fakeResolver{gw: stubGateway{}},
		fakeTenantResolver{err: sharedDomain.NewDomainError("x", "not found")})
	_, err := svc.ProcessWebhook(context.Background(), string(domain.PaymentProviderMock),
		[]byte(`{"reference":"PAY-404","status":"completed"}`), "sig")
	assertDomainErr(t, err, "payment_not_found")
}

func TestProcessWebhook_InvalidSignature_NoStateChange(t *testing.T) {
	tenant := sharedDomain.NewID()
	payment := newTestPayment(tenant)
	repo := &fakePaymentRepo{payment: payment}
	svc := newServiceUnderTest(repo,
		fakeResolver{gw: stubGateway{validateErr: sharedDomain.NewDomainError("bad", "bad sig")}},
		fakeTenantResolver{tenant: tenant, payment: payment.ID})

	_, err := svc.ProcessWebhook(context.Background(), string(domain.PaymentProviderMock),
		[]byte(`{"reference":"PAY-1","status":"completed"}`), "sig")
	assertDomainErr(t, err, "webhook_verification_failed")
	if repo.updated != nil {
		t.Fatalf("payment must NOT be updated when signature is invalid")
	}
}

// ─── InitiatePayment routing (P1-2) ──────────────────────────────────────────

func TestInitiatePayment_MomoRoutesThroughResolver_PassesReference(t *testing.T) {
	tenant := sharedDomain.NewID()
	repo := &fakePaymentRepo{}
	rec := &recordingGateway{}
	svc := services.NewPaymentService(repo, nil, noopLogger{}, nil, nil)
	// Momo provider → resolved per-tenant (not the legacy registry).
	svc.SetWebhookHardening(fakeResolver{gw: rec}, fakeTenantResolver{}, services.DefaultWebhookParsers())

	_, err := svc.InitiatePayment(context.Background(), services.InitiatePaymentRequest{
		Amount:        sharedDomain.Money{Amount: 5000, Currency: "XOF"},
		Description:   "rent",
		Provider:      string(domain.PaymentProviderMock),
		PaymentMethod: domain.PaymentMethodOrangeMoney,
		PaymentType:   domain.PaymentTypeRent,
		Payer:         domain.PayerInfo{Phone: "+221771234567", Email: "payer@example.com"},
	}, tenant, sharedDomain.NewID())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.got.Provider != string(domain.PaymentProviderMock) {
		t.Fatalf("gateway not invoked for momo provider: %+v", rec.got)
	}
	if rec.got.Reference == "" {
		t.Fatalf("PaymentReference must be passed to the gateway for webhook→tenant resolution")
	}
	if repo.payment == nil || rec.got.Reference != repo.payment.PaymentReference {
		t.Fatalf("gateway reference %q must equal the payment reference %q", rec.got.Reference, repo.payment.PaymentReference)
	}
}

// ─── ReconcileStuckPayment (P0-4) ────────────────────────────────────────────

func newReconcileService(repo domain.PaymentRepository, gw services.PaymentGateway) *services.PaymentService {
	s := services.NewPaymentService(repo, nil, noopLogger{}, nil, nil)
	// Wire the resolver so webhookGatewayFor resolves the (per-tenant) gateway.
	s.SetWebhookHardening(fakeResolver{gw: gw}, fakeTenantResolver{}, services.DefaultWebhookParsers())
	return s
}

func TestReconcileStuckPayment_ProviderCompleted_Settles(t *testing.T) {
	tenant := sharedDomain.NewID()
	p := newTestPayment(tenant)
	p.ExternalReference = "OM-1"
	repo := &fakePaymentRepo{payment: p}
	gw := stubGateway{statusResult: &services.PaymentStatus{Status: domain.PaymentStatusCompleted}}
	svc := newReconcileService(repo, gw)

	err := svc.ReconcileStuckPayment(context.Background(), p.ID, tenant, string(domain.PaymentProviderOrangeMoney), time.Now().Add(-24*time.Hour))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.updated == nil || repo.updated.Status != domain.PaymentStatusCompleted {
		t.Fatalf("expected payment settled to completed, got %+v", repo.updated)
	}
}

func TestReconcileStuckPayment_ProviderFailed(t *testing.T) {
	tenant := sharedDomain.NewID()
	p := newTestPayment(tenant)
	p.ExternalReference = "OM-2"
	repo := &fakePaymentRepo{payment: p}
	gw := stubGateway{statusResult: &services.PaymentStatus{Status: domain.PaymentStatusFailed}}
	svc := newReconcileService(repo, gw)

	if err := svc.ReconcileStuckPayment(context.Background(), p.ID, tenant, string(domain.PaymentProviderOrangeMoney), time.Now().Add(-24*time.Hour)); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.updated == nil || repo.updated.Status != domain.PaymentStatusFailed {
		t.Fatalf("expected failed, got %+v", repo.updated)
	}
}

func TestReconcileStuckPayment_StillPending_ExpiresWhenOld(t *testing.T) {
	tenant := sharedDomain.NewID()
	p := newTestPayment(tenant)
	p.ExternalReference = "OM-3"
	p.InitiatedAt = time.Now().Add(-48 * time.Hour)
	repo := &fakePaymentRepo{payment: p}
	// provider still says pending → age check kicks in
	gw := stubGateway{statusResult: &services.PaymentStatus{Status: domain.PaymentStatusPending}}
	svc := newReconcileService(repo, gw)

	if err := svc.ReconcileStuckPayment(context.Background(), p.ID, tenant, string(domain.PaymentProviderOrangeMoney), time.Now().Add(-24*time.Hour)); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.updated == nil || repo.updated.Status != domain.PaymentStatusExpired {
		t.Fatalf("expected expired, got %+v", repo.updated)
	}
}

func TestReconcileStuckPayment_StillPending_NoopWhenYoung(t *testing.T) {
	tenant := sharedDomain.NewID()
	p := newTestPayment(tenant) // InitiatedAt = now
	p.ExternalReference = "OM-4"
	repo := &fakePaymentRepo{payment: p}
	gw := stubGateway{statusResult: &services.PaymentStatus{Status: domain.PaymentStatusPending}}
	svc := newReconcileService(repo, gw)

	if err := svc.ReconcileStuckPayment(context.Background(), p.ID, tenant, string(domain.PaymentProviderOrangeMoney), time.Now().Add(-24*time.Hour)); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.updated != nil {
		t.Fatalf("young pending payment must be left untouched, got %+v", repo.updated)
	}
}

func TestReconcileStuckPayment_AlreadyTerminal_Noop(t *testing.T) {
	tenant := sharedDomain.NewID()
	p := newTestPayment(tenant)
	_ = p.UpdateStatus(domain.PaymentStatusCompleted, nil, "", "")
	repo := &fakePaymentRepo{payment: p}
	svc := newReconcileService(repo, stubGateway{})

	if err := svc.ReconcileStuckPayment(context.Background(), p.ID, tenant, string(domain.PaymentProviderOrangeMoney), time.Now()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.updated != nil {
		t.Fatalf("terminal payment must be a no-op, got %+v", repo.updated)
	}
}

func assertDomainErr(t *testing.T, err error, wantType string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error of type %q, got nil", wantType)
	}
	de, ok := err.(*sharedDomain.DomainError)
	if !ok {
		t.Fatalf("expected *DomainError, got %T: %v", err, err)
	}
	if de.Type != wantType {
		t.Fatalf("error type = %q, want %q", de.Type, wantType)
	}
}

// ─── generic parser ──────────────────────────────────────────────────────────

func TestGenericWebhookParser(t *testing.T) {
	p := services.NewGenericWebhookParser()

	res, err := p.Parse([]byte(`{"reference":"PAY-7","transaction_id":"OM-1","status":"success"}`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Reference != "PAY-7" || res.ProviderTxnID != "OM-1" {
		t.Fatalf("parse extracted wrong ids: %+v", res)
	}
	if res.Status != domain.PaymentStatusCompleted {
		t.Fatalf("status = %q, want completed", res.Status)
	}

	// unknown status → no status change
	res, err = p.Parse([]byte(`{"reference":"PAY-8","status":"weird"}`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Status != "" {
		t.Fatalf("unknown status should map to empty, got %q", res.Status)
	}

	// invalid JSON → error
	if _, err := p.Parse([]byte(`not json`)); err == nil {
		t.Fatalf("expected error for invalid JSON")
	}
}
