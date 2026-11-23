package gateways

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// mock_pispi_gateway.go — a MOCK of the PI-SPI API Business, faithful to its
// request-to-pay shape so the renter flow, the batch webhook parser and the
// read-back are exercised before sandbox access (PI-SPI proposal, increment 1).
//
// Mirrors the API Business:
//   - POST /demandes-paiements with txId = our payment reference → INITIE
//   - the payer approves or declines in their own banking app; here a dev-only
//     page (MockPISPIApprovalPath) plays that app
//   - webhook {"data":[{"evCode","txId","end2endId"}]}, signed X-Signature =
//     hex HMAC-SHA256(raw body); only a cue — the service re-reads the request
//   - GET /demandes-paiements/{txId} → INITIE | IRREVOCABLE | REJETE | ANNULE
//
// The mock keeps request state in process memory: after an API restart an
// unanswered request reads as pending and the reconciliation sweeper expires it.
// Going live = drop `pispi` from MOMO_MOCK_PROVIDERS once the real adapter exists.

// MockPISPIApprovalPath is where the dev-only "banking app" approval page is
// served (cmd/api/bootstrap/modules/momo_mock_checkout.go): <base>/<txId>.
const MockPISPIApprovalPath = "/pispi-app"

const (
	pispiWebhookPath = "/api/v1/payments/webhooks/pispi"
	// pispiMockEventCode is the event code the mock sends. The real codes are to
	// be confirmed on the sandbox (PI-SPI proposal §13.4); the parser does not
	// depend on them because the status is always read back.
	pispiMockEventCode = "DEMANDE_PAIEMENT_STATUT"
	// mockPISPIDeclineSuffix keys the armed "decline" action next to the approve one.
	mockPISPIDeclineSuffix = ":decline"
)

// mockPISPIRequests is the mock's request store: txId → PI-SPI status.
var mockPISPIRequests = struct {
	sync.Mutex
	m map[string]string
}{m: map[string]string{}}

func setMockPISPIStatus(txID, status string) {
	mockPISPIRequests.Lock()
	mockPISPIRequests.m[txID] = status
	mockPISPIRequests.Unlock()
}

func mockPISPIStatus(txID string) (string, bool) {
	mockPISPIRequests.Lock()
	defer mockPISPIRequests.Unlock()
	s, ok := mockPISPIRequests.m[txID]
	return s, ok
}

// MockPISPIConfig configures the mock PI-SPI gateway (from a tenant's `pispi` credential).
type MockPISPIConfig struct {
	PayeeAlias      string // the agency's SHID alias (credential merchant_id)
	WebhookSecret   string
	BaseURL         string // where the mock approval page is served (dev: this API)
	CallbackBaseURL string // our own base URL the mock posts its webhook to
	HTTPClient      sharedDomain.HTTPClient
}

// MockPISPIGateway is the mock PI-SPI adapter.
type MockPISPIGateway struct {
	cfg    MockPISPIConfig
	logger sharedDomain.Logger
}

// NewMockPISPIGateway builds the mock PI-SPI gateway.
func NewMockPISPIGateway(cfg MockPISPIConfig, logger sharedDomain.Logger) *MockPISPIGateway {
	return &MockPISPIGateway{cfg: cfg, logger: logger}
}

// ProcessPayment creates the request to pay. It returns processing with no
// redirect: the payer approves in their own app. The dev-only approval page URL
// is returned in PaymentData (mock_approval_url) for the portal to link to.
func (g *MockPISPIGateway) ProcessPayment(ctx context.Context, request services.PaymentRequest) (*services.PaymentResult, error) {
	txID := request.Reference
	if txID == "" {
		return nil, fmt.Errorf("PI-SPI request needs our payment reference as txId")
	}
	if request.PayerAlias == "" {
		return nil, fmt.Errorf("PI-SPI request needs the payer alias")
	}
	if !strings.EqualFold(request.Amount.Currency, "XOF") {
		return nil, fmt.Errorf("PI-SPI only settles XOF, got %s", request.Amount.Currency)
	}
	setMockPISPIStatus(txID, pispiStatusInitie)

	if g.cfg.CallbackBaseURL != "" && g.cfg.HTTPClient != nil {
		ArmMockConfirmation(txID, func() {
			setMockPISPIStatus(txID, pispiStatusIrrevocable)
			g.emitWebhook(txID)
		})
		ArmMockConfirmation(txID+mockPISPIDeclineSuffix, func() {
			setMockPISPIStatus(txID, pispiStatusRejete)
			g.emitWebhook(txID)
		})
	}

	approvalURL := strings.TrimRight(g.cfg.BaseURL, "/") + MockPISPIApprovalPath + "/" + txID +
		mockCheckoutQuery(request.Amount, txID)
	if g.logger != nil {
		g.logger.Info("Mock PI-SPI request to pay created",
			sharedDomain.Field{Key: "tx_id", Value: txID},
			sharedDomain.Field{Key: "payer_alias", Value: request.PayerAlias},
		)
	}
	return &services.PaymentResult{
		ExternalID: txID,
		Status:     domain.PaymentStatusProcessing,
		Amount:     request.Amount,
		PaymentData: map[string]interface{}{
			"pispi_status":      pispiStatusInitie,
			"payer_alias":       request.PayerAlias,
			"payee_alias":       g.cfg.PayeeAlias,
			"mock_approval_url": approvalURL,
		},
	}, nil
}

// GetPaymentStatus reads the request back (GET /demandes-paiements/{txId}). An
// unknown txId reads as pending, like PI-SPI's 404 right after creation.
func (g *MockPISPIGateway) GetPaymentStatus(ctx context.Context, externalID string) (*services.PaymentStatus, error) {
	raw, ok := mockPISPIStatus(externalID)
	if !ok {
		raw = pispiStatusInitie
	}
	st := &services.PaymentStatus{ExternalID: externalID, Status: pispiPaymentStatus(raw)}
	if st.Status == domain.PaymentStatusCompleted || st.Status == domain.PaymentStatusFailed {
		now := time.Now().UTC()
		st.ProcessedAt = &now
	}
	if raw == pispiStatusRejete {
		st.FailureReason = "pispi_request_rejected"
	}
	return st, nil
}

// RefundPayment is not part of request to pay (refunds are push payments, out
// of scope for increment 1).
func (g *MockPISPIGateway) RefundPayment(ctx context.Context, paymentID string, amount sharedDomain.Money) (*services.RefundResult, error) {
	return nil, fmt.Errorf("PI-SPI refunds are not supported yet")
}

// ValidateWebhook checks X-Signature against the raw body with the tenant's secret.
func (g *MockPISPIGateway) ValidateWebhook(payload []byte, signature string) error {
	return validatePISPISignature(g.cfg.WebhookSecret, payload, signature)
}

// TestConnection reports the same steps as the real adapter; the mock has no
// remote side, so only the payee alias is actually checked.
func (g *MockPISPIGateway) TestConnection(ctx context.Context) []services.ConnectionCheck {
	alias := services.ConnectionCheck{Step: "payee_alias", OK: true}
	if strings.TrimSpace(g.cfg.PayeeAlias) == "" {
		alias = services.ConnectionCheck{Step: "payee_alias", Code: services.ConnectionCodeMisconfigured,
			Detail: "the agency payee alias is not set"}
	}
	return []services.ConnectionCheck{{Step: "token", OK: true}, {Step: "api", OK: true}, alias}
}

// buildWebhook builds the PI-SPI-shaped batch webhook body and its signature.
func (g *MockPISPIGateway) buildWebhook(txID string) (payload []byte, signature string) {
	payload, _ = json.Marshal(map[string]interface{}{
		"data": []map[string]interface{}{{
			"evCode":    pispiMockEventCode,
			"txId":      txID,
			"end2endId": "E2E" + strings.ReplaceAll(sharedDomain.NewID().String(), "-", "")[:24],
		}},
	})
	return payload, signPISPI(g.cfg.WebhookSecret, payload)
}

func (g *MockPISPIGateway) emitWebhook(txID string) {
	payload, signature := g.buildWebhook(txID)
	url := strings.TrimRight(g.cfg.CallbackBaseURL, "/") + pispiWebhookPath
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := g.cfg.HTTPClient.Request(ctx, "POST", url, payload, map[string]string{
		"Content-Type": "application/json",
		"X-Signature":  signature,
	}); err != nil && g.logger != nil {
		g.logger.Warn("Mock PI-SPI webhook failed",
			sharedDomain.Field{Key: "tx_id", Value: txID},
			sharedDomain.Field{Key: "error", Value: err.Error()},
		)
	}
}

// ConfirmMockPISPI plays the payer approving (approve=true) or declining the
// request in their banking app. Returns false when nothing was pending.
func ConfirmMockPISPI(txID string, approve bool) bool {
	if approve {
		DropMockConfirmation(txID + mockPISPIDeclineSuffix)
		return FireMockConfirmation(txID)
	}
	DropMockConfirmation(txID)
	return FireMockConfirmation(txID + mockPISPIDeclineSuffix)
}
