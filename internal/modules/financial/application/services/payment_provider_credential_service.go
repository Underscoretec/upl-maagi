package services

import (
	"context"
	"strings"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// payment_provider_credential_service.go — tenant-facing management of mobile-money
// gateway credentials (the API behind the credential-management UI). Secrets are
// encrypted at rest by the repository; this service never logs or returns plaintext
// (callers mask on read).

// UpsertProviderCredentialInput is the create/update payload. Plaintext secrets;
// an EMPTY secret on an existing credential is preserved (rotate only what you send).
type UpsertProviderCredentialInput struct {
	Provider      domain.PaymentProvider
	Environment   domain.ProviderEnvironment
	MerchantID    string
	BaseURL       string
	APIKey        string
	SecretKey     string
	WebhookSecret string
	// Settings are provider-specific non-secret values; replaced as a whole when
	// non-nil. Keys must be declared by domain.ProviderFields.
	Settings map[string]string
	// ExtraSecrets are provider-specific secrets: a non-empty value replaces the
	// stored one, an empty value keeps it.
	ExtraSecrets map[string]string
	// ClearExtraSecrets removes these stored extra secrets.
	ClearExtraSecrets []string
	Enabled           bool
}

// PaymentProviderCredentialService is the application service for credential CRUD.
type PaymentProviderCredentialService struct {
	repo   domain.PaymentProviderCredentialRepository
	logger sharedDomain.Logger
	// gatewayBuilder builds a gateway from a credential for TestConnection
	// (optional; see SetGatewayBuilder).
	gatewayBuilder CredentialGatewayBuilder
}

// NewPaymentProviderCredentialService builds the service.
func NewPaymentProviderCredentialService(repo domain.PaymentProviderCredentialRepository, logger sharedDomain.Logger) *PaymentProviderCredentialService {
	return &PaymentProviderCredentialService{repo: repo, logger: logger}
}

// SupportedGateways returns the payment gateways the platform supports for a
// country — the platform-defined catalog the tenant can configure. Today it returns
// the full set for every country; the per-country mapping is the seam where the
// country-pack/customizations layer plugs in (mirrors the payment-method-catalog
// resolution). Ordered deterministically.
func (s *PaymentProviderCredentialService) SupportedGateways(country string) []domain.PaymentProvider {
	providers := []domain.PaymentProvider{
		domain.PaymentProviderOrangeMoney,
		domain.PaymentProviderWave,
		domain.PaymentProviderMTNMoney,
		domain.PaymentProviderMock,
	}
	if pispiAvailableIn(country) {
		providers = append(providers, domain.PaymentProviderPISPI)
	}
	return providers
}

// uemoaCountries are the eight UEMOA members served by PI-SPI (ISO 3166-1 alpha-2).
var uemoaCountries = map[string]bool{
	"BJ": true, "BF": true, "CI": true, "GW": true, "ML": true, "NE": true, "SN": true, "TG": true,
}

// pispiAvailableIn reports whether PI-SPI is offered for a tenant's country (ISO
// 3166-1 alpha-2): a UEMOA member, or no country recorded yet (such tenants see
// every gateway today).
func pispiAvailableIn(country string) bool {
	c := strings.ToUpper(strings.TrimSpace(country))
	return c == "" || uemoaCountries[c]
}

// isSupported reports whether the platform supports a provider for the country.
func (s *PaymentProviderCredentialService) isSupported(provider domain.PaymentProvider, country string) bool {
	for _, p := range s.SupportedGateways(country) {
		if p == provider {
			return true
		}
	}
	return false
}

// Upsert creates or updates the credential for (tenant, provider, environment).
// On update, secret fields left empty are preserved — so the UI can toggle config
// or rotate a single secret without re-sending the others. The provider must be one
// the platform supports for the tenant's country.
func (s *PaymentProviderCredentialService) Upsert(ctx context.Context, tenantID, userID sharedDomain.ID, country string, in UpsertProviderCredentialInput) (*domain.PaymentProviderCredential, error) {
	if in.Environment == "" {
		in.Environment = domain.ProviderEnvironmentSandbox
	}
	if !domain.IsValidPaymentProvider(string(in.Provider)) {
		return nil, sharedDomain.NewDomainError("invalid_payment_provider", "provider must be one of: orange_money, wave, mtn_momo, mock_momo, pispi")
	}
	if !domain.IsValidProviderEnvironment(string(in.Environment)) {
		return nil, sharedDomain.NewDomainError("invalid_provider_environment", "environment must be sandbox or live")
	}
	if !s.isSupported(in.Provider, country) {
		return nil, sharedDomain.NewDomainError("provider_not_supported_for_country",
			"this payment gateway is not enabled for your country")
	}
	if err := domain.ValidateProviderFieldKeys(in.Provider, in.Settings, in.ExtraSecrets, in.ClearExtraSecrets); err != nil {
		return nil, err
	}

	existing, err := s.find(ctx, tenantID, in.Provider, in.Environment)
	if err != nil {
		return nil, err
	}

	var cred *domain.PaymentProviderCredential
	if existing != nil {
		cred = existing
		cred.MerchantID = in.MerchantID
		cred.BaseURL = in.BaseURL
		// Preserve any secret not re-supplied (empty = keep existing).
		apiKey := firstNonEmpty(in.APIKey, cred.APIKey)
		secret := firstNonEmpty(in.SecretKey, cred.SecretKey)
		webhook := firstNonEmpty(in.WebhookSecret, cred.WebhookSecret)
		cred.SetSecrets(apiKey, secret, webhook, userID)
		if in.Settings != nil {
			cred.Settings = in.Settings
		}
		cred.SetExtraSecrets(in.ExtraSecrets, in.ClearExtraSecrets, userID)
		if in.Enabled {
			cred.Enable(userID)
		} else {
			cred.Disable(userID)
		}
	} else {
		c, cErr := domain.NewPaymentProviderCredential(tenantID, userID, in.Provider, in.Environment, in.MerchantID, in.BaseURL)
		if cErr != nil {
			return nil, cErr
		}
		c.SetSecrets(in.APIKey, in.SecretKey, in.WebhookSecret, userID)
		c.Settings = in.Settings
		c.SetExtraSecrets(in.ExtraSecrets, nil, userID)
		if in.Enabled {
			c.Enable(userID)
		}
		cred = c
	}

	if cred.Enabled {
		if err := requireProviderFields(cred); err != nil {
			return nil, err
		}
	}
	if err := s.repo.Upsert(ctx, cred); err != nil {
		return nil, err
	}
	return cred, nil
}

// requireProviderFields refuses to enable a credential whose provider-specific
// required fields are missing for its environment.
func requireProviderFields(c *domain.PaymentProviderCredential) error {
	if missing := domain.MissingRequiredProviderFields(c); len(missing) > 0 {
		return sharedDomain.NewDomainError("provider_setting_required",
			"required fields are missing: "+strings.Join(missing, ", "))
	}
	return nil
}

// List returns all credentials for the tenant. Secrets are decrypted in memory —
// the caller MUST mask them before returning to a client.
func (s *PaymentProviderCredentialService) List(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.PaymentProviderCredential, error) {
	return s.repo.List(ctx, tenantID)
}

// EnabledProviders returns the tenant's ENABLED gateway providers, intersected
// with the platform's SupportedGateways for the country — the set a renter may
// actually choose at payment time. Deduplicated (a provider can have both a
// sandbox and a live credential enabled) and never exposes secrets, ids, or
// disabled/unsupported providers. Shared by the admin-facing "available vs
// configured" views and the renter-facing enabled-gateways projection so the
// two can never disagree about what's actually usable.
func (s *PaymentProviderCredentialService) EnabledProviders(ctx context.Context, tenantID sharedDomain.ID, country string) ([]domain.PaymentProvider, error) {
	creds, err := s.List(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	supported := make(map[domain.PaymentProvider]bool, len(s.SupportedGateways(country)))
	for _, p := range s.SupportedGateways(country) {
		supported[p] = true
	}
	seen := make(map[domain.PaymentProvider]bool)
	out := make([]domain.PaymentProvider, 0, len(creds))
	for _, c := range creds {
		if !c.Enabled || !supported[c.Provider] || seen[c.Provider] {
			continue
		}
		seen[c.Provider] = true
		out = append(out, c.Provider)
	}
	return out, nil
}

// SetEnabled enables/disables a credential (by provider + environment) without
// touching its secrets.
func (s *PaymentProviderCredentialService) SetEnabled(ctx context.Context, tenantID, userID sharedDomain.ID, provider domain.PaymentProvider, environment domain.ProviderEnvironment, enabled bool) (*domain.PaymentProviderCredential, error) {
	if environment == "" {
		environment = domain.ProviderEnvironmentSandbox
	}
	c, err := s.find(ctx, tenantID, provider, environment)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, domain.ErrProviderNotConfigured
	}
	if enabled {
		if err := requireProviderFields(c); err != nil {
			return nil, err
		}
		c.Enable(userID)
	} else {
		c.Disable(userID)
	}
	// c still holds the decrypted secrets from find/List, so Upsert re-encrypts and
	// preserves them.
	if err := s.repo.Upsert(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *PaymentProviderCredentialService) find(ctx context.Context, tenantID sharedDomain.ID, provider domain.PaymentProvider, env domain.ProviderEnvironment) (*domain.PaymentProviderCredential, error) {
	creds, err := s.repo.List(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	for _, c := range creds {
		if c.Provider == provider && c.Environment == env {
			return c, nil
		}
	}
	return nil, nil
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
