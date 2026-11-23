package gateways

import (
	"context"
	"errors"
	"testing"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ─── fakes ──────────────────────────────────────────────────────────────────

type fakeCredRepo struct {
	cred *domain.PaymentProviderCredential
	err  error

	gotTenant   sharedDomain.ID
	gotProvider domain.PaymentProvider
	gotEnv      domain.ProviderEnvironment
}

func (f *fakeCredRepo) GetEnabled(_ context.Context, tenantID sharedDomain.ID, provider domain.PaymentProvider, environment domain.ProviderEnvironment) (*domain.PaymentProviderCredential, error) {
	f.gotTenant, f.gotProvider, f.gotEnv = tenantID, provider, environment
	return f.cred, f.err
}
func (f *fakeCredRepo) Upsert(context.Context, *domain.PaymentProviderCredential) error { return nil }
func (f *fakeCredRepo) List(context.Context, sharedDomain.ID) ([]*domain.PaymentProviderCredential, error) {
	return nil, nil
}
func (f *fakeCredRepo) Disable(context.Context, sharedDomain.ID, domain.PaymentProvider, domain.ProviderEnvironment, sharedDomain.ID) error {
	return nil
}

// stubGateway satisfies services.PaymentGateway.
type stubGateway struct{}

func (stubGateway) ProcessPayment(context.Context, services.PaymentRequest) (*services.PaymentResult, error) {
	return nil, nil
}
func (stubGateway) RefundPayment(context.Context, string, sharedDomain.Money) (*services.RefundResult, error) {
	return nil, nil
}
func (stubGateway) GetPaymentStatus(context.Context, string) (*services.PaymentStatus, error) {
	return nil, nil
}
func (stubGateway) ValidateWebhook([]byte, string) error { return nil }

// ─── tests ──────────────────────────────────────────────────────────────────

func TestGatewayResolver_For_BuildsAdapterFromDecryptedConfig(t *testing.T) {
	tenant := sharedDomain.NewID()
	cred, _ := domain.NewPaymentProviderCredential(tenant, sharedDomain.NewID(),
		domain.PaymentProviderOrangeMoney, domain.ProviderEnvironmentLive, "MERCHANT-9", "https://om.example")
	cred.SetSecrets("api-key-plain", "secret-plain", "wh-plain", sharedDomain.NewID())
	cred.Enable(sharedDomain.NewID())

	repo := &fakeCredRepo{cred: cred}

	var gotCfg ProviderConfig
	factories := map[domain.PaymentProvider]AdapterFactory{
		domain.PaymentProviderOrangeMoney: func(cfg ProviderConfig, _ AdapterDeps) (services.PaymentGateway, error) {
			gotCfg = cfg
			return stubGateway{}, nil
		},
	}
	r := NewGatewayResolver(repo, factories, AdapterDeps{})

	gw, err := r.For(context.Background(), tenant, domain.PaymentProviderOrangeMoney, domain.ProviderEnvironmentLive)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gw == nil {
		t.Fatalf("expected a gateway")
	}
	// resolver forwarded the lookup key
	if repo.gotTenant != tenant || repo.gotProvider != domain.PaymentProviderOrangeMoney || repo.gotEnv != domain.ProviderEnvironmentLive {
		t.Fatalf("resolver did not forward lookup key: %+v", repo)
	}
	// resolver handed the decrypted config to the factory
	if gotCfg.MerchantID != "MERCHANT-9" || gotCfg.APIKey != "api-key-plain" ||
		gotCfg.SecretKey != "secret-plain" || gotCfg.WebhookSecret != "wh-plain" ||
		gotCfg.BaseURL != "https://om.example" || gotCfg.Environment != string(domain.ProviderEnvironmentLive) {
		t.Fatalf("factory received wrong config: %+v", gotCfg)
	}
}

func TestGatewayResolver_For_PropagatesNotConfigured(t *testing.T) {
	repo := &fakeCredRepo{err: domain.ErrProviderNotConfigured}
	r := NewGatewayResolver(repo, DefaultAdapterFactories(), AdapterDeps{})

	_, err := r.For(context.Background(), sharedDomain.NewID(), domain.PaymentProviderOrangeMoney, domain.ProviderEnvironmentSandbox)
	if !errors.Is(err, domain.ErrProviderNotConfigured) {
		t.Fatalf("expected ErrProviderNotConfigured, got %v", err)
	}
}

func TestGatewayResolver_For_NoAdapterRegistered(t *testing.T) {
	// Credential exists, but no factory is registered for the provider.
	tenant := sharedDomain.NewID()
	cred, _ := domain.NewPaymentProviderCredential(tenant, sharedDomain.NewID(),
		domain.PaymentProviderWave, domain.ProviderEnvironmentSandbox, "", "")
	repo := &fakeCredRepo{cred: cred}
	r := NewGatewayResolver(repo, map[domain.PaymentProvider]AdapterFactory{}, AdapterDeps{})

	_, err := r.For(context.Background(), tenant, domain.PaymentProviderWave, domain.ProviderEnvironmentSandbox)
	if err == nil {
		t.Fatalf("expected an error when no adapter is registered")
	}
	if errors.Is(err, domain.ErrProviderNotConfigured) {
		t.Fatalf("no-adapter must be distinct from not-configured")
	}
}

func TestDefaultAdapterFactories_WiresOrangeMoney(t *testing.T) {
	f := DefaultAdapterFactories()
	if _, ok := f[domain.PaymentProviderOrangeMoney]; !ok {
		t.Fatalf("Orange Money adapter must be wired by default")
	}
}
