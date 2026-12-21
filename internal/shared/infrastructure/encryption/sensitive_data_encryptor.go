package encryption

import (
	"fmt"
	"os"
)

// SensitiveDataEncryptionEnabled reports whether sensitive data is encrypted at
// rest. Only an explicit SENSITIVE_DATA_ENCRYPTION_ENABLED=false turns it off.
func SensitiveDataEncryptionEnabled() bool {
	return os.Getenv("SENSITIVE_DATA_ENCRYPTION_ENABLED") != "false"
}

// NewSensitiveDataEncryptor builds the FieldEncryptor the modules use for
// sensitive data (bank account numbers, renter and owner identity details).
//
//   - SENSITIVE_DATA_ENCRYPTION_ENABLED=false: (nil, nil). The opt-out is
//     explicit and stays allowed.
//   - the key provider cannot be built (no key outside development, Vault
//     unreachable, bad key): an error. The caller must stop the application:
//     carrying on would write sensitive data in clear.
//   - otherwise: the encryptor.
func NewSensitiveDataEncryptor() (*FieldEncryptor, error) {
	if !SensitiveDataEncryptionEnabled() {
		return nil, nil
	}
	keyProvider, err := NewKeyProviderWithFallback()
	if err != nil {
		return nil, fmt.Errorf("sensitive data encryption is enabled but its key is unavailable (set ENCRYPTION_MASTER_KEY or Vault, or SENSITIVE_DATA_ENCRYPTION_ENABLED=false to turn it off): %w", err)
	}
	return NewFieldEncryptor(keyProvider), nil
}
