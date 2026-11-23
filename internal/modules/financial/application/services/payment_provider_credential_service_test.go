package services_test

import (
	"context"
	"testing"

	services "maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// fakeCredStore is an in-memory PaymentProviderCredentialRepository. It stores
// plaintext (simulating the real repo's decrypt-on-read) and upserts by
// (tenant, provider, environment).
type fakeCredStore struct {
	items []*domain.PaymentProviderCredential
}

func (f *fakeCredStore) GetEnabled(_ context.Context, tenantID sharedDomain.ID, provider domain.PaymentProvider, env domain.ProviderEnvironment) (*domain.PaymentProviderCredential, error) {
	for _, x := range f.items {
		if x.TenantID == tenantID && x.Provider == provider && x.Environment == env && x.Enabled {
			return x, nil
		}
	}
	return nil, domain.ErrProviderNotConfigured
}
func (f *fakeCredStore) Upsert(_ context.Context, c *domain.PaymentProviderCredential) error {
	for i, x := range f.items {
		if x.TenantID == c.TenantID && x.Provider == c.Provider && x.Environment == c.Environment {
			f.items[i] = c
			return nil
		}
	}
	f.items = append(f.items, c)
	return nil
}
func (f *fakeCredStore) List(_ context.Context, tenantID sharedDomain.ID) ([]*domain.PaymentProviderCredential, error) {
	var out []*domain.PaymentProviderCredential
	for _, x := range f.items {
		if x.TenantID == tenantID {
			out = append(out, x)
		}
	}
	return out, nil
}
func (f *fakeCredStore) Disable(_ context.Context, tenantID sharedDomain.ID, provider domain.PaymentProvider, env domain.ProviderEnvironment, _ sharedDomain.ID) error {
	for _, x := range f.items {
		if x.TenantID == tenantID && x.Provider == provider && x.Environment == env {
			x.Enabled = false
		}
	}
	return nil
}

func TestCredentialService_Upsert_CreateThenPreserveSecretsThenRotate(t *testing.T) {
	store := &fakeCredStore{}
	svc := services.NewPaymentProviderCredentialService(store, nil)
	tenant := sharedDomain.NewID()
	user := sharedDomain.NewID()

	// Create with a full secret set.
	c, err := svc.Upsert(context.Background(), tenant, user, "SN", services.UpsertProviderCredentialInput{
		Provider: domain.PaymentProviderWave, Environment: domain.ProviderEnvironmentSandbox,
		MerchantID: "M1", BaseURL: "https://api", APIKey: "k1", SecretKey: "s1", WebhookSecret: "w1", Enabled: true,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if !c.Enabled || c.APIKey != "k1" || c.MerchantID != "M1" {
		t.Fatalf("create did not persist fields: %+v", c)
	}

	// Update config with EMPTY secrets → secrets preserved, merchant updated.
	c, err = svc.Upsert(context.Background(), tenant, user, "SN", services.UpsertProviderCredentialInput{
		Provider: domain.PaymentProviderWave, Environment: domain.ProviderEnvironmentSandbox,
		MerchantID: "M2", BaseURL: "https://api2", Enabled: true,
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if c.APIKey != "k1" || c.SecretKey != "s1" || c.WebhookSecret != "w1" {
		t.Fatalf("empty secrets on update must be preserved, got %+v", c)
	}
	if c.MerchantID != "M2" || c.BaseURL != "https://api2" {
		t.Fatalf("config not updated: %+v", c)
	}

	// Rotate just the api key.
	c, err = svc.Upsert(context.Background(), tenant, user, "SN", services.UpsertProviderCredentialInput{
		Provider: domain.PaymentProviderWave, Environment: domain.ProviderEnvironmentSandbox,
		MerchantID: "M2", APIKey: "k2", Enabled: true,
	})
	if err != nil {
		t.Fatalf("rotate: %v", err)
	}
	if c.APIKey != "k2" || c.SecretKey != "s1" {
		t.Fatalf("rotate should change only api key: %+v", c)
	}

	// Only one row for this (tenant, provider, env).
	all, _ := svc.List(context.Background(), tenant)
	if len(all) != 1 {
		t.Fatalf("expected 1 credential, got %d", len(all))
	}
}

func TestCredentialService_SetEnabled_PreservesSecrets(t *testing.T) {
	store := &fakeCredStore{}
	svc := services.NewPaymentProviderCredentialService(store, nil)
	tenant := sharedDomain.NewID()
	user := sharedDomain.NewID()

	c, _ := svc.Upsert(context.Background(), tenant, user, "SN", services.UpsertProviderCredentialInput{
		Provider: domain.PaymentProviderOrangeMoney, Environment: domain.ProviderEnvironmentLive,
		APIKey: "k", SecretKey: "s", WebhookSecret: "w", Enabled: true,
	})

	disabled, err := svc.SetEnabled(context.Background(), tenant, user, c.Provider, c.Environment, false)
	if err != nil {
		t.Fatalf("disable: %v", err)
	}
	if disabled.Enabled {
		t.Fatalf("expected disabled")
	}
	if disabled.APIKey != "k" || disabled.SecretKey != "s" {
		t.Fatalf("disable must preserve secrets: %+v", disabled)
	}

	enabled, err := svc.SetEnabled(context.Background(), tenant, user, c.Provider, c.Environment, true)
	if err != nil {
		t.Fatalf("enable: %v", err)
	}
	if !enabled.Enabled {
		t.Fatalf("expected enabled")
	}
}

func TestCredentialService_SetEnabled_NotFound(t *testing.T) {
	svc := services.NewPaymentProviderCredentialService(&fakeCredStore{}, nil)
	_, err := svc.SetEnabled(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), domain.PaymentProviderWave, domain.ProviderEnvironmentSandbox, true)
	if err == nil {
		t.Fatalf("expected error for unknown credential id")
	}
}

func TestCredentialService_Upsert_RejectsInvalidProvider(t *testing.T) {
	svc := services.NewPaymentProviderCredentialService(&fakeCredStore{}, nil)
	_, err := svc.Upsert(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), "SN", services.UpsertProviderCredentialInput{
		Provider: domain.PaymentProvider("visa"), Environment: domain.ProviderEnvironmentSandbox,
	})
	if err == nil {
		t.Fatalf("expected invalid provider error")
	}
}

func TestCredentialService_SupportedGateways(t *testing.T) {
	svc := services.NewPaymentProviderCredentialService(&fakeCredStore{}, nil)
	hasPISPI := func(ps []domain.PaymentProvider) bool {
		for _, p := range ps {
			if p == domain.PaymentProviderPISPI {
				return true
			}
		}
		return false
	}
	// UEMOA countries get the four mobile-money rails plus PI-SPI.
	if got := svc.SupportedGateways("SN"); len(got) != 5 || !hasPISPI(got) {
		t.Fatalf("expected 5 supported gateways incl. pispi for SN, got %d: %v", len(got), got)
	}
	if got := svc.SupportedGateways("ci"); !hasPISPI(got) {
		t.Fatalf("expected pispi for ci (case-insensitive), got %v", got)
	}
	// Outside UEMOA PI-SPI is not offered.
	if got := svc.SupportedGateways("GH"); len(got) != 4 || hasPISPI(got) {
		t.Fatalf("expected 4 gateways without pispi for GH, got %d: %v", len(got), got)
	}
	// No country recorded yet: every gateway, as before.
	if got := svc.SupportedGateways(""); !hasPISPI(got) {
		t.Fatalf("expected pispi when the country is unknown, got %v", got)
	}
}

// TestCredentialService_EnabledProviders_IntersectsEnabledAndSupported backs
// the renter-facing GET /tenants/current/payment-gateways/enabled projection
// (task #427): only providers that are BOTH enabled by the tenant AND
// platform-supported for the country may be surfaced, deduplicated across
// environments, and never leak disabled/unsupported providers.
func TestCredentialService_EnabledProviders_IntersectsEnabledAndSupported(t *testing.T) {
	store := &fakeCredStore{}
	svc := services.NewPaymentProviderCredentialService(store, nil)
	tenant := sharedDomain.NewID()
	user := sharedDomain.NewID()

	// wave: enabled in BOTH sandbox and live — must appear exactly once.
	if _, err := svc.Upsert(context.Background(), tenant, user, "SN", services.UpsertProviderCredentialInput{
		Provider: domain.PaymentProviderWave, Environment: domain.ProviderEnvironmentSandbox,
		APIKey: "k", Enabled: true,
	}); err != nil {
		t.Fatalf("upsert wave sandbox: %v", err)
	}
	if _, err := svc.Upsert(context.Background(), tenant, user, "SN", services.UpsertProviderCredentialInput{
		Provider: domain.PaymentProviderWave, Environment: domain.ProviderEnvironmentLive,
		APIKey: "k", Enabled: true,
	}); err != nil {
		t.Fatalf("upsert wave live: %v", err)
	}
	// orange_money: configured but DISABLED — must never appear.
	if _, err := svc.Upsert(context.Background(), tenant, user, "SN", services.UpsertProviderCredentialInput{
		Provider: domain.PaymentProviderOrangeMoney, Environment: domain.ProviderEnvironmentSandbox,
		APIKey: "k", Enabled: false,
	}); err != nil {
		t.Fatalf("upsert orange_money: %v", err)
	}
	// mtn_momo: enabled for a DIFFERENT tenant — must never leak across tenants.
	otherTenant := sharedDomain.NewID()
	if _, err := svc.Upsert(context.Background(), otherTenant, user, "SN", services.UpsertProviderCredentialInput{
		Provider: domain.PaymentProviderMTNMoney, Environment: domain.ProviderEnvironmentSandbox,
		APIKey: "k", Enabled: true,
	}); err != nil {
		t.Fatalf("upsert mtn_momo (other tenant): %v", err)
	}

	got, err := svc.EnabledProviders(context.Background(), tenant, "SN")
	if err != nil {
		t.Fatalf("EnabledProviders: %v", err)
	}
	if len(got) != 1 || got[0] != domain.PaymentProviderWave {
		t.Fatalf("expected exactly [wave], got %v", got)
	}
}

// PI-SPI: provider-specific settings and extra secrets, validated against the
// field catalog; extra secrets keep / replace / clear; enabling needs the
// required fields for the environment.
func TestCredentialService_Upsert_PISPISettingsAndExtraSecrets(t *testing.T) {
	store := &fakeCredStore{}
	svc := services.NewPaymentProviderCredentialService(store, nil)
	tenant, user := sharedDomain.NewID(), sharedDomain.NewID()
	ctx := context.Background()
	const cert = "-----BEGIN CERTIFICATE-----\nMII\n-----END CERTIFICATE-----"
	const key = "-----BEGIN PRIVATE KEY-----\nMII\n-----END PRIVATE KEY-----"

	// Enabling sandbox without client_id is refused.
	_, err := svc.Upsert(ctx, tenant, user, "CI", services.UpsertProviderCredentialInput{
		Provider: domain.PaymentProviderPISPI, Environment: domain.ProviderEnvironmentSandbox,
		MerchantID: "agency-shid", APIKey: "api", SecretKey: "secret", Enabled: true,
	})
	if de, ok := err.(*sharedDomain.DomainError); !ok || de.Type != "provider_setting_required" {
		t.Fatalf("want provider_setting_required, got %v", err)
	}

	// With client_id it enables.
	c, err := svc.Upsert(ctx, tenant, user, "CI", services.UpsertProviderCredentialInput{
		Provider: domain.PaymentProviderPISPI, Environment: domain.ProviderEnvironmentSandbox,
		MerchantID: "agency-shid", APIKey: "api", SecretKey: "secret", WebhookSecret: "wh",
		Settings: map[string]string{domain.PISPIFieldClientID: "client-1", domain.PISPIFieldTokenURL: "https://auth.pispi.test/token"}, Enabled: true,
	})
	if err != nil || !c.Enabled || c.Settings[domain.PISPIFieldClientID] != "client-1" {
		t.Fatalf("sandbox enable failed: %v %+v", err, c)
	}

	// Unknown keys are rejected.
	_, err = svc.Upsert(ctx, tenant, user, "CI", services.UpsertProviderCredentialInput{
		Provider: domain.PaymentProviderPISPI, Settings: map[string]string{"colour": "blue"},
	})
	if de, ok := err.(*sharedDomain.DomainError); !ok || de.Type != "invalid_provider_setting" {
		t.Fatalf("want invalid_provider_setting, got %v", err)
	}

	// Live: certificate and key are required to enable.
	live := services.UpsertProviderCredentialInput{
		Provider: domain.PaymentProviderPISPI, Environment: domain.ProviderEnvironmentLive,
		MerchantID: "agency-shid", APIKey: "api", SecretKey: "secret", WebhookSecret: "wh",
		Settings: map[string]string{domain.PISPIFieldClientID: "client-1", domain.PISPIFieldTokenURL: "https://auth.pispi.test/token"}, Enabled: true,
	}
	if _, err := svc.Upsert(ctx, tenant, user, "CI", live); err == nil {
		t.Fatalf("live without certificate must not enable")
	}
	live.ExtraSecrets = map[string]string{domain.PISPIFieldClientCert: cert, domain.PISPIFieldClientKey: key}
	if _, err := svc.Upsert(ctx, tenant, user, "CI", live); err != nil {
		t.Fatalf("live with certificate: %v", err)
	}

	// Re-saving without the secrets keeps them; Settings nil keeps settings.
	keep := live
	keep.ExtraSecrets, keep.Settings = nil, nil
	c, err = svc.Upsert(ctx, tenant, user, "CI", keep)
	if err != nil || c.ExtraSecrets[domain.PISPIFieldClientCert] != cert || c.Settings[domain.PISPIFieldClientID] != "client-1" {
		t.Fatalf("keep failed: %v %+v", err, c)
	}

	// Clearing a required secret while enabled is refused; disabled it is allowed.
	clearKey := keep
	clearKey.ClearExtraSecrets = []string{domain.PISPIFieldClientKey}
	if _, err := svc.Upsert(ctx, tenant, user, "CI", clearKey); err == nil {
		t.Fatalf("clearing the key of an enabled live credential must be refused")
	}
	clearKey.Enabled = false
	c, err = svc.Upsert(ctx, tenant, user, "CI", clearKey)
	if err != nil {
		t.Fatalf("clear while disabled: %v", err)
	}
	if _, ok := c.ExtraSecrets[domain.PISPIFieldClientKey]; ok {
		t.Fatalf("key was not cleared")
	}

	// PI-SPI is not offered outside UEMOA.
	_, err = svc.Upsert(ctx, tenant, user, "GH", services.UpsertProviderCredentialInput{Provider: domain.PaymentProviderPISPI})
	if de, ok := err.(*sharedDomain.DomainError); !ok || de.Type != "provider_not_supported_for_country" {
		t.Fatalf("want provider_not_supported_for_country, got %v", err)
	}
}

type fakeBuilder struct {
	gw  services.PaymentGateway
	err error
}

func (f fakeBuilder) BuildFromCredential(*domain.PaymentProviderCredential) (services.PaymentGateway, error) {
	return f.gw, f.err
}

type testableGateway struct {
	stubGateway
	checks []services.ConnectionCheck
}

func (g testableGateway) TestConnection(context.Context) []services.ConnectionCheck { return g.checks }

func TestCredentialService_TestConnection(t *testing.T) {
	ctx := context.Background()
	tenant, user := sharedDomain.NewID(), sharedDomain.NewID()
	store := &fakeCredStore{}
	svc := services.NewPaymentProviderCredentialService(store, nil)

	// Unknown credential.
	if _, err := svc.TestConnection(ctx, tenant, domain.PaymentProviderPISPI, ""); err != domain.ErrProviderNotConfigured {
		t.Fatalf("want ErrProviderNotConfigured, got %v", err)
	}

	// A saved but NOT enabled credential can be tested.
	_, err := svc.Upsert(ctx, tenant, user, "CI", services.UpsertProviderCredentialInput{
		Provider: domain.PaymentProviderPISPI, Environment: domain.ProviderEnvironmentSandbox, MerchantID: "x",
	})
	if err != nil {
		t.Fatalf("upsert: %v", err)
	}

	svc.SetGatewayBuilder(fakeBuilder{gw: testableGateway{checks: []services.ConnectionCheck{
		{Step: "token", OK: true}, {Step: "api", OK: true},
	}}})
	res, err := svc.TestConnection(ctx, tenant, domain.PaymentProviderPISPI, "")
	if err != nil || !res.OK || len(res.Checks) != 2 {
		t.Fatalf("all-ok result = %+v, %v", res, err)
	}

	svc.SetGatewayBuilder(fakeBuilder{gw: testableGateway{checks: []services.ConnectionCheck{
		{Step: "token", OK: true}, {Step: "api", Code: services.ConnectionCodeMissingPermission},
	}}})
	if res, _ := svc.TestConnection(ctx, tenant, domain.PaymentProviderPISPI, ""); res.OK {
		t.Fatalf("one failing step must fail the result")
	}

	// A configuration the adapter refuses is a failed step, not an error.
	svc.SetGatewayBuilder(fakeBuilder{err: context.DeadlineExceeded})
	res, err = svc.TestConnection(ctx, tenant, domain.PaymentProviderPISPI, "")
	if err != nil || res.OK || res.Checks[0].Code != services.ConnectionCodeMisconfigured {
		t.Fatalf("misconfigured result = %+v, %v", res, err)
	}

	// A gateway without a connection test says so.
	svc.SetGatewayBuilder(fakeBuilder{gw: stubGateway{}})
	if res, _ := svc.TestConnection(ctx, tenant, domain.PaymentProviderPISPI, ""); res.Checks[0].Code != services.ConnectionCodeNotSupported {
		t.Fatalf("unsupported result = %+v", res)
	}
}
