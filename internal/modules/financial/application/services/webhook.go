package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// webhook.go — provider-agnostic seams for payment-webhook processing
// (mobile-money Phase 0, P0-2). Declaring these interfaces HERE (not importing the
// gateways/repositories packages) keeps PaymentService free of import cycles: the
// concrete implementations live in infrastructure and are injected via
// SetWebhookHardening.

// GatewayResolver builds a per-tenant PaymentGateway from stored credentials.
// Implemented by infrastructure/gateways.NewGatewayResolver (that package imports
// services, so the interface must live here).
type GatewayResolver interface {
	For(ctx context.Context, tenantID sharedDomain.ID, provider domain.PaymentProvider, environment domain.ProviderEnvironment) (PaymentGateway, error)
}

// WebhookTenantResolver resolves the owning tenant + payment id for a payment
// reference. Webhooks arrive with NO tenant context, so the implementation uses the
// narrow SECURITY DEFINER lookup financial.lookup_payment_tenant_by_reference,
// which bypasses RLS and returns only those two ids.
type WebhookTenantResolver interface {
	TenantForPaymentReference(ctx context.Context, reference string) (tenantID sharedDomain.ID, paymentID sharedDomain.ID, err error)
}

// WebhookParseResult is the normalized, provider-agnostic view of a webhook body.
type WebhookParseResult struct {
	// Reference is OUR payment reference (payment_number) echoed by the provider —
	// the key used to resolve the tenant. Required.
	Reference string
	// ProviderTxnID is the provider's own transaction id (stored as ExternalReference).
	ProviderTxnID string
	// Status is the normalized payment status; "" means "no status change".
	Status domain.PaymentStatus
	// EventType is the raw provider event label, for audit/logging.
	EventType string
	// Raw is the decoded payload, for provider-details persistence.
	Raw map[string]interface{}
	// ReadBack means the webhook is only a cue: after the signature check the
	// service re-reads the payment from the provider (GetPaymentStatus with
	// Reference) and applies that status, never one carried by the webhook.
	ReadBack bool
}

// WebhookParser turns a provider's raw webhook body into a normalized result.
// One implementation per provider shape.
type WebhookParser interface {
	Parse(payload []byte) (*WebhookParseResult, error)
}

// BatchWebhookParser is implemented by providers whose webhook body can carry
// several events (PI-SPI: {"data":[...]}). The payment service processes each.
type BatchWebhookParser interface {
	ParseBatch(payload []byte) ([]*WebhookParseResult, error)
}

// eventOutbox is the narrow slice of *outbox.OutboxStore the settle-then-post path
// needs — an interface so tests can inject a fake (mirrors first_invoice_generator).
type eventOutbox interface {
	SaveEventCtx(ctx context.Context, event sharedDomain.DomainEvent) error
}

// ─── generic parser ────────────────────────────────────────────────────────────

// genericWebhookParser handles the MAAGI callback convention used by the mock
// provider (and any provider we configure to echo our reference at top level):
// a flat JSON object carrying our reference, the provider's transaction id, and a
// status string. Real Orange/Wave/MTN parsers (their exact envelopes) land with
// each provider's phase.
type genericWebhookParser struct{}

// NewGenericWebhookParser returns the MAAGI-convention parser.
func NewGenericWebhookParser() WebhookParser { return genericWebhookParser{} }

func (genericWebhookParser) Parse(payload []byte) (*WebhookParseResult, error) {
	var m map[string]interface{}
	if err := json.Unmarshal(payload, &m); err != nil {
		return nil, fmt.Errorf("invalid webhook payload: %w", err)
	}
	res := &WebhookParseResult{Raw: m}
	res.Reference = firstString(m, "reference", "payment_reference", "merchant_reference", "client_reference_id")
	res.ProviderTxnID = firstString(m, "transaction_id", "provider_transaction_id", "external_id", "id")
	res.EventType = firstString(m, "event", "event_type", "type", "status")
	res.Status = normalizeWebhookStatus(firstString(m, "status", "state", "type", "event"))
	return res, nil
}

// firstString returns the first key present as a non-empty string.
func firstString(m map[string]interface{}, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k].(string); ok && v != "" {
			return v
		}
	}
	return ""
}

// normalizeWebhookStatus maps common provider status vocabularies onto the domain
// status machine. Returns "" for anything unrecognised (→ no status change).
func normalizeWebhookStatus(s string) domain.PaymentStatus {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "completed", "complete", "success", "successful", "succeeded", "paid":
		return domain.PaymentStatusCompleted
	case "failed", "failure", "error", "declined", "rejected":
		return domain.PaymentStatusFailed
	case "cancelled", "canceled":
		return domain.PaymentStatusCancelled
	case "refunded", "refund":
		return domain.PaymentStatusRefunded
	case "expired":
		return domain.PaymentStatusExpired
	case "pending", "initiated":
		return domain.PaymentStatusPending
	case "processing", "in_progress":
		return domain.PaymentStatusProcessing
	default:
		return ""
	}
}

// waveWebhookParser parses Wave's checkout webhook envelope:
// {type, data:{id, client_reference, transaction_id, payment_status}}.
type waveWebhookParser struct{}

// NewWaveWebhookParser returns the Wave Checkout webhook parser.
func NewWaveWebhookParser() WebhookParser { return waveWebhookParser{} }

func (waveWebhookParser) Parse(payload []byte) (*WebhookParseResult, error) {
	var env map[string]interface{}
	if err := json.Unmarshal(payload, &env); err != nil {
		return nil, fmt.Errorf("invalid Wave webhook payload: %w", err)
	}
	res := &WebhookParseResult{Raw: env, EventType: firstString(env, "type")}
	data, _ := env["data"].(map[string]interface{})
	if data == nil {
		data = env // tolerate a flat body
	}
	res.Reference = firstString(data, "client_reference", "reference")
	res.ProviderTxnID = firstString(data, "transaction_id", "id")
	res.Status = normalizeWebhookStatus(firstString(data, "payment_status", "checkout_status", "status"))
	return res, nil
}

// orangeWebhookParser parses Orange Money's notif body: {status, order_id, txnid}.
type orangeWebhookParser struct{}

// NewOrangeWebhookParser returns the Orange Money notif parser.
func NewOrangeWebhookParser() WebhookParser { return orangeWebhookParser{} }

func (orangeWebhookParser) Parse(payload []byte) (*WebhookParseResult, error) {
	var m map[string]interface{}
	if err := json.Unmarshal(payload, &m); err != nil {
		return nil, fmt.Errorf("invalid Orange notif payload: %w", err)
	}
	return &WebhookParseResult{
		Raw:           m,
		Reference:     firstString(m, "order_id", "reference"),
		ProviderTxnID: firstString(m, "txnid", "transaction_id"),
		Status:        normalizeWebhookStatus(firstString(m, "status")),
		EventType:     firstString(m, "status"),
	}, nil
}

// DefaultWebhookParsers returns the provider → parser registry wired today. Each
// provider's parser is written against the shape its (mock or real) adapter emits,
// so real traffic parses unchanged once real keys are configured.
func DefaultWebhookParsers() map[string]WebhookParser {
	return map[string]WebhookParser{
		string(domain.PaymentProviderMock):        NewGenericWebhookParser(),
		string(domain.PaymentProviderWave):        NewWaveWebhookParser(),
		string(domain.PaymentProviderOrangeMoney): NewOrangeWebhookParser(),
		string(domain.PaymentProviderPISPI):       NewPISPIWebhookParser(),
	}
}

// ─── PI-SPI parser ─────────────────────────────────────────────────────────────

// pispiWebhookParser reads PI-SPI's batch webhook {"data":[{"evCode","txId",
// "end2endId",…}]}. txId is our payment reference. The webhook carries no status
// the service trusts: every result is ReadBack. end2endId is kept in Raw only, so
// the payment's external reference stays the txId the read-back and the
// reconciliation sweeper query with.
type pispiWebhookParser struct{}

// NewPISPIWebhookParser returns the PI-SPI webhook parser.
func NewPISPIWebhookParser() WebhookParser { return pispiWebhookParser{} }

func (p pispiWebhookParser) Parse(payload []byte) (*WebhookParseResult, error) {
	results, err := p.ParseBatch(payload)
	if err != nil {
		return nil, err
	}
	return results[0], nil
}

func (pispiWebhookParser) ParseBatch(payload []byte) ([]*WebhookParseResult, error) {
	var body struct {
		Data []map[string]interface{} `json:"data"`
	}
	if err := json.Unmarshal(payload, &body); err != nil {
		return nil, fmt.Errorf("invalid PI-SPI webhook body: %w", err)
	}
	if len(body.Data) == 0 {
		return nil, fmt.Errorf("PI-SPI webhook carries no event")
	}
	out := make([]*WebhookParseResult, 0, len(body.Data))
	for _, ev := range body.Data {
		out = append(out, &WebhookParseResult{
			Reference: firstString(ev, "txId"),
			EventType: firstString(ev, "evCode"),
			Raw:       ev,
			ReadBack:  true,
		})
	}
	return out, nil
}
