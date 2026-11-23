package gateways

import (
	"context"
	"fmt"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// resolver.go — the GatewayResolver: builds a per-tenant, per-provider
// services.PaymentGateway from stored (decrypted) credentials, replacing the
// global string-keyed RegisterPaymentGateway registry for mobile money
// (mobile-money Phase 0; see docs/proposals/architecture/mobile-money/mobile-money-phase0-design.md §3A).
//
// Separation of concerns (the interface/adapter seam):
//   - GatewayResolver depends ONLY on two abstractions — the
//     domain.PaymentProviderCredentialRepository (where creds come from) and
//     AdapterFactory (how a provider's adapter is built). It knows nothing about
//     any concrete provider.
//   - Each provider's construction lives in its own AdapterFactory (e.g.
//     orange_money_factory.go), so adding a rail is "write an adapter + a factory
//     + one map entry" — no change to the resolver.
//   - The concrete credential repository is injected at wiring time, so this
//     package never imports infrastructure/repositories (no import cycle).

// GatewayResolver builds the payment gateway for a tenant + provider + environment.
type GatewayResolver interface {
	// For returns a ready-to-use gateway for the tenant's enabled credentials.
	// Returns domain.ErrProviderNotConfigured when the tenant has no enabled
	// credentials for the provider/environment, and an error when no adapter is
	// registered for the provider.
	For(ctx context.Context, tenantID sharedDomain.ID, provider domain.PaymentProvider, environment domain.ProviderEnvironment) (services.PaymentGateway, error)
	// BuildFromCredential builds the adapter for a credential whether or not it
	// is enabled (the connection test runs before enabling).
	BuildFromCredential(cred *domain.PaymentProviderCredential) (services.PaymentGateway, error)
}

// ProviderConfig is the decrypted, provider-agnostic config the resolver hands to
// an AdapterFactory. Each adapter uses the subset of fields it needs.
type ProviderConfig struct {
	MerchantID    string
	APIKey        string
	SecretKey     string
	WebhookSecret string
	BaseURL       string
	Environment   string
	// Settings and ExtraSecrets carry the provider-specific fields declared in
	// domain.ProviderFields (e.g. PI-SPI client_id and mTLS certificate).
	Settings     map[string]string
	ExtraSecrets map[string]string
}

// AdapterDeps are the shared, non-tenant dependencies every adapter needs.
type AdapterDeps struct {
	Logger     sharedDomain.Logger
	HTTPClient sharedDomain.HTTPClient
	// SelfWebhookBaseURL is our own public base URL (e.g. http://localhost:8080) that
	// a mock provider POSTs its signed callback to. Empty → the mock emits no
	// callback and the reconciliation sweeper resolves payments instead.
	SelfWebhookBaseURL string
	// MockProviders selects the MOCK adapter instead of the real one, per provider.
	// This is the "swap with real keys, zero rework" seam: going live = drop the
	// provider from this set and store real credentials — the provider value, routes,
	// parser, and settlement path never change. Populated from MOMO_MOCK_PROVIDERS.
	MockProviders map[domain.PaymentProvider]bool
}

// mockEnabled reports whether the given provider should use its mock adapter.
func (d AdapterDeps) mockEnabled(p domain.PaymentProvider) bool {
	return d.MockProviders != nil && d.MockProviders[p]
}

// AdapterFactory constructs a services.PaymentGateway from decrypted config + deps.
// One per provider; this is the seam that keeps the resolver adapter-agnostic.
type AdapterFactory func(cfg ProviderConfig, deps AdapterDeps) (services.PaymentGateway, error)

// credentialGatewayResolver is the default GatewayResolver: it reads credentials
// from the repository and constructs the adapter via the provider's factory.
type credentialGatewayResolver struct {
	creds     domain.PaymentProviderCredentialRepository
	factories map[domain.PaymentProvider]AdapterFactory
	deps      AdapterDeps
}

// NewGatewayResolver constructs a GatewayResolver. factories is the provider →
// adapter-constructor map (see DefaultAdapterFactories); injecting it keeps the
// resolver decoupled from concrete adapters and makes it trivially testable.
func NewGatewayResolver(
	creds domain.PaymentProviderCredentialRepository,
	factories map[domain.PaymentProvider]AdapterFactory,
	deps AdapterDeps,
) GatewayResolver {
	return &credentialGatewayResolver{creds: creds, factories: factories, deps: deps}
}

// For implements GatewayResolver.
func (r *credentialGatewayResolver) For(
	ctx context.Context,
	tenantID sharedDomain.ID,
	provider domain.PaymentProvider,
	environment domain.ProviderEnvironment,
) (services.PaymentGateway, error) {
	if _, ok := r.factories[provider]; !ok {
		return nil, fmt.Errorf("no adapter registered for payment provider %q", provider)
	}

	cred, err := r.creds.GetEnabled(ctx, tenantID, provider, environment)
	if err != nil {
		// Propagates domain.ErrProviderNotConfigured unchanged.
		return nil, err
	}

	return r.BuildFromCredential(cred)
}

// DefaultAdapterFactories returns the provider → factory map for the rails wired
// today. Phase 0 wires Orange Money (the only written adapter); Wave/MTN/mock
// register here as their adapters land (Phases 1–4).
func DefaultAdapterFactories() map[domain.PaymentProvider]AdapterFactory {
	return map[domain.PaymentProvider]AdapterFactory{
		domain.PaymentProviderOrangeMoney: OrangeMoneyAdapterFactory,
		domain.PaymentProviderWave:        WaveAdapterFactory,
		domain.PaymentProviderMock:        MockMomoAdapterFactory,
		domain.PaymentProviderPISPI:       PISPIAdapterFactory,
	}
}

// BuildFromCredential builds the adapter for a credential whether or not it is
// enabled (services.CredentialGatewayBuilder; used by the connection test).
func (r *credentialGatewayResolver) BuildFromCredential(cred *domain.PaymentProviderCredential) (services.PaymentGateway, error) {
	factory, ok := r.factories[cred.Provider]
	if !ok {
		return nil, fmt.Errorf("no payment adapter registered for provider %q", cred.Provider)
	}
	return factory(ProviderConfig{
		MerchantID:    cred.MerchantID,
		APIKey:        cred.APIKey,
		SecretKey:     cred.SecretKey,
		WebhookSecret: cred.WebhookSecret,
		BaseURL:       cred.BaseURL,
		Environment:   string(cred.Environment),
		Settings:      cred.Settings,
		ExtraSecrets:  cred.ExtraSecrets,
	}, r.deps)
}
