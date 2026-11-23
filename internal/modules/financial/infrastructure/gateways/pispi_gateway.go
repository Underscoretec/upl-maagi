package gateways

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// pispi_gateway.go — the real PI-SPI API Business adapter (PI-SPI proposal,
// increment 2). Request to pay with txId = our payment reference; the status is
// always read back (GET /demandes-paiements/{txId}); webhooks are verified with
// the tenant's HMAC secret. API facts it relies on live in pispi_contract.go.

// PISPIConfig configures the real gateway from a tenant credential.
type PISPIConfig struct {
	Environment     string
	BaseURL         string
	TokenURL        string
	ParticipantCode string
	ClientID        string
	ClientSecret    string
	APIKey          string
	PayeeAlias      string
	WebhookSecret   string
	ClientCertPEM   string
	ClientKeyPEM    string
}

// PISPIGateway is the real PI-SPI adapter.
type PISPIGateway struct {
	cfg    PISPIConfig
	client *pispiClient
	logger sharedDomain.Logger
}

// pispiConfigFrom maps a tenant credential (fixed fields + catalog fields).
func pispiConfigFrom(cfg ProviderConfig) PISPIConfig {
	return PISPIConfig{
		Environment:     cfg.Environment,
		BaseURL:         cfg.BaseURL,
		TokenURL:        cfg.Settings[domain.PISPIFieldTokenURL],
		ParticipantCode: cfg.Settings[domain.PISPIFieldParticipantCode],
		ClientID:        cfg.Settings[domain.PISPIFieldClientID],
		ClientSecret:    cfg.SecretKey,
		APIKey:          cfg.APIKey,
		PayeeAlias:      cfg.MerchantID,
		WebhookSecret:   cfg.WebhookSecret,
		ClientCertPEM:   cfg.ExtraSecrets[domain.PISPIFieldClientCert],
		ClientKeyPEM:    cfg.ExtraSecrets[domain.PISPIFieldClientKey],
	}
}

// NewPISPIGateway validates the configuration and builds the gateway.
func NewPISPIGateway(cfg PISPIConfig, logger sharedDomain.Logger) (*PISPIGateway, error) {
	var missing []string
	for name, v := range map[string]string{
		"base_url": cfg.BaseURL, "token_url": cfg.TokenURL, "client_id": cfg.ClientID,
		"client_secret": cfg.ClientSecret, "api_key": cfg.APIKey,
	} {
		if strings.TrimSpace(v) == "" {
			missing = append(missing, name)
		}
	}
	if cfg.Environment == string(domain.ProviderEnvironmentLive) && (cfg.ClientCertPEM == "" || cfg.ClientKeyPEM == "") {
		missing = append(missing, "client_certificate/client_private_key")
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("PI-SPI credential is missing: %s", strings.Join(missing, ", "))
	}
	client, err := newPISPIClient(pispiClientConfig{
		BaseURL: cfg.BaseURL, TokenURL: cfg.TokenURL, ParticipantCode: cfg.ParticipantCode,
		ClientID: cfg.ClientID, ClientSecret: cfg.ClientSecret, APIKey: cfg.APIKey,
		ClientCertPEM: cfg.ClientCertPEM, ClientKeyPEM: cfg.ClientKeyPEM,
	})
	if err != nil {
		return nil, err
	}
	return &PISPIGateway{cfg: cfg, client: client, logger: logger}, nil
}

// ProcessPayment sends the request to pay. A txId PI-SPI already has (retry) is
// not an error: the request exists, so the payment proceeds and is read back.
func (g *PISPIGateway) ProcessPayment(ctx context.Context, request services.PaymentRequest) (*services.PaymentResult, error) {
	if request.Reference == "" || request.PayerAlias == "" {
		return nil, fmt.Errorf("PI-SPI request needs our payment reference and the payer alias")
	}
	montant, err := pispiAmount(request.Amount)
	if err != nil {
		return nil, err
	}
	body := pispiRequestBody{
		TxID:        request.Reference,
		Categorie:   pispiCategoryRent,
		PayeurAlias: request.PayerAlias,
		PayeAlias:   g.cfg.PayeeAlias,
		Montant:     montant,
		Motif:       pispiMotif(request.Description, request.Reference),
	}
	var created pispiRequestRead
	if err := g.client.do(ctx, http.MethodPost, pispiRequestsPath, body, &created); err != nil {
		if !isPISPIDuplicate(err) {
			return nil, err
		}
		created = pispiRequestRead{TxID: request.Reference}
	}
	status := firstNonBlank(created.Statut, pispiStatusInitie)
	return &services.PaymentResult{
		ExternalID: request.Reference,
		Status:     domain.PaymentStatusProcessing,
		Amount:     request.Amount,
		PaymentData: map[string]interface{}{
			"pispi_status": status,
			"end2end_id":   created.EndToEndID,
			"payer_alias":  request.PayerAlias,
			"payee_alias":  g.cfg.PayeeAlias,
		},
	}, nil
}

// GetPaymentStatus reads the request back. A 404 right after creation means not
// visible yet: still processing.
func (g *PISPIGateway) GetPaymentStatus(ctx context.Context, externalID string) (*services.PaymentStatus, error) {
	var read pispiRequestRead
	err := g.client.do(ctx, http.MethodGet, pispiRequestsPath+"/"+externalID, nil, &read)
	var apiErr *pispiAPIError
	if errors.As(err, &apiErr) && apiErr.Status == http.StatusNotFound {
		return &services.PaymentStatus{ExternalID: externalID, Status: domain.PaymentStatusProcessing}, nil
	}
	if err != nil {
		return nil, err
	}
	st := &services.PaymentStatus{ExternalID: externalID, Status: pispiPaymentStatus(read.Statut)}
	if st.Status == domain.PaymentStatusCompleted || st.Status == domain.PaymentStatusFailed || st.Status == domain.PaymentStatusCancelled {
		now := time.Now().UTC()
		st.ProcessedAt = &now
	}
	if st.Status == domain.PaymentStatusFailed || st.Status == domain.PaymentStatusCancelled {
		st.FailureReason = firstNonBlank(read.StatutRaison, strings.ToLower(read.Statut))
	}
	return st, nil
}

// RefundPayment: refunds are push payments (paiements-envoyes), out of scope.
func (g *PISPIGateway) RefundPayment(ctx context.Context, paymentID string, amount sharedDomain.Money) (*services.RefundResult, error) {
	return nil, fmt.Errorf("PI-SPI refunds are not supported yet")
}

// ValidateWebhook checks X-Signature against the raw body.
func (g *PISPIGateway) ValidateWebhook(payload []byte, signature string) error {
	return validatePISPISignature(g.cfg.WebhookSecret, payload, signature)
}

var pispiSHID = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// TestConnection proves the credential without changing anything:
//  1. token  — client id/secret (and certificate in live) obtain a token;
//  2. api    — an authenticated read (GET /webhooks) proves the API key, the
//     participant path and the token are accepted;
//  3. payee_alias — the agency's payee alias is set and well formed.
func (g *PISPIGateway) TestConnection(ctx context.Context) []services.ConnectionCheck {
	checks := make([]services.ConnectionCheck, 0, 3)

	if _, err := g.client.token(ctx); err != nil {
		checks = append(checks, pispiCheck("token", err))
		checks = append(checks, services.ConnectionCheck{Step: "api", Code: "skipped"})
	} else {
		checks = append(checks, services.ConnectionCheck{Step: "token", OK: true})
		checks = append(checks, pispiCheck("api", g.client.do(ctx, http.MethodGet, pispiWebhooksPath, nil, nil)))
	}

	alias := strings.ToLower(strings.TrimSpace(g.cfg.PayeeAlias))
	if pispiSHID.MatchString(alias) {
		checks = append(checks, services.ConnectionCheck{Step: "payee_alias", OK: true})
	} else {
		checks = append(checks, services.ConnectionCheck{Step: "payee_alias", Code: services.ConnectionCodeMisconfigured,
			Detail: "the agency payee alias must be the SHID (UUID) of the collection account"})
	}
	return checks
}

// pispiCheck turns a call result into a check with a stable code.
func pispiCheck(step string, err error) services.ConnectionCheck {
	if err == nil {
		return services.ConnectionCheck{Step: step, OK: true}
	}
	var apiErr *pispiAPIError
	if errors.As(err, &apiErr) {
		code := services.ConnectionCodeUnexpected
		switch apiErr.Status {
		case http.StatusBadRequest, http.StatusUnauthorized:
			code = services.ConnectionCodeInvalidCredentials
		case http.StatusForbidden:
			code = services.ConnectionCodeMissingPermission
		case http.StatusNotFound:
			code = services.ConnectionCodeNotFound
		}
		return services.ConnectionCheck{Step: step, Code: code, Detail: apiErr.Error()}
	}
	return services.ConnectionCheck{Step: step, Code: services.ConnectionCodeUnreachable, Detail: err.Error()}
}

// isPISPIDuplicate reports a "txId already received" answer (409 or DU03).
func isPISPIDuplicate(err error) bool {
	var apiErr *pispiAPIError
	return errors.As(err, &apiErr) && (apiErr.Status == http.StatusConflict || strings.EqualFold(apiErr.Reason, pispiDuplicateReason))
}

// pispiAmount converts to whole XOF (PI-SPI's montant), using the currency's
// own minor-unit exponent.
func pispiAmount(m sharedDomain.Money) (int64, error) {
	if !strings.EqualFold(m.Currency, "XOF") {
		return 0, fmt.Errorf("PI-SPI only settles XOF, got %s", m.Currency)
	}
	exp := sharedDomain.GetCurrencyExponent(m.Currency)
	amount := m.Amount
	for i := 0; i < exp; i++ {
		if amount%10 != 0 {
			return 0, fmt.Errorf("PI-SPI amounts are whole XOF")
		}
		amount /= 10
	}
	if amount <= 0 {
		return 0, fmt.Errorf("PI-SPI amount must be positive")
	}
	return amount, nil
}

// pispiMotif is the reason shown to the payer, capped.
func pispiMotif(description, reference string) string {
	m := strings.TrimSpace(description)
	if m == "" {
		m = "Payment " + reference
	}
	if r := []rune(m); len(r) > pispiMotifMaxLen {
		m = string(r[:pispiMotifMaxLen])
	}
	return m
}
