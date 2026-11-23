package encryption

import (
	"fmt"
	"os"
	"strings"
)

// KeyProviderType represents the type of key provider to use
type KeyProviderType string

const (
	KeyProviderTypeLocal KeyProviderType = "local"
	KeyProviderTypeVault KeyProviderType = "vault"
)

// KeyProviderFactoryConfig holds configuration for creating key providers
type KeyProviderFactoryConfig struct {
	// Type specifies which key provider to use
	// Default: auto-detected from USE_VAULT_ENCRYPTION env var
	Type KeyProviderType

	// VaultConfig is the configuration for Vault provider (if Type is "vault")
	VaultConfig *VaultKeyProviderConfig

	// LocalConfig is the configuration for Local provider (if Type is "local")
	LocalConfig *LocalKeyProviderConfig
}

// NewKeyProvider creates a KeyProvider based on configuration
// It auto-detects the appropriate provider if Type is not specified:
// - If USE_VAULT_ENCRYPTION=true and Vault is configured, uses VaultKeyProvider
// - Otherwise, falls back to LocalKeyProvider
func NewKeyProvider(config *KeyProviderFactoryConfig) (KeyProvider, error) {
	if config == nil {
		config = &KeyProviderFactoryConfig{}
	}

	// Auto-detect provider type if not specified
	providerType := config.Type
	if providerType == "" {
		providerType = detectProviderType()
	}

	switch providerType {
	case KeyProviderTypeVault:
		return NewVaultKeyProvider(config.VaultConfig)

	case KeyProviderTypeLocal:
		return NewLocalKeyProvider(config.LocalConfig)

	default:
		return nil, fmt.Errorf("unknown key provider type: %s", providerType)
	}
}

// NewKeyProviderWithFallback creates a KeyProvider with automatic fallback
// If Vault is configured and available, uses Vault; otherwise falls back to Local
func NewKeyProviderWithFallback() (KeyProvider, error) {
	// Check if Vault is configured and should be used
	if shouldUseVault() {
		provider, err := NewVaultKeyProvider(nil)
		if err != nil {
			// Vault is the configured key source: falling back would encrypt with a
			// different key (or a random one) than the data already stored.
			return nil, fmt.Errorf("vault key provider (USE_VAULT_ENCRYPTION=true): %w", err)
		}
		return provider, nil
	}

	// Fallback to local provider
	return NewLocalKeyProvider(nil)
}

// detectProviderType determines which provider to use based on environment
func detectProviderType() KeyProviderType {
	if shouldUseVault() {
		return KeyProviderTypeVault
	}
	return KeyProviderTypeLocal
}

// shouldUseVault checks if Vault should be used based on environment
func shouldUseVault() bool {
	useVault := os.Getenv("USE_VAULT_ENCRYPTION")
	if strings.EqualFold(useVault, "true") || useVault == "1" {
		// Check if Vault is actually configured
		vaultAddr := os.Getenv("VAULT_ADDR")
		vaultToken := os.Getenv("VAULT_TOKEN")
		vaultRoleID := os.Getenv("VAULT_ROLE_ID")
		vaultSecretID := os.Getenv("VAULT_SECRET_ID")

		// Need either a token or AppRole credentials
		hasAuth := vaultToken != "" || (vaultRoleID != "" && vaultSecretID != "")
		return vaultAddr != "" && hasAuth
	}
	return false
}

// MustNewKeyProvider creates a KeyProvider or panics on error
// Useful for initialization code where failure should be fatal
func MustNewKeyProvider(config *KeyProviderFactoryConfig) KeyProvider {
	provider, err := NewKeyProvider(config)
	if err != nil {
		panic(fmt.Sprintf("failed to create key provider: %v", err))
	}
	return provider
}

// MustNewKeyProviderWithFallback creates a KeyProvider with fallback or panics
func MustNewKeyProviderWithFallback() KeyProvider {
	provider, err := NewKeyProviderWithFallback()
	if err != nil {
		panic(fmt.Sprintf("failed to create key provider: %v", err))
	}
	return provider
}
