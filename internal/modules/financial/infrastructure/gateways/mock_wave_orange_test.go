package gateways

import (
	"context"
	"testing"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

func TestMockWave_LifecycleAndSignature(t *testing.T) {
	g := NewMockWaveGateway(MockWaveConfig{WebhookSecret: "wsec", BaseURL: "https://wave.test"}, nil)

	res, err := g.ProcessPayment(context.Background(), services.PaymentRequest{
		PayerPhone: "+221771234567", Reference: "PAY-1",
		Amount: sharedDomain.Money{Amount: 1000, Currency: "XOF"},
	})
	if err != nil {
		t.Fatalf("process: %v", err)
	}
	if res.Status != domain.PaymentStatusPending {
		t.Fatalf("expected pending, got %q", res.Status)
	}
	if res.RedirectURL == "" {
		t.Fatalf("Wave must return a launch URL (RedirectURL)")
	}
	// approve MSISDN → GetPaymentStatus resolves completed
	st, _ := g.GetPaymentStatus(context.Background(), res.ExternalID)
	if st.Status != domain.PaymentStatusCompleted {
		t.Fatalf("approve outcome should resolve completed, got %q", st.Status)
	}
	// signed callback validates via Wave-Signature
	payload, sigHeader := g.buildWaveCallback("PAY-1", res.ExternalID, domain.PaymentStatusCompleted)
	if err := g.ValidateWebhook(payload, sigHeader); err != nil {
		t.Fatalf("Wave callback must validate its own signature: %v", err)
	}
	if err := g.ValidateWebhook(payload, "t=1,v1=deadbeef"); err == nil {
		t.Fatalf("bad Wave signature must be rejected")
	}
}

func TestMockWave_DeclineAndTimeout(t *testing.T) {
	g := NewMockWaveGateway(MockWaveConfig{WebhookSecret: "s"}, nil)
	decline, _ := g.ProcessPayment(context.Background(), services.PaymentRequest{PayerPhone: "+221770000000", Reference: "R"})
	if st, _ := g.GetPaymentStatus(context.Background(), decline.ExternalID); st.Status != domain.PaymentStatusFailed {
		t.Fatalf("…0000 should decline → failed, got %q", st.Status)
	}
	timeout, _ := g.ProcessPayment(context.Background(), services.PaymentRequest{PayerPhone: "+221779999999", Reference: "R"})
	if st, _ := g.GetPaymentStatus(context.Background(), timeout.ExternalID); st.Status != domain.PaymentStatusPending {
		t.Fatalf("…9999 should time out → pending, got %q", st.Status)
	}
}

func TestMockOrange_LifecycleAndSignature(t *testing.T) {
	g := NewMockOrangeGateway(MockOrangeConfig{WebhookSecret: "osec", BaseURL: "https://om.test"}, nil)

	res, err := g.ProcessPayment(context.Background(), services.PaymentRequest{
		PayerPhone: "+221771234567", Reference: "ORD-1",
		Amount: sharedDomain.Money{Amount: 2000, Currency: "XOF"},
	})
	if err != nil {
		t.Fatalf("process: %v", err)
	}
	if res.RedirectURL == "" || res.PaymentData["notif_token"] == nil {
		t.Fatalf("Orange must return a payment_url + notif_token: %+v", res)
	}
	st, _ := g.GetPaymentStatus(context.Background(), res.ExternalID)
	if st.Status != domain.PaymentStatusCompleted {
		t.Fatalf("approve outcome should resolve completed, got %q", st.Status)
	}
	payload, sig := g.buildNotif("ORD-1", res.ExternalID, "nt", domain.PaymentStatusCompleted)
	if err := g.ValidateWebhook(payload, sig); err != nil {
		t.Fatalf("Orange notif must validate: %v", err)
	}
	if err := g.ValidateWebhook(payload, "nope"); err == nil {
		t.Fatalf("bad Orange signature must be rejected")
	}
}

func TestWaveOrangeFactories_MockSelection(t *testing.T) {
	// Interface conformance.
	var _ services.PaymentGateway = NewMockWaveGateway(MockWaveConfig{}, nil)
	var _ services.PaymentGateway = NewMockOrangeGateway(MockOrangeConfig{}, nil)

	mockDeps := AdapterDeps{MockProviders: map[domain.PaymentProvider]bool{
		domain.PaymentProviderWave:        true,
		domain.PaymentProviderOrangeMoney: true,
	}}
	if gw, err := WaveAdapterFactory(ProviderConfig{}, mockDeps); err != nil || gw == nil {
		t.Fatalf("wave mock factory: gw=%v err=%v", gw, err)
	}
	if gw, err := OrangeMoneyAdapterFactory(ProviderConfig{}, mockDeps); err != nil || gw == nil {
		t.Fatalf("orange mock factory: gw=%v err=%v", gw, err)
	}

	// Without the mock flag: Wave has no real adapter yet (error); Orange returns real.
	if _, err := WaveAdapterFactory(ProviderConfig{}, AdapterDeps{}); err == nil {
		t.Fatalf("wave without mock must error (no real adapter yet)")
	}
	if gw, err := OrangeMoneyAdapterFactory(ProviderConfig{}, AdapterDeps{}); err != nil || gw == nil {
		t.Fatalf("orange without mock must return the real adapter: gw=%v err=%v", gw, err)
	}

	// Registered in the default factory map.
	f := DefaultAdapterFactories()
	for _, p := range []domain.PaymentProvider{domain.PaymentProviderWave, domain.PaymentProviderOrangeMoney, domain.PaymentProviderMock} {
		if _, ok := f[p]; !ok {
			t.Fatalf("provider %q must be in DefaultAdapterFactories", p)
		}
	}
}
