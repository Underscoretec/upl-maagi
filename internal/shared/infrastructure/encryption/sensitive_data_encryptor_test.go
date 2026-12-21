package encryption

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestNewSensitiveDataEncryptor(t *testing.T) {
	validKey := base64.StdEncoding.EncodeToString(make([]byte, 32))

	t.Run("explicit opt-out returns no encryptor and no error", func(t *testing.T) {
		t.Setenv("SENSITIVE_DATA_ENCRYPTION_ENABLED", "false")
		t.Setenv("APP_ENV", "production")
		t.Setenv("ENCRYPTION_MASTER_KEY", "")
		enc, err := NewSensitiveDataEncryptor()
		if err != nil || enc != nil {
			t.Fatalf("got (%v, %v), want (nil, nil)", enc, err)
		}
	})

	t.Run("key available gives an encryptor", func(t *testing.T) {
		t.Setenv("SENSITIVE_DATA_ENCRYPTION_ENABLED", "")
		t.Setenv("APP_ENV", "production")
		t.Setenv("ENCRYPTION_MASTER_KEY", validKey)
		enc, err := NewSensitiveDataEncryptor()
		if err != nil || enc == nil {
			t.Fatalf("got (%v, %v), want an encryptor", enc, err)
		}
	})

	t.Run("missing key outside development is an error", func(t *testing.T) {
		t.Setenv("SENSITIVE_DATA_ENCRYPTION_ENABLED", "true")
		t.Setenv("APP_ENV", "production")
		t.Setenv("ENCRYPTION_MASTER_KEY", "")
		enc, err := NewSensitiveDataEncryptor()
		if err == nil || enc != nil {
			t.Fatalf("got (%v, %v), want an error and no encryptor", enc, err)
		}
		if !strings.Contains(err.Error(), "ENCRYPTION_MASTER_KEY") {
			t.Errorf("error should say how to fix it: %v", err)
		}
	})

	t.Run("invalid key is an error", func(t *testing.T) {
		t.Setenv("SENSITIVE_DATA_ENCRYPTION_ENABLED", "")
		t.Setenv("APP_ENV", "production")
		t.Setenv("ENCRYPTION_MASTER_KEY", "not-base64!!")
		if enc, err := NewSensitiveDataEncryptor(); err == nil || enc != nil {
			t.Fatalf("got (%v, %v), want an error", enc, err)
		}
	})

	t.Run("development without a key still starts (ephemeral key)", func(t *testing.T) {
		t.Setenv("SENSITIVE_DATA_ENCRYPTION_ENABLED", "")
		t.Setenv("APP_ENV", "development")
		t.Setenv("ENCRYPTION_MASTER_KEY", "")
		enc, err := NewSensitiveDataEncryptor()
		if err != nil || enc == nil {
			t.Fatalf("got (%v, %v), want an encryptor", enc, err)
		}
	})
}
