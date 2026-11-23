package gateways

import (
	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
)

// orange_money_factory.go — the AdapterFactory that constructs an Orange Money
// gateway from resolved per-tenant credentials. This is the only place that knows
// how ProviderConfig maps onto OrangeMoneyConfig, keeping the GatewayResolver
// itself free of any provider specifics.

// OrangeMoneyAdapterFactory builds the Orange Money gateway from decrypted config +
// shared deps — the MOCK when orange_money is in deps.MockProviders, else the real
// adapter. Going live = drop orange_money from MOMO_MOCK_PROVIDERS + store real keys.
func OrangeMoneyAdapterFactory(cfg ProviderConfig, deps AdapterDeps) (services.PaymentGateway, error) {
	if deps.mockEnabled(domain.PaymentProviderOrangeMoney) {
		return NewMockOrangeGateway(MockOrangeConfig{
			MerchantID:      cfg.MerchantID,
			APIKey:          cfg.APIKey,
			SecretKey:       cfg.SecretKey,
			WebhookSecret:   cfg.WebhookSecret,
			BaseURL:         cfg.BaseURL,
			CallbackBaseURL: deps.SelfWebhookBaseURL,
			HTTPClient:      deps.HTTPClient,
		}, deps.Logger), nil
	}
	return NewOrangeMoneyGateway(OrangeMoneyConfig{
		MerchantID:    cfg.MerchantID,
		APIKey:        cfg.APIKey,
		SecretKey:     cfg.SecretKey,
		BaseURL:       cfg.BaseURL,
		WebhookSecret: cfg.WebhookSecret,
	}, deps.Logger, deps.HTTPClient), nil
}
