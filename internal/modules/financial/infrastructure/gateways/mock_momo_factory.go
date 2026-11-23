package gateways

import (
	"maagi/internal/modules/financial/application/services"
)

// mock_momo_factory.go — the AdapterFactory that builds the mock mobile-money
// gateway from resolved per-tenant credentials (mobile-money Phase 1).

// MockMomoAdapterFactory builds a *MockMomoGateway (which satisfies
// services.PaymentGateway) from decrypted config + shared deps.
func MockMomoAdapterFactory(cfg ProviderConfig, deps AdapterDeps) (services.PaymentGateway, error) {
	return NewMockMomoGateway(MockMomoConfig{
		MerchantID:      cfg.MerchantID,
		WebhookSecret:   cfg.WebhookSecret,
		BaseURL:         cfg.BaseURL,
		CallbackBaseURL: deps.SelfWebhookBaseURL,
		HTTPClient:      deps.HTTPClient,
	}, deps.Logger), nil
}
