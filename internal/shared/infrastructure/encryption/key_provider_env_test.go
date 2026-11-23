package encryption

import (
	"strings"
	"testing"
)

// A random key is lost on restart: data encrypted with it can never be
// decrypted again. Outside development the provider must refuse it.
func TestLocalKeyProvider_RandomKeyOnlyInDevelopment(t *testing.T) {
	cases := []struct {
		appEnv, serverEnv string
		wantErr           bool
	}{
		{"", "", false},
		{"development", "", false},
		{"", "development", false},
		{"test", "", false},
		{"production", "", true},
		{"staging", "", true},
		{"production", "development", true}, // APP_ENV wins: SERVER_ENV defaults to development
	}
	for _, c := range cases {
		t.Setenv("ENCRYPTION_MASTER_KEY", "")
		t.Setenv("APP_ENV", c.appEnv)
		t.Setenv("SERVER_ENV", c.serverEnv)

		_, err := NewLocalKeyProvider(nil)

		if c.wantErr {
			if err == nil || !strings.Contains(err.Error(), "random key") {
				t.Errorf("APP_ENV=%q SERVER_ENV=%q: err = %v, want a refusal", c.appEnv, c.serverEnv, err)
			}
		} else if err != nil {
			t.Errorf("APP_ENV=%q SERVER_ENV=%q: unexpected error %v", c.appEnv, c.serverEnv, err)
		}
	}
}

// With USE_VAULT_ENCRYPTION=true, a Vault that cannot be reached must stop
// startup, not fall back to a local (possibly random) key.
func TestKeyProviderWithFallback_VaultFailureIsAnError(t *testing.T) {
	t.Setenv("USE_VAULT_ENCRYPTION", "true")
	t.Setenv("VAULT_ADDR", "http://127.0.0.1:1")
	t.Setenv("VAULT_TOKEN", "")
	t.Setenv("VAULT_ROLE_ID", "role")     // AppRole: the provider logs in at
	t.Setenv("VAULT_SECRET_ID", "secret") // construction, which fails here
	t.Setenv("APP_ENV", "development")

	if _, err := NewKeyProviderWithFallback(); err == nil {
		t.Fatal("expected an error when Vault is enabled but unreachable")
	}
}
