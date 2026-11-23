package services_test

import (
	"context"
	"testing"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// PI-SPI webhooks are batches and only a cue: the status applied is the one the
// gateway reads back, never one carried in the body.

func newPISPIPayment(tenant sharedDomain.ID) *domain.Payment {
	p := domain.NewPayment(
		sharedDomain.Money{Amount: 50000, Currency: "XOF"},
		"rent",
		sharedDomain.NewID(), sharedDomain.NewID(), tenant,
		domain.PaymentMethodPISPI, string(domain.PaymentProviderPISPI), domain.PaymentTypeRent,
	)
	p.ExternalReference = p.PaymentReference
	return p
}

func TestPISPIWebhookParser_ParsesEveryEventAsReadBack(t *testing.T) {
	parser := services.NewPISPIWebhookParser().(services.BatchWebhookParser)
	results, err := parser.ParseBatch([]byte(`{"data":[
		{"evCode":"DEMANDE_PAIEMENT_STATUT","txId":"PAY_1","end2endId":"E2E1"},
		{"evCode":"DEMANDE_PAIEMENT_STATUT","txId":"PAY_2","end2endId":"E2E2","statut":"IRREVOCABLE"}]}`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("want 2 events, got %d", len(results))
	}
	for i, r := range results {
		if !r.ReadBack {
			t.Errorf("event %d: ReadBack must be set", i)
		}
		if r.Status != "" {
			t.Errorf("event %d: the webhook status must not be trusted, got %q", i, r.Status)
		}
		if r.ProviderTxnID != "" {
			t.Errorf("event %d: end2endId must not replace the external reference", i)
		}
	}
	if results[1].Reference != "PAY_2" {
		t.Fatalf("reference = %q, want PAY_2", results[1].Reference)
	}
	if _, err := parser.ParseBatch([]byte(`{"data":[]}`)); err == nil {
		t.Fatalf("an empty batch must be rejected")
	}
}

func TestProcessWebhook_PISPI_SettlesFromReadBack(t *testing.T) {
	tenant := sharedDomain.NewID()
	payment := newPISPIPayment(tenant)
	repo := &fakePaymentRepo{payment: payment}
	gw := stubGateway{statusResult: &services.PaymentStatus{Status: domain.PaymentStatusCompleted}}
	svc := newServiceUnderTest(repo, fakeResolver{gw: gw}, fakeTenantResolver{tenant: tenant, payment: payment.ID})
	tx, ob := &fakeTxManager{}, &fakeOutbox{}
	svc.WithSettlement(tx, ob)

	body := []byte(`{"data":[{"evCode":"X","txId":"` + payment.PaymentReference + `","end2endId":"E2E9"}]}`)
	ev, err := svc.ProcessWebhook(context.Background(), string(domain.PaymentProviderPISPI), body, "sig")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ev.UpdatedStatus != domain.PaymentStatusCompleted {
		t.Fatalf("updated status = %q, want completed", ev.UpdatedStatus)
	}
	if len(ob.saved) != 1 || ob.saved[0].GetEventType() != "payment.completed" {
		t.Fatalf("expected one payment.completed settlement event, got %d", len(ob.saved))
	}
	if repo.updated.ExternalReference != payment.PaymentReference {
		t.Fatalf("external reference must stay the txId, got %q", repo.updated.ExternalReference)
	}
}

func TestProcessWebhook_PISPI_PendingReadBackChangesNothing(t *testing.T) {
	tenant := sharedDomain.NewID()
	payment := newPISPIPayment(tenant)
	repo := &fakePaymentRepo{payment: payment}
	// The body claims success; the provider still says pending.
	gw := stubGateway{statusResult: &services.PaymentStatus{Status: domain.PaymentStatusProcessing}}
	svc := newServiceUnderTest(repo, fakeResolver{gw: gw}, fakeTenantResolver{tenant: tenant, payment: payment.ID})
	ob := &fakeOutbox{}
	svc.WithSettlement(&fakeTxManager{}, ob)

	body := []byte(`{"data":[{"txId":"` + payment.PaymentReference + `","statut":"IRREVOCABLE"}]}`)
	if _, err := svc.ProcessWebhook(context.Background(), string(domain.PaymentProviderPISPI), body, "sig"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ob.saved) != 0 {
		t.Fatalf("a pending read-back must not settle")
	}
	if repo.updated != nil && repo.updated.Status == domain.PaymentStatusCompleted {
		t.Fatalf("payment must not be completed")
	}
}

func TestProcessWebhook_PISPI_RejectedReadBackFails(t *testing.T) {
	tenant := sharedDomain.NewID()
	payment := newPISPIPayment(tenant)
	repo := &fakePaymentRepo{payment: payment}
	gw := stubGateway{statusResult: &services.PaymentStatus{Status: domain.PaymentStatusFailed, FailureReason: "pispi_request_rejected"}}
	svc := newServiceUnderTest(repo, fakeResolver{gw: gw}, fakeTenantResolver{tenant: tenant, payment: payment.ID})

	body := []byte(`{"data":[{"txId":"` + payment.PaymentReference + `"}]}`)
	ev, err := svc.ProcessWebhook(context.Background(), string(domain.PaymentProviderPISPI), body, "sig")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ev.UpdatedStatus != domain.PaymentStatusFailed || repo.updated.FailureReason != "pispi_request_rejected" {
		t.Fatalf("want failed with reason, got %q / %q", ev.UpdatedStatus, repo.updated.FailureReason)
	}
}

func TestProcessWebhook_PISPI_UnknownReferenceIsAcknowledged(t *testing.T) {
	repo := &fakePaymentRepo{}
	svc := newServiceUnderTest(repo, fakeResolver{gw: stubGateway{}},
		fakeTenantResolver{err: domain.ErrProviderNotConfigured})

	ev, err := svc.ProcessWebhook(context.Background(), string(domain.PaymentProviderPISPI),
		[]byte(`{"data":[{"txId":"PAY_UNKNOWN"}]}`), "sig")
	if err != nil {
		t.Fatalf("an unknown txId must be acknowledged, got error %v", err)
	}
	if ev.Processed {
		t.Fatalf("nothing was processed")
	}
}

func TestProcessWebhook_PISPI_BadSignatureRejected(t *testing.T) {
	tenant := sharedDomain.NewID()
	payment := newPISPIPayment(tenant)
	repo := &fakePaymentRepo{payment: payment}
	gw := stubGateway{validateErr: context.Canceled, statusResult: &services.PaymentStatus{Status: domain.PaymentStatusCompleted}}
	svc := newServiceUnderTest(repo, fakeResolver{gw: gw}, fakeTenantResolver{tenant: tenant, payment: payment.ID})

	_, err := svc.ProcessWebhook(context.Background(), string(domain.PaymentProviderPISPI),
		[]byte(`{"data":[{"txId":"`+payment.PaymentReference+`"}]}`), "bad")
	de, ok := err.(*sharedDomain.DomainError)
	if !ok || de.Type != "webhook_verification_failed" {
		t.Fatalf("want webhook_verification_failed, got %v", err)
	}
	if repo.updated != nil {
		t.Fatalf("nothing may change before the signature is verified")
	}
}

func TestProcessWebhook_PISPI_AlreadySettledIsLeftAlone(t *testing.T) {
	tenant := sharedDomain.NewID()
	payment := newPISPIPayment(tenant)
	payment.Status = domain.PaymentStatusCompleted
	repo := &fakePaymentRepo{payment: payment}
	gw := stubGateway{statusResult: &services.PaymentStatus{Status: domain.PaymentStatusCompleted}}
	svc := newServiceUnderTest(repo, fakeResolver{gw: gw}, fakeTenantResolver{tenant: tenant, payment: payment.ID})
	ob := &fakeOutbox{}
	svc.WithSettlement(&fakeTxManager{}, ob)

	if _, err := svc.ProcessWebhook(context.Background(), string(domain.PaymentProviderPISPI),
		[]byte(`{"data":[{"txId":"`+payment.PaymentReference+`"}]}`), "sig"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ob.saved) != 0 || repo.updated != nil {
		t.Fatalf("a settled payment must not be settled again")
	}
}
