package domain

import (
	"testing"

	sharedDomain "maagi/internal/shared/domain"
)

func TestNewPaymentProviderCredential_Validation(t *testing.T) {
	tenant := sharedDomain.NewID()
	by := sharedDomain.NewID()

	t.Run("valid", func(t *testing.T) {
		c, err := NewPaymentProviderCredential(tenant, by, PaymentProviderOrangeMoney, ProviderEnvironmentSandbox, "M1", "https://api")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if c.Provider != PaymentProviderOrangeMoney || c.Environment != ProviderEnvironmentSandbox {
			t.Fatalf("fields not set: %+v", c)
		}
		if c.Enabled {
			t.Fatalf("new credential must be disabled by default")
		}
		if c.TenantID != tenant {
			t.Fatalf("tenant not set")
		}
	})

	t.Run("defaults environment to sandbox", func(t *testing.T) {
		c, err := NewPaymentProviderCredential(tenant, by, PaymentProviderWave, "", "", "")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if c.Environment != ProviderEnvironmentSandbox {
			t.Fatalf("expected sandbox default, got %q", c.Environment)
		}
	})

	t.Run("rejects empty tenant", func(t *testing.T) {
		if _, err := NewPaymentProviderCredential(sharedDomain.ID{}, by, PaymentProviderWave, ProviderEnvironmentLive, "", ""); err == nil {
			t.Fatalf("expected error for empty tenant")
		}
	})

	t.Run("rejects invalid provider", func(t *testing.T) {
		if _, err := NewPaymentProviderCredential(tenant, by, PaymentProvider("visa"), ProviderEnvironmentLive, "", ""); err == nil {
			t.Fatalf("expected error for invalid provider")
		}
	})

	t.Run("rejects invalid environment", func(t *testing.T) {
		if _, err := NewPaymentProviderCredential(tenant, by, PaymentProviderMock, ProviderEnvironment("prod"), "", ""); err == nil {
			t.Fatalf("expected error for invalid environment")
		}
	})
}

func TestPaymentProviderCredential_SetSecretsAndLifecycle(t *testing.T) {
	tenant := sharedDomain.NewID()
	by := sharedDomain.NewID()
	c, err := NewPaymentProviderCredential(tenant, by, PaymentProviderOrangeMoney, ProviderEnvironmentLive, "M1", "https://api")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	other := sharedDomain.NewID()
	c.SetSecrets("api-key", "secret-key", "wh-secret", other)
	if c.APIKey != "api-key" || c.SecretKey != "secret-key" || c.WebhookSecret != "wh-secret" {
		t.Fatalf("secrets not set: %+v", c)
	}
	if c.RotatedAt == nil {
		t.Fatalf("RotatedAt should be set after SetSecrets")
	}
	if c.UpdatedBy != other {
		t.Fatalf("UpdatedBy not recorded")
	}

	c.Enable(by)
	if !c.Enabled {
		t.Fatalf("Enable did not set Enabled")
	}
	c.Disable(by)
	if c.Enabled {
		t.Fatalf("Disable did not clear Enabled")
	}
}

func TestIsValidPaymentProviderAndEnvironment(t *testing.T) {
	for _, p := range []string{"orange_money", "wave", "mtn_momo", "mock_momo"} {
		if !IsValidPaymentProvider(p) {
			t.Errorf("expected %q to be valid provider", p)
		}
	}
	if IsValidPaymentProvider("paypal") {
		t.Errorf("paypal must be invalid")
	}
	if !IsValidProviderEnvironment("sandbox") || !IsValidProviderEnvironment("live") {
		t.Errorf("sandbox/live must be valid")
	}
	if IsValidProviderEnvironment("staging") {
		t.Errorf("staging must be invalid")
	}
}
