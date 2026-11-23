package gateways

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
)

// pispi_factory.go — the PI-SPI (BCEAO instant payments) adapter factory and the
// pieces shared by the mock and the real adapter. See
// docs/proposals/architecture/mobile-money/mobile-money-pispi-instant-payments.md.
//
// PI-SPI is request-to-pay: the agency's participant (bank or EME) sends the
// request to the payer, who approves it in their own app. The webhook is only a
// cue: the payment service re-reads the request (GetPaymentStatus) with the
// tenant's credentials before applying any status (WebhookParseResult.ReadBack).

// PISPIAdapterFactory builds the PI-SPI gateway for a tenant credential: the
// mock when MOMO_MOCK_PROVIDERS includes pispi, the real adapter otherwise.
func PISPIAdapterFactory(cfg ProviderConfig, deps AdapterDeps) (services.PaymentGateway, error) {
	if deps.mockEnabled(domain.PaymentProviderPISPI) {
		return NewMockPISPIGateway(MockPISPIConfig{
			PayeeAlias:      cfg.MerchantID,
			WebhookSecret:   cfg.WebhookSecret,
			BaseURL:         cfg.BaseURL,
			CallbackBaseURL: deps.SelfWebhookBaseURL,
			HTTPClient:      deps.HTTPClient,
		}, deps.Logger), nil
	}
	return NewPISPIGateway(pispiConfigFrom(cfg), deps.Logger)
}

// PI-SPI request statuses (as returned by GET /demandes-paiements/{txId}).
const (
	pispiStatusInitie      = "INITIE"
	pispiStatusEnvoye      = "ENVOYE"
	pispiStatusConfirme    = "CONFIRME"
	pispiStatusIrrevocable = "IRREVOCABLE"
	pispiStatusRejete      = "REJETE"
	pispiStatusAnnule      = "ANNULE"
)

// pispiPaymentStatus maps a PI-SPI request status to our payment status. Only
// IRREVOCABLE completes a payment; unknown values stay processing.
func pispiPaymentStatus(s string) domain.PaymentStatus {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case pispiStatusIrrevocable:
		return domain.PaymentStatusCompleted
	case pispiStatusRejete:
		return domain.PaymentStatusFailed
	case pispiStatusAnnule:
		return domain.PaymentStatusCancelled
	default:
		return domain.PaymentStatusProcessing
	}
}

// signPISPI computes the webhook signature: hex HMAC-SHA256 of the raw body.
func signPISPI(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

// validatePISPISignature checks the X-Signature header (an optional "sha256="
// prefix is accepted) against the RAW body, in constant time.
func validatePISPISignature(secret string, body []byte, header string) error {
	if secret == "" {
		return fmt.Errorf("PI-SPI webhook secret is not configured")
	}
	got := strings.TrimPrefix(strings.TrimSpace(header), "sha256=")
	if got == "" {
		return fmt.Errorf("missing X-Signature header")
	}
	if !hmac.Equal([]byte(strings.ToLower(got)), []byte(signPISPI(secret, body))) {
		return fmt.Errorf("invalid PI-SPI webhook signature")
	}
	return nil
}
