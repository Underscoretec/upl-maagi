package encryption

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Common errors
var (
	ErrKeyNotFound      = errors.New("encryption key not found")
	ErrKeyRevoked       = errors.New("encryption key has been revoked")
	ErrInvalidKeyLength = errors.New("invalid key length: must be 32 bytes for AES-256")
	ErrNoActiveKey      = errors.New("no active encryption key available")
)

// KeyStatus represents the lifecycle state of an encryption key
type KeyStatus string

const (
	KeyStatusActive  KeyStatus = "active"
	KeyStatusRotated KeyStatus = "rotated" // Still valid for decryption
	KeyStatusRevoked KeyStatus = "revoked" // No longer usable
)

// KeyMetadata contains non-sensitive information about a key
type KeyMetadata struct {
	Version    int
	Algorithm  string     // "AES-256-GCM", "AES-256-CTR"
	CreatedAt  time.Time
	ExpiresAt  *time.Time
	Status     KeyStatus
	UsageCount int64 // Number of encryptions performed
}

// KeyProvider defines the interface for encryption key management
type KeyProvider interface {
	// GetCurrentKey returns the active encryption key and its version
	GetCurrentKey() (key []byte, version int, err error)

	// GetKeyByVersion returns a specific key version (for decryption of old data)
	GetKeyByVersion(version int) (key []byte, err error)

	// RotateKey triggers key rotation, returning new version
	RotateKey(ctx context.Context) (newVersion int, err error)

	// GetKeyMetadata returns key info without the key material
	GetKeyMetadata(version int) (*KeyMetadata, error)

	// ListKeyVersions returns all available key versions
	ListKeyVersions(ctx context.Context) ([]KeyMetadata, error)

	// IncrementUsageCount increments the usage counter for a key version
	IncrementUsageCount(version int)
}

// LocalKeyProvider implements KeyProvider using environment variables
// Suitable for development and testing; use Vault in production
type LocalKeyProvider struct {
	mu           sync.RWMutex
	keys         map[int][]byte
	metadata     map[int]*KeyMetadata
	currentVer   int
	usageCounts  map[int]int64
	envKeyName   string
	envVerName   string
}

// LocalKeyProviderConfig holds configuration for LocalKeyProvider
type LocalKeyProviderConfig struct {
	// EnvKeyName is the environment variable name for the master key (base64 encoded)
	// Default: "ENCRYPTION_MASTER_KEY"
	EnvKeyName string

	// EnvVersionName is the environment variable name for the key version
	// Default: "ENCRYPTION_KEY_VERSION"
	EnvVersionName string
}

// NewLocalKeyProvider creates a new LocalKeyProvider from environment variables
func NewLocalKeyProvider(config *LocalKeyProviderConfig) (*LocalKeyProvider, error) {
	if config == nil {
		config = &LocalKeyProviderConfig{}
	}

	envKeyName := config.EnvKeyName
	if envKeyName == "" {
		envKeyName = "ENCRYPTION_MASTER_KEY"
	}

	envVerName := config.EnvVersionName
	if envVerName == "" {
		envVerName = "ENCRYPTION_KEY_VERSION"
	}

	provider := &LocalKeyProvider{
		keys:        make(map[int][]byte),
		metadata:    make(map[int]*KeyMetadata),
		usageCounts: make(map[int]int64),
		envKeyName:  envKeyName,
		envVerName:  envVerName,
	}

	// Load key from environment
	if err := provider.loadFromEnvironment(); err != nil {
		return nil, err
	}

	return provider, nil
}

// loadFromEnvironment loads the encryption key from environment variables
func (p *LocalKeyProvider) loadFromEnvironment() error {
	keyB64 := os.Getenv(p.envKeyName)
	if keyB64 == "" {
		// A random key lives only as long as the process: data encrypted with it
		// cannot be decrypted after a restart. Acceptable in development and tests
		// only; anywhere else the key must come from the environment or Vault.
		if !allowEphemeralKey() {
			return fmt.Errorf("%s is not set and %s is not a development environment: refusing to encrypt with a random key that is lost on restart (set the key, or USE_VAULT_ENCRYPTION=true)", p.envKeyName, deploymentEnv())
		}
		key := make([]byte, 32) // 256 bits for AES-256
		if _, err := rand.Read(key); err != nil {
			return fmt.Errorf("failed to generate random key: %w", err)
		}
		keyB64 = base64.StdEncoding.EncodeToString(key)
	}

	key, err := base64.StdEncoding.DecodeString(keyB64)
	if err != nil {
		return fmt.Errorf("failed to decode encryption key: %w", err)
	}

	if len(key) != 32 {
		return ErrInvalidKeyLength
	}

	versionStr := os.Getenv(p.envVerName)
	version := 1
	if versionStr != "" {
		v, err := strconv.Atoi(versionStr)
		if err != nil {
			return fmt.Errorf("invalid key version: %w", err)
		}
		version = v
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	p.keys[version] = key
	p.metadata[version] = &KeyMetadata{
		Version:   version,
		Algorithm: "AES-256-GCM",
		CreatedAt: time.Now(),
		Status:    KeyStatusActive,
	}
	p.currentVer = version

	return nil
}

// GetCurrentKey returns the active encryption key and its version
func (p *LocalKeyProvider) GetCurrentKey() ([]byte, int, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	if p.currentVer == 0 {
		return nil, 0, ErrNoActiveKey
	}

	key, ok := p.keys[p.currentVer]
	if !ok {
		return nil, 0, ErrNoActiveKey
	}

	// Return a copy to prevent modification
	keyCopy := make([]byte, len(key))
	copy(keyCopy, key)

	return keyCopy, p.currentVer, nil
}

// GetKeyByVersion returns a specific key version (for decryption of old data)
func (p *LocalKeyProvider) GetKeyByVersion(version int) ([]byte, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	key, ok := p.keys[version]
	if !ok {
		return nil, fmt.Errorf("%w: version %d", ErrKeyNotFound, version)
	}

	meta, ok := p.metadata[version]
	if ok && meta.Status == KeyStatusRevoked {
		return nil, fmt.Errorf("%w: version %d", ErrKeyRevoked, version)
	}

	// Return a copy to prevent modification
	keyCopy := make([]byte, len(key))
	copy(keyCopy, key)

	return keyCopy, nil
}

// RotateKey generates a new key and marks the current one as rotated
func (p *LocalKeyProvider) RotateKey(ctx context.Context) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	// Generate new key
	newKey := make([]byte, 32)
	if _, err := rand.Read(newKey); err != nil {
		return 0, fmt.Errorf("failed to generate new key: %w", err)
	}

	newVersion := p.currentVer + 1

	// Mark current key as rotated
	if meta, ok := p.metadata[p.currentVer]; ok {
		meta.Status = KeyStatusRotated
	}

	// Add new key
	p.keys[newVersion] = newKey
	p.metadata[newVersion] = &KeyMetadata{
		Version:   newVersion,
		Algorithm: "AES-256-GCM",
		CreatedAt: time.Now(),
		Status:    KeyStatusActive,
	}
	p.currentVer = newVersion

	return newVersion, nil
}

// GetKeyMetadata returns key info without the key material
func (p *LocalKeyProvider) GetKeyMetadata(version int) (*KeyMetadata, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	meta, ok := p.metadata[version]
	if !ok {
		return nil, fmt.Errorf("%w: version %d", ErrKeyNotFound, version)
	}

	// Return a copy with current usage count
	metaCopy := *meta
	metaCopy.UsageCount = p.usageCounts[version]
	return &metaCopy, nil
}

// ListKeyVersions returns all available key versions
func (p *LocalKeyProvider) ListKeyVersions(ctx context.Context) ([]KeyMetadata, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	versions := make([]KeyMetadata, 0, len(p.metadata))
	for _, meta := range p.metadata {
		metaCopy := *meta
		metaCopy.UsageCount = p.usageCounts[meta.Version]
		versions = append(versions, metaCopy)
	}

	return versions, nil
}

// IncrementUsageCount increments the usage counter for a key version
func (p *LocalKeyProvider) IncrementUsageCount(version int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.usageCounts[version]++
}

// AddKey manually adds a key (useful for testing or migration)
func (p *LocalKeyProvider) AddKey(version int, key []byte, status KeyStatus) error {
	if len(key) != 32 {
		return ErrInvalidKeyLength
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	keyCopy := make([]byte, len(key))
	copy(keyCopy, key)

	p.keys[version] = keyCopy
	p.metadata[version] = &KeyMetadata{
		Version:   version,
		Algorithm: "AES-256-GCM",
		CreatedAt: time.Now(),
		Status:    status,
	}

	if status == KeyStatusActive && version > p.currentVer {
		p.currentVer = version
	}

	return nil
}

// RevokeKey marks a key as revoked (cannot be used for decryption)
func (p *LocalKeyProvider) RevokeKey(version int) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	meta, ok := p.metadata[version]
	if !ok {
		return fmt.Errorf("%w: version %d", ErrKeyNotFound, version)
	}

	if version == p.currentVer {
		return errors.New("cannot revoke the current active key")
	}

	meta.Status = KeyStatusRevoked
	return nil
}

// deploymentEnv returns the environment name: APP_ENV (set by the deployment
// templates), else SERVER_ENV, lower-cased; "" when neither is set.
func deploymentEnv() string {
	if e := os.Getenv("APP_ENV"); e != "" {
		return strings.ToLower(e)
	}
	return strings.ToLower(os.Getenv("SERVER_ENV"))
}

// allowEphemeralKey reports whether a random, process-lifetime key is
// acceptable: only in development or tests (or when no environment is set,
// as in unit tests).
func allowEphemeralKey() bool {
	switch deploymentEnv() {
	case "", "development", "dev", "local", "test":
		return true
	}
	return false
}
