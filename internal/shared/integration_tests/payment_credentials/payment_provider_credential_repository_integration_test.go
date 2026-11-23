//go:build integration

package payment_credentials

import (
	"bytes"
	"context"
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	"maagi/internal/modules/financial/infrastructure/repositories"
	shared "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/encryption"
)

const (
	testCert = "-----BEGIN CERTIFICATE-----\nMIIBtestcert\n-----END CERTIFICATE-----"
	testKey  = "-----BEGIN PRIVATE KEY-----\nMIIBtestkey\n-----END PRIVATE KEY-----"
)

func newRepo(t *testing.T, f *fixture) domain.PaymentProviderCredentialRepository {
	t.Helper()
	t.Setenv("PAYCRED_TEST_KEY", base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{7}, 32)))
	kp, err := encryption.NewLocalKeyProvider(&encryption.LocalKeyProviderConfig{
		EnvKeyName: "PAYCRED_TEST_KEY", EnvVersionName: "PAYCRED_TEST_KEY_VERSION",
	})
	require.NoError(t, err)
	return repositories.NewPaymentProviderCredentialRepository(f.pool, encryption.NewFieldEncryptor(kp))
}

func newPISPICredential(t *testing.T, tenant shared.ID, env domain.ProviderEnvironment) *domain.PaymentProviderCredential {
	t.Helper()
	by := shared.NewID()
	c, err := domain.NewPaymentProviderCredential(tenant, by, domain.PaymentProviderPISPI, env, "agency-shid", "https://sandbox.pispi.test")
	require.NoError(t, err)
	c.SetSecrets("api-key-1234", "client-secret-5678", "webhook-secret-9012", by)
	c.Settings = map[string]string{
		domain.PISPIFieldClientID:        "client-abc",
		domain.PISPIFieldTokenURL:        "https://auth.pispi.test/token",
		domain.PISPIFieldParticipantCode: "CI001",
	}
	c.SetExtraSecrets(map[string]string{domain.PISPIFieldClientCert: testCert, domain.PISPIFieldClientKey: testKey}, nil, by)
	c.Enable(by)
	return c
}

// A PI-SPI credential round-trips: fixed secrets, settings and extra secrets
// come back decrypted and equal; the stored bytes are ciphertext.
func TestPaymentProviderCredentialRepository_PISPIRoundTripIntegration(t *testing.T) {
	f := newFixture(t)
	repo := newRepo(t, f)
	in := newPISPICredential(t, f.tenA, domain.ProviderEnvironmentLive)
	require.NoError(t, repo.Upsert(ctxFor(f.tenA), in))

	got, err := repo.GetEnabled(ctxFor(f.tenA), f.tenA, domain.PaymentProviderPISPI, domain.ProviderEnvironmentLive)
	require.NoError(t, err)
	assert.Equal(t, "agency-shid", got.MerchantID)
	assert.Equal(t, "api-key-1234", got.APIKey)
	assert.Equal(t, "client-secret-5678", got.SecretKey)
	assert.Equal(t, "webhook-secret-9012", got.WebhookSecret)
	assert.Equal(t, in.Settings, got.Settings)
	assert.Equal(t, map[string]string{domain.PISPIFieldClientCert: testCert, domain.PISPIFieldClientKey: testKey}, got.ExtraSecrets)
	assert.NotNil(t, got.RotatedAt)

	// Raw columns (read as the container superuser, bypassing RLS): the extra
	// secrets are ciphertext; the settings are plain JSONB.
	var rawExtra []byte
	var rawSettings string
	require.NoError(t, f.pool.QueryRow(context.Background(),
		`SELECT encrypted_extra_secrets, settings::text FROM financial.payment_provider_credentials WHERE id = $1`,
		in.ID.String()).Scan(&rawExtra, &rawSettings))
	assert.NotEmpty(t, rawExtra)
	assert.NotContains(t, string(rawExtra), "BEGIN CERTIFICATE")
	assert.NotContains(t, string(rawExtra), "MIIBtestkey")
	assert.Contains(t, rawSettings, "client-abc")
}

// Wave/Orange credentials have no extra fields: the column stays NULL, settings
// is {}, and both read back as empty maps.
func TestPaymentProviderCredentialRepository_NoExtrasReadEmptyIntegration(t *testing.T) {
	f := newFixture(t)
	repo := newRepo(t, f)
	by := shared.NewID()
	c, err := domain.NewPaymentProviderCredential(f.tenA, by, domain.PaymentProviderWave, domain.ProviderEnvironmentSandbox, "M1", "https://wave.test")
	require.NoError(t, err)
	c.SetSecrets("k", "s", "w", by)
	c.Enable(by)
	require.NoError(t, repo.Upsert(ctxFor(f.tenA), c))

	var extraIsNull bool
	var settings string
	require.NoError(t, f.pool.QueryRow(context.Background(),
		`SELECT encrypted_extra_secrets IS NULL, settings::text FROM financial.payment_provider_credentials WHERE id = $1`,
		c.ID.String()).Scan(&extraIsNull, &settings))
	assert.True(t, extraIsNull)
	assert.Equal(t, "{}", settings)

	got, err := repo.GetEnabled(ctxFor(f.tenA), f.tenA, domain.PaymentProviderWave, domain.ProviderEnvironmentSandbox)
	require.NoError(t, err)
	assert.Empty(t, got.Settings)
	assert.Empty(t, got.ExtraSecrets)
	assert.Equal(t, "k", got.APIKey)
}

// Updating keeps the row (unique tenant/provider/environment) and replaces the
// extra secrets as a whole; clearing one removes it from storage.
func TestPaymentProviderCredentialRepository_UpdateExtraSecretsIntegration(t *testing.T) {
	f := newFixture(t)
	repo := newRepo(t, f)
	c := newPISPICredential(t, f.tenA, domain.ProviderEnvironmentLive)
	require.NoError(t, repo.Upsert(ctxFor(f.tenA), c))

	c.SetExtraSecrets(nil, []string{domain.PISPIFieldClientKey}, shared.NewID())
	c.Disable(shared.NewID())
	require.NoError(t, repo.Upsert(ctxFor(f.tenA), c))

	all, err := repo.List(ctxFor(f.tenA), f.tenA)
	require.NoError(t, err)
	require.Len(t, all, 1)
	assert.Equal(t, map[string]string{domain.PISPIFieldClientCert: testCert}, all[0].ExtraSecrets)
	assert.False(t, all[0].Enabled)
}

// Tenant isolation: another tenant sees none of the rows and cannot resolve them.
func TestPaymentProviderCredentialRepository_TenantIsolationIntegration(t *testing.T) {
	f := newFixture(t)
	repo := newRepo(t, f)
	require.NoError(t, repo.Upsert(ctxFor(f.tenA), newPISPICredential(t, f.tenA, domain.ProviderEnvironmentSandbox)))

	other, err := repo.List(ctxFor(f.tenB), f.tenB)
	require.NoError(t, err)
	assert.Empty(t, other)

	_, err = repo.GetEnabled(ctxFor(f.tenB), f.tenB, domain.PaymentProviderPISPI, domain.ProviderEnvironmentSandbox)
	assert.ErrorIs(t, err, domain.ErrProviderNotConfigured)
}

// The provider CHECK constraint accepts pispi (above) and still rejects unknown
// providers, staying in step with domain.IsValidPaymentProvider.
func TestPaymentProviderCredentials_ProviderCheckConstraintIntegration(t *testing.T) {
	f := newFixture(t)
	_, err := f.pool.Exec(context.Background(),
		`INSERT INTO financial.payment_provider_credentials (tenant_id, provider, environment, created_by, updated_by)
		 VALUES ($1, 'paypal', 'sandbox', $1, $1)`, f.tenA.String())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "payment_provider_credentials_provider_check")

	for _, p := range []string{"orange_money", "wave", "mtn_momo", "mock_momo", "pispi"} {
		assert.True(t, domain.IsValidPaymentProvider(p), p)
		_, err := f.pool.Exec(context.Background(),
			`INSERT INTO financial.payment_provider_credentials (tenant_id, provider, environment, created_by, updated_by)
			 VALUES ($1, $2, 'sandbox', $1, $1)`, f.tenB.String(), p)
		assert.NoError(t, err, p)
	}
}
