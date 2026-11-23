package gateways

import (
	"context"
	"sync"
	"testing"

	"maagi/internal/modules/financial/application/services"
	sharedDomain "maagi/internal/shared/domain"
)

func TestMockPendingConfirmation_FireRunsOnce(t *testing.T) {
	var n int
	ArmMockConfirmation("tok-1", func() { n++ })

	if !FireMockConfirmation("tok-1") {
		t.Fatal("Fire must return true for an armed token")
	}
	if n != 1 {
		t.Fatalf("callback must run exactly once, ran %d", n)
	}
	// Second fire: already consumed → false, no extra run.
	if FireMockConfirmation("tok-1") {
		t.Fatal("Fire must return false once consumed")
	}
	if n != 1 {
		t.Fatalf("callback must not run again, ran %d", n)
	}
}

func TestMockPendingConfirmation_DropPreventsFire(t *testing.T) {
	var n int
	ArmMockConfirmation("tok-2", func() { n++ })
	DropMockConfirmation("tok-2")
	if FireMockConfirmation("tok-2") {
		t.Fatal("dropped token must not fire")
	}
	if n != 0 {
		t.Fatalf("dropped callback must never run, ran %d", n)
	}
}

// captureHTTP records outbound requests so a test can assert whether the mock
// gateway emitted its settling webhook.
type captureHTTP struct {
	mu    sync.Mutex
	calls int
}

func (c *captureHTTP) Request(_ context.Context, _, _ string, _ []byte, _ map[string]string) ([]byte, error) {
	c.mu.Lock()
	c.calls++
	c.mu.Unlock()
	return []byte("{}"), nil
}

func (c *captureHTTP) count() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.calls
}

// TestMockWave_DefersSettlementUntilConfirm proves the fix for the cancel bug:
// ProcessPayment must NOT emit the settling webhook eagerly; it only fires when
// the checkout page confirms (FireMockConfirmation). An abandoned/cancelled
// checkout (no Fire) never settles.
func TestMockWave_DefersSettlementUntilConfirm(t *testing.T) {
	http := &captureHTTP{}
	g := NewMockWaveGateway(MockWaveConfig{
		WebhookSecret:   "wsec",
		BaseURL:         "https://wave.test",
		CallbackBaseURL: "http://localhost:8080",
		HTTPClient:      http,
	}, nil)

	res, err := g.ProcessPayment(context.Background(), services.PaymentRequest{
		PayerPhone: "+221771234567", Reference: "PAY-DEFER",
		Amount: sharedDomain.Money{Amount: 1000, Currency: "XOF"},
	})
	if err != nil {
		t.Fatalf("process: %v", err)
	}
	if http.count() != 0 {
		t.Fatalf("settlement must NOT be emitted at initiation, got %d POSTs", http.count())
	}

	// Renter clicks "Pay" → the checkout page fires the armed confirmation.
	if !FireMockConfirmation(res.ExternalID) {
		t.Fatalf("a confirmation must be armed for the checkout session")
	}
	if http.count() != 1 {
		t.Fatalf("confirm must emit exactly one settling webhook, got %d", http.count())
	}
}
