package gateways

import (
	"fmt"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
)

// wave_factory.go — the AdapterFactory for the Wave gateway. Selects the MOCK when
// `wave` is in deps.MockProviders. A real Wave adapter is not built yet (Phase 3);
// until then, `wave` must be run in mock mode (MOMO_MOCK_PROVIDERS=wave).

// WaveAdapterFactory builds the Wave gateway from decrypted config + shared deps.
func WaveAdapterFactory(cfg ProviderConfig, deps AdapterDeps) (services.PaymentGateway, error) {
	if deps.mockEnabled(domain.PaymentProviderWave) {
		return NewMockWaveGateway(MockWaveConfig{
			APIKey:          cfg.APIKey,
			WebhookSecret:   cfg.WebhookSecret,
			BaseURL:         cfg.BaseURL,
			CallbackBaseURL: deps.SelfWebhookBaseURL,
			HTTPClient:      deps.HTTPClient,
		}, deps.Logger), nil
	}
	return nil, fmt.Errorf("real Wave adapter not implemented yet — enable mock via MOMO_MOCK_PROVIDERS=wave")
}
