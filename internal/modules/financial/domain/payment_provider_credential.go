package domain

import (
	"context"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// payment_provider_credential.go — the domain model + persistence contract for a
// tenant's BYO mobile-money gateway credentials (Phase 0 of the mobile-money
// pivot; see docs/proposals/architecture/mobile-money/mobile-money-phase0-design.md §3A).
//
// Persistence is sqlc/pgx on the RLS-fenced financial pool with a Goose migration
// as the schema authority — no GORM (no gorm tags, no TableName()).

// ─── Enums ───────────────────────────────────────────────────────────────────

// PaymentProvider identifies a mobile-money rail whose credentials a tenant holds.
// Distinct from domain.PaymentMethod: this keys the gateway adapter + credential
// row, and includes mock_momo (a test rail with no real operator).
type PaymentProvider string

const (
	PaymentProviderOrangeMoney PaymentProvider = "orange_money"
	PaymentProviderWave        PaymentProvider = "wave"
	PaymentProviderMTNMoney    PaymentProvider = "mtn_momo"
	PaymentProviderMock        PaymentProvider = "mock_momo"
	// PaymentProviderPISPI is the BCEAO instant-payment rail (PI-SPI), reached
	// through the agency's own bank or EME (its PI-SPI participant).
	PaymentProviderPISPI PaymentProvider = "pispi"
)

// IsValidPaymentProvider reports whether s is a recognised PaymentProvider.
// Mirrors the CHECK constraint on financial.payment_provider_credentials.provider.
func IsValidPaymentProvider(s string) bool {
	switch PaymentProvider(s) {
	case PaymentProviderOrangeMoney, PaymentProviderWave, PaymentProviderMTNMoney, PaymentProviderMock, PaymentProviderPISPI:
		return true
	}
	return false
}

// ProviderEnvironment selects sandbox vs live credentials for a provider.
type ProviderEnvironment string

const (
	ProviderEnvironmentSandbox ProviderEnvironment = "sandbox"
	ProviderEnvironmentLive    ProviderEnvironment = "live"
)

// IsValidProviderEnvironment reports whether s is a recognised ProviderEnvironment.
func IsValidProviderEnvironment(s string) bool {
	switch ProviderEnvironment(s) {
	case ProviderEnvironmentSandbox, ProviderEnvironmentLive:
		return true
	}
	return false
}

// ─── Aggregate ────────────────────────────────────────────────────────────────

// PaymentProviderCredential holds one tenant's credentials for a single provider
// + environment.
//
// The secret fields (APIKey / SecretKey / WebhookSecret) carry PLAINTEXT in
// memory only. The repository is solely responsible for encrypting them at rest
// (AES-256-GCM via FieldEncryptor) and decrypting on read — the domain never
// touches ciphertext, and these values must never be logged or returned in
// plaintext by read APIs.
type PaymentProviderCredential struct {
	sharedDomain.AggregateRoot

	Provider    PaymentProvider
	Environment ProviderEnvironment

	// Non-secret operator config.
	MerchantID string
	BaseURL    string

	// Plaintext secrets (encrypted by the repository before persistence).
	APIKey        string
	SecretKey     string
	WebhookSecret string

	// Settings are non-secret, provider-specific values (e.g. PI-SPI client_id,
	// token_url, participant_code); keys are declared by ProviderFields.
	Settings map[string]string
	// ExtraSecrets are provider-specific secrets beyond the three above (e.g. the
	// PI-SPI mTLS certificate and key), stored as one encrypted JSON object.
	ExtraSecrets map[string]string

	Enabled   bool
	RotatedAt *time.Time
}

// NewPaymentProviderCredential creates a credential row with validated provider +
// environment. Secrets are set separately via SetSecrets so the constructor never
// requires plaintext to exist at call sites that only manage config.
func NewPaymentProviderCredential(
	tenantID sharedDomain.ID,
	createdBy sharedDomain.ID,
	provider PaymentProvider,
	environment ProviderEnvironment,
	merchantID string,
	baseURL string,
) (*PaymentProviderCredential, error) {
	if tenantID.IsEmpty() {
		return nil, sharedDomain.NewDomainError("invalid_tenant_id", "tenant_id is required")
	}
	if !IsValidPaymentProvider(string(provider)) {
		return nil, sharedDomain.NewDomainError("invalid_payment_provider",
			"provider must be one of: orange_money, wave, mtn_momo, mock_momo, pispi")
	}
	if environment == "" {
		environment = ProviderEnvironmentSandbox
	}
	if !IsValidProviderEnvironment(string(environment)) {
		return nil, sharedDomain.NewDomainError("invalid_provider_environment",
			"environment must be one of: sandbox, live")
	}

	return &PaymentProviderCredential{
		AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, createdBy),
		Provider:      provider,
		Environment:   environment,
		MerchantID:    merchantID,
		BaseURL:       baseURL,
		Enabled:       false,
	}, nil
}

// SetSecrets replaces the plaintext secrets and records the rotation. Passing an
// empty string clears that secret. Marks the row rotated.
func (c *PaymentProviderCredential) SetSecrets(apiKey, secretKey, webhookSecret string, by sharedDomain.ID) {
	now := time.Now().UTC()
	c.APIKey = apiKey
	c.SecretKey = secretKey
	c.WebhookSecret = webhookSecret
	c.RotatedAt = &now
	c.UpdatedBy = by
	c.UpdatedAt = now
	c.IncrementVersion()
}

// SetExtraSecrets merges provider-specific secrets: a non-empty value replaces
// the stored one, an empty value keeps it, and every key in clear is removed.
// Marks the row rotated when anything changed.
func (c *PaymentProviderCredential) SetExtraSecrets(values map[string]string, clear []string, by sharedDomain.ID) {
	if c.ExtraSecrets == nil {
		c.ExtraSecrets = map[string]string{}
	}
	changed := false
	for k, v := range values {
		if v == "" || c.ExtraSecrets[k] == v {
			continue
		}
		c.ExtraSecrets[k] = v
		changed = true
	}
	for _, k := range clear {
		if _, ok := c.ExtraSecrets[k]; ok {
			delete(c.ExtraSecrets, k)
			changed = true
		}
	}
	if !changed {
		return
	}
	now := time.Now().UTC()
	c.RotatedAt = &now
	c.UpdatedBy = by
	c.UpdatedAt = now
	c.IncrementVersion()
}

// Enable turns the credential on so the GatewayResolver will build an adapter from it.
func (c *PaymentProviderCredential) Enable(by sharedDomain.ID) {
	c.Enabled = true
	c.UpdatedBy = by
	c.UpdatedAt = time.Now().UTC()
	c.IncrementVersion()
}

// Disable turns the credential off; the resolver then treats the provider as not
// configured for the tenant.
func (c *PaymentProviderCredential) Disable(by sharedDomain.ID) {
	c.Enabled = false
	c.UpdatedBy = by
	c.UpdatedAt = time.Now().UTC()
	c.IncrementVersion()
}

// ─── Repository errors ────────────────────────────────────────────────────────

// ErrProviderNotConfigured is returned when no enabled credential exists for a
// tenant/provider/environment — the resolver cannot build a gateway.
var ErrProviderNotConfigured = sharedDomain.NewDomainError(
	"provider_not_configured",
	"no enabled payment-provider credentials for this tenant/provider/environment",
)

// ─── Repository interface ─────────────────────────────────────────────────────

// PaymentProviderCredentialRepository is the persistence contract for
// PaymentProviderCredential. Implementations are RLS-scoped (tenant isolation)
// and handle encryption/decryption of the secret fields transparently.
type PaymentProviderCredentialRepository interface {
	// GetEnabled returns the ENABLED credential for the tenant/provider/environment,
	// with secrets decrypted. Returns ErrProviderNotConfigured when none exists or
	// the row is disabled.
	GetEnabled(ctx context.Context, tenantID sharedDomain.ID, provider PaymentProvider, environment ProviderEnvironment) (*PaymentProviderCredential, error)

	// Upsert inserts or updates the row for (tenant_id, provider, environment),
	// encrypting the secret fields. The caller sets TenantID via the constructor.
	Upsert(ctx context.Context, c *PaymentProviderCredential) error

	// List returns all credential rows for the tenant (secrets decrypted). Callers
	// that surface these MUST mask the secrets — never return plaintext to clients.
	List(ctx context.Context, tenantID sharedDomain.ID) ([]*PaymentProviderCredential, error)

	// Disable marks the credential disabled without deleting it.
	Disable(ctx context.Context, tenantID sharedDomain.ID, provider PaymentProvider, environment ProviderEnvironment, by sharedDomain.ID) error
}
