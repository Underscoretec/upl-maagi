package gateways

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// capturingClient records the webhook the mock posts.
type capturingClient struct {
	mu      sync.Mutex
	url     string
	body    []byte
	headers map[string]string
}

func (c *capturingClient) Request(_ context.Context, _ string, url string, body []byte, headers map[string]string) ([]byte, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.url, c.body, c.headers = url, body, headers
	return nil, nil
}

func pispiRequest(ref string) services.PaymentRequest {
	return services.PaymentRequest{
		Reference:  ref,
		PayerAlias: "3fa85f64-5717-4562-b3fc-2c963f66afa6",
		Amount:     sharedDomain.Money{Amount: 75000, Currency: "XOF"},
	}
}

func TestMockPISPI_RequestToPayLifecycle(t *testing.T) {
	client := &capturingClient{}
	g := NewMockPISPIGateway(MockPISPIConfig{
		PayeeAlias: "agency-shid", WebhookSecret: "wsec", BaseURL: "http://api.test",
		CallbackBaseURL: "http://api.test", HTTPClient: client,
	}, nil)
	ref := "PAY_" + sharedDomain.NewID().String()[:8]

	res, err := g.ProcessPayment(context.Background(), pispiRequest(ref))
	if err != nil {
		t.Fatalf("process: %v", err)
	}
	if res.ExternalID != ref || res.Status != domain.PaymentStatusProcessing || res.RedirectURL != "" {
		t.Fatalf("want processing, txId as external id, no redirect: %+v", res)
	}
	if u, _ := res.PaymentData["mock_approval_url"].(string); !strings.Contains(u, MockPISPIApprovalPath+"/"+ref) {
		t.Fatalf("approval url missing: %v", res.PaymentData)
	}
	if st, _ := g.GetPaymentStatus(context.Background(), ref); st.Status != domain.PaymentStatusProcessing {
		t.Fatalf("before approval the read-back must be processing, got %q", st.Status)
	}

	if !ConfirmMockPISPI(ref, true) {
		t.Fatalf("approval had nothing armed")
	}
	if st, _ := g.GetPaymentStatus(context.Background(), ref); st.Status != domain.PaymentStatusCompleted {
		t.Fatalf("after approval the read-back must be completed, got %q", st.Status)
	}
	if ConfirmMockPISPI(ref, false) {
		t.Fatalf("a request can only be answered once")
	}

	// The webhook is PI-SPI shaped, signed, and verifies.
	if !strings.HasSuffix(client.url, "/api/v1/payments/webhooks/pispi") {
		t.Fatalf("webhook url = %q", client.url)
	}
	var body struct {
		Data []map[string]string `json:"data"`
	}
	if err := json.Unmarshal(client.body, &body); err != nil || len(body.Data) != 1 || body.Data[0]["txId"] != ref {
		t.Fatalf("webhook body = %s (%v)", client.body, err)
	}
	if err := g.ValidateWebhook(client.body, client.headers["X-Signature"]); err != nil {
		t.Fatalf("own signature must verify: %v", err)
	}
	if err := g.ValidateWebhook(client.body, "sha256="+client.headers["X-Signature"]); err != nil {
		t.Fatalf("sha256= prefix must be accepted: %v", err)
	}
	if err := g.ValidateWebhook(append(client.body, ' '), client.headers["X-Signature"]); err == nil {
		t.Fatalf("a modified body must fail verification")
	}
}

func TestMockPISPI_Decline(t *testing.T) {
	g := NewMockPISPIGateway(MockPISPIConfig{WebhookSecret: "w", BaseURL: "http://api.test",
		CallbackBaseURL: "http://api.test", HTTPClient: &capturingClient{}}, nil)
	ref := "PAY_" + sharedDomain.NewID().String()[:8]
	if _, err := g.ProcessPayment(context.Background(), pispiRequest(ref)); err != nil {
		t.Fatalf("process: %v", err)
	}
	if !ConfirmMockPISPI(ref, false) {
		t.Fatalf("decline had nothing armed")
	}
	st, _ := g.GetPaymentStatus(context.Background(), ref)
	if st.Status != domain.PaymentStatusFailed || st.FailureReason == "" {
		t.Fatalf("declined request must read back failed with a reason: %+v", st)
	}
}

func TestMockPISPI_RefusesBadRequests(t *testing.T) {
	g := NewMockPISPIGateway(MockPISPIConfig{WebhookSecret: "w"}, nil)
	noAlias := pispiRequest("PAY_X")
	noAlias.PayerAlias = ""
	if _, err := g.ProcessPayment(context.Background(), noAlias); err == nil {
		t.Errorf("a request without payer alias must fail")
	}
	usd := pispiRequest("PAY_Y")
	usd.Amount.Currency = "USD"
	if _, err := g.ProcessPayment(context.Background(), usd); err == nil {
		t.Errorf("PI-SPI settles XOF only")
	}
	if err := g.ValidateWebhook([]byte(`{}`), ""); err == nil {
		t.Errorf("a missing signature must fail")
	}
}

func TestPISPIStatusMapping(t *testing.T) {
	cases := map[string]domain.PaymentStatus{
		"INITIE": domain.PaymentStatusProcessing, "ENVOYE": domain.PaymentStatusProcessing,
		"CONFIRME": domain.PaymentStatusProcessing, "IRREVOCABLE": domain.PaymentStatusCompleted,
		"REJETE": domain.PaymentStatusFailed, "ANNULE": domain.PaymentStatusCancelled,
		"something-new": domain.PaymentStatusProcessing,
	}
	for in, want := range cases {
		if got := pispiPaymentStatus(in); got != want {
			t.Errorf("%s → %q, want %q", in, got, want)
		}
	}
}

func TestPISPIAdapterFactory_MockOrReal(t *testing.T) {
	if _, err := PISPIAdapterFactory(ProviderConfig{}, AdapterDeps{}); err == nil {
		t.Fatalf("the real adapter must refuse an incomplete credential")
	}
	gw, err := PISPIAdapterFactory(ProviderConfig{WebhookSecret: "w"},
		AdapterDeps{MockProviders: map[domain.PaymentProvider]bool{domain.PaymentProviderPISPI: true}})
	if err != nil || gw == nil {
		t.Fatalf("mock mode must build the mock: %v", err)
	}
}
