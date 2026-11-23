package gateways

import (
	"context"
	"strings"
	"testing"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

func mockGW() *MockMomoGateway {
	return NewMockMomoGateway(MockMomoConfig{MerchantID: "M1", WebhookSecret: "s3cr3t"}, nil)
}

func TestMockMomo_ProcessPayment_EncodesOutcomeAndPending(t *testing.T) {
	g := mockGW()
	cases := map[string]mockOutcome{
		"+221771234567": mockOutcomeApprove,
		"+221770000000": mockOutcomeDecline, // ...0000
		"+221779999999": mockOutcomeTimeout, // ...9999
	}
	for phone, want := range cases {
		res, err := g.ProcessPayment(context.Background(), services.PaymentRequest{
			PayerPhone: phone,
			Amount:     sharedDomain.Money{Amount: 1000, Currency: "XOF"},
		})
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", phone, err)
		}
		if res.Status != domain.PaymentStatusPending {
			t.Fatalf("%s: expected pending, got %q", phone, res.Status)
		}
		if got := parseMockOutcome(res.ExternalID); got != want {
			t.Fatalf("%s: external id %q encodes outcome %q, want %q", phone, res.ExternalID, got, want)
		}
	}
}

func TestMockMomo_GetPaymentStatus_ResolvesOutcome(t *testing.T) {
	g := mockGW()
	tests := []struct {
		externalID string
		want       domain.PaymentStatus
	}{
		{"MOCK-approve-abc123", domain.PaymentStatusCompleted},
		{"MOCK-decline-abc123", domain.PaymentStatusFailed},
		{"MOCK-timeout-abc123", domain.PaymentStatusPending},
		{"garbage", domain.PaymentStatusPending}, // unknown → unresolved
	}
	for _, tc := range tests {
		st, err := g.GetPaymentStatus(context.Background(), tc.externalID)
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", tc.externalID, err)
		}
		if st.Status != tc.want {
			t.Fatalf("%s: got %q, want %q", tc.externalID, st.Status, tc.want)
		}
	}
}

func TestMockMomo_ValidateWebhook_HMAC(t *testing.T) {
	g := mockGW()
	payload := []byte(`{"reference":"PAY-1","status":"completed"}`)
	sig := g.Sign(payload)

	if err := g.ValidateWebhook(payload, sig); err != nil {
		t.Fatalf("valid signature rejected: %v", err)
	}
	if err := g.ValidateWebhook(payload, "deadbeef"); err == nil {
		t.Fatalf("bad signature must be rejected")
	}
	// A different secret must not validate.
	other := NewMockMomoGateway(MockMomoConfig{WebhookSecret: "different"}, nil)
	if err := g.ValidateWebhook(payload, other.Sign(payload)); err == nil {
		t.Fatalf("signature from a different secret must be rejected")
	}
}

func TestMockMomo_CallbackPayload_SignedAndParseable(t *testing.T) {
	g := mockGW()
	payload, sig := g.buildCallbackPayload("PAY-1", "MOCK-approve-abc", domain.PaymentStatusCompleted)

	// The mock's own ValidateWebhook must accept the signature it produced.
	if err := g.ValidateWebhook(payload, sig); err != nil {
		t.Fatalf("mock callback signature must validate: %v", err)
	}
	// Body carries the reference (tenant resolution), txn id, and status.
	got := string(payload)
	for _, want := range []string{`"reference":"PAY-1"`, `"transaction_id":"MOCK-approve-abc"`, `"status":"completed"`} {
		if !strings.Contains(got, want) {
			t.Fatalf("payload %q missing %q", got, want)
		}
	}
}

func TestMockMomo_CallbackStatusFor(t *testing.T) {
	if callbackStatusFor(mockOutcomeApprove) != domain.PaymentStatusCompleted {
		t.Fatal("approve → completed")
	}
	if callbackStatusFor(mockOutcomeDecline) != domain.PaymentStatusFailed {
		t.Fatal("decline → failed")
	}
	if callbackStatusFor(mockOutcomeTimeout) != "" {
		t.Fatal("timeout → no callback status")
	}
}

func TestMockMomo_SatisfiesGatewayInterfaceAndFactory(t *testing.T) {
	// Compile-time: *MockMomoGateway must satisfy services.PaymentGateway.
	var _ services.PaymentGateway = mockGW()

	// Factory wired by default.
	if _, ok := DefaultAdapterFactories()[domain.PaymentProviderMock]; !ok {
		t.Fatalf("mock_momo adapter must be wired in DefaultAdapterFactories")
	}
	gw, err := MockMomoAdapterFactory(ProviderConfig{MerchantID: "M1", WebhookSecret: "s"}, AdapterDeps{})
	if err != nil || gw == nil {
		t.Fatalf("factory failed: gw=%v err=%v", gw, err)
	}
}
