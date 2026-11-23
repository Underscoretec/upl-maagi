package encryption

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Errors specific to Vault provider
var (
	ErrVaultNotConfigured  = errors.New("vault is not configured: missing VAULT_ADDR or authentication")
	ErrVaultNotImplemented = errors.New("vault integration not fully implemented")
	ErrVaultUnavailable    = errors.New("vault server is unavailable")
)

// VaultKeyProviderConfig holds configuration for VaultKeyProvider
type VaultKeyProviderConfig struct {
	// VaultAddr is the Vault server address (e.g., "http://localhost:8200")
	// Default: VAULT_ADDR env var or "http://localhost:8200"
	VaultAddr string

	// Token is the Vault token for authentication (for dev mode)
	// Default: VAULT_TOKEN env var
	Token string

	// RoleID is the AppRole Role ID for authentication (recommended for production)
	// Default: VAULT_ROLE_ID env var
	RoleID string

	// SecretID is the AppRole Secret ID for authentication
	// Default: VAULT_SECRET_ID env var
	SecretID string

	// KeyPath is the path to encryption keys in Vault KV v2
	// Default: "secret/data/maagi/encryption/keys"
	KeyPath string

	// ConfigPath is the path to encryption config in Vault KV v2
	// Default: "secret/data/maagi/encryption/config"
	ConfigPath string

	// TokenTTL is how long to cache the Vault token before renewal
	// Default: 55 minutes (assuming 1 hour token TTL)
	TokenTTL time.Duration

	// CacheTTL is how long to cache keys locally
	// Default: 5 minutes
	CacheTTL time.Duration

	// HTTPClient is the HTTP client to use for Vault requests
	// Default: http.Client with 30s timeout
	HTTPClient *http.Client
}

// VaultKeyProvider implements KeyProvider using HashiCorp Vault KV v2 secrets engine
type VaultKeyProvider struct {
	config      VaultKeyProviderConfig
	mu          sync.RWMutex
	token       string
	tokenExpiry time.Time
	keyCache    map[int]*cachedKey
	currentVer  int
	lastRefresh time.Time
	usageCounts map[int]int64
}

type cachedKey struct {
	key       []byte
	metadata  *KeyMetadata
	expiresAt time.Time
}

// vaultResponse represents a generic Vault API response
type vaultResponse struct {
	Data      json.RawMessage `json:"data"`
	RequestID string          `json:"request_id"`
	Errors    []string        `json:"errors,omitempty"`
}

// vaultKVData represents the KV v2 data wrapper
type vaultKVData struct {
	Data     map[string]interface{} `json:"data"`
	Metadata map[string]interface{} `json:"metadata"`
}

// vaultAuthResponse represents the auth response
type vaultAuthResponse struct {
	Auth struct {
		ClientToken   string   `json:"client_token"`
		Accessor      string   `json:"accessor"`
		Policies      []string `json:"policies"`
		LeaseDuration int      `json:"lease_duration"`
		Renewable     bool     `json:"renewable"`
	} `json:"auth"`
}

// NewVaultKeyProvider creates a new VaultKeyProvider
func NewVaultKeyProvider(config *VaultKeyProviderConfig) (*VaultKeyProvider, error) {
	if config == nil {
		config = &VaultKeyProviderConfig{}
	}

	// Apply defaults from environment
	if config.VaultAddr == "" {
		config.VaultAddr = os.Getenv("VAULT_ADDR")
		if config.VaultAddr == "" {
			config.VaultAddr = "http://localhost:8200"
		}
	}

	if config.Token == "" {
		config.Token = os.Getenv("VAULT_TOKEN")
	}

	if config.RoleID == "" {
		config.RoleID = os.Getenv("VAULT_ROLE_ID")
	}

	if config.SecretID == "" {
		config.SecretID = os.Getenv("VAULT_SECRET_ID")
	}

	if config.KeyPath == "" {
		config.KeyPath = "secret/data/maagi/encryption/keys"
	}

	if config.ConfigPath == "" {
		config.ConfigPath = "secret/data/maagi/encryption/config"
	}

	if config.TokenTTL == 0 {
		config.TokenTTL = 55 * time.Minute
	}

	if config.CacheTTL == 0 {
		config.CacheTTL = 5 * time.Minute
	}

	if config.HTTPClient == nil {
		config.HTTPClient = &http.Client{
			Timeout: 30 * time.Second,
		}
	}

	// Validate we have some form of authentication
	if config.Token == "" && (config.RoleID == "" || config.SecretID == "") {
		return nil, ErrVaultNotConfigured
	}

	provider := &VaultKeyProvider{
		config:      *config,
		keyCache:    make(map[int]*cachedKey),
		usageCounts: make(map[int]int64),
	}

	// If a token is provided directly, use it
	if config.Token != "" {
		provider.token = config.Token
		provider.tokenExpiry = time.Now().Add(config.TokenTTL)
	}

	// Try to authenticate
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := provider.authenticate(ctx); err != nil {
		return nil, fmt.Errorf("failed to authenticate with Vault: %w", err)
	}

	// Load current version
	if err := provider.refreshCurrentVersion(ctx); err != nil {
		// Not fatal - might be first initialization
		provider.currentVer = 1
	}

	return provider, nil
}

// authenticate performs authentication with Vault
func (p *VaultKeyProvider) authenticate(ctx context.Context) error {
	// If we have a valid token, no need to re-authenticate
	p.mu.RLock()
	hasValidToken := p.token != "" && time.Now().Before(p.tokenExpiry)
	p.mu.RUnlock()

	if hasValidToken {
		return nil
	}

	// If we have a static token, use it
	if p.config.Token != "" {
		p.mu.Lock()
		p.token = p.config.Token
		p.tokenExpiry = time.Now().Add(p.config.TokenTTL)
		p.mu.Unlock()
		return nil
	}

	// Use AppRole authentication
	if p.config.RoleID != "" && p.config.SecretID != "" {
		return p.authenticateAppRole(ctx)
	}

	return ErrVaultNotConfigured
}

// authenticateAppRole performs AppRole authentication
func (p *VaultKeyProvider) authenticateAppRole(ctx context.Context) error {
	url := fmt.Sprintf("%s/v1/auth/approle/login", p.config.VaultAddr)

	payload := map[string]string{
		"role_id":   p.config.RoleID,
		"secret_id": p.config.SecretID,
	}
	payloadBytes, _ := json.Marshal(payload)

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(payloadBytes))
	if err != nil {
		return fmt.Errorf("failed to create auth request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.config.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("auth request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("auth failed with status %d: %s", resp.StatusCode, string(body))
	}

	var authResp vaultAuthResponse
	if err := json.NewDecoder(resp.Body).Decode(&authResp); err != nil {
		return fmt.Errorf("failed to decode auth response: %w", err)
	}

	p.mu.Lock()
	p.token = authResp.Auth.ClientToken
	// Use lease duration if available, otherwise use configured TTL
	ttl := p.config.TokenTTL
	if authResp.Auth.LeaseDuration > 0 {
		ttl = time.Duration(authResp.Auth.LeaseDuration-300) * time.Second // 5 min buffer
		if ttl < time.Minute {
			ttl = time.Minute
		}
	}
	p.tokenExpiry = time.Now().Add(ttl)
	p.mu.Unlock()

	return nil
}

// refreshCurrentVersion loads the current key version from Vault
func (p *VaultKeyProvider) refreshCurrentVersion(ctx context.Context) error {
	data, err := p.readFromVault(ctx, p.config.ConfigPath)
	if err != nil {
		// If config doesn't exist yet, default to version 1
		return err
	}

	if ver, ok := data["current_version"]; ok {
		switch v := ver.(type) {
		case float64:
			p.mu.Lock()
			p.currentVer = int(v)
			p.mu.Unlock()
		case int:
			p.mu.Lock()
			p.currentVer = v
			p.mu.Unlock()
		case string:
			parsed, err := strconv.Atoi(v)
			if err != nil {
				return fmt.Errorf("invalid current_version value: %s", v)
			}
			p.mu.Lock()
			p.currentVer = parsed
			p.mu.Unlock()
		}
	}

	p.mu.Lock()
	p.lastRefresh = time.Now()
	p.mu.Unlock()

	return nil
}

// readFromVault reads data from a Vault KV v2 path
func (p *VaultKeyProvider) readFromVault(ctx context.Context, path string) (map[string]interface{}, error) {
	if err := p.authenticate(ctx); err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s/v1/%s", p.config.VaultAddr, path)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	p.mu.RLock()
	req.Header.Set("X-Vault-Token", p.token)
	p.mu.RUnlock()

	resp, err := p.config.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, ErrKeyNotFound
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("vault request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var vaultResp vaultResponse
	if err := json.NewDecoder(resp.Body).Decode(&vaultResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if len(vaultResp.Errors) > 0 {
		return nil, fmt.Errorf("vault errors: %v", vaultResp.Errors)
	}

	var kvData vaultKVData
	if err := json.Unmarshal(vaultResp.Data, &kvData); err != nil {
		return nil, fmt.Errorf("failed to decode KV data: %w", err)
	}

	return kvData.Data, nil
}

// writeToVault writes data to a Vault KV v2 path
func (p *VaultKeyProvider) writeToVault(ctx context.Context, path string, data map[string]interface{}) error {
	if err := p.authenticate(ctx); err != nil {
		return err
	}

	url := fmt.Sprintf("%s/v1/%s", p.config.VaultAddr, path)

	payload := map[string]interface{}{
		"data": data,
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(payloadBytes))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	p.mu.RLock()
	req.Header.Set("X-Vault-Token", p.token)
	p.mu.RUnlock()
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.config.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("vault write failed with status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// GetCurrentKey returns the active encryption key and its version
func (p *VaultKeyProvider) GetCurrentKey() ([]byte, int, error) {
	p.mu.RLock()
	currentVer := p.currentVer
	needsRefresh := time.Since(p.lastRefresh) > p.config.CacheTTL
	p.mu.RUnlock()

	// Check if we need to refresh current version
	if needsRefresh {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := p.refreshCurrentVersion(ctx); err != nil {
			// Continue with cached version on error
		}
		p.mu.RLock()
		currentVer = p.currentVer
		p.mu.RUnlock()
	}

	if currentVer == 0 {
		return nil, 0, ErrNoActiveKey
	}

	key, err := p.GetKeyByVersion(currentVer)
	if err != nil {
		return nil, 0, err
	}

	return key, currentVer, nil
}

// GetKeyByVersion returns a specific key version (for decryption of old data)
func (p *VaultKeyProvider) GetKeyByVersion(version int) ([]byte, error) {
	// Check cache first
	p.mu.RLock()
	cached, ok := p.keyCache[version]
	if ok && time.Now().Before(cached.expiresAt) {
		keyCopy := make([]byte, len(cached.key))
		copy(keyCopy, cached.key)
		p.mu.RUnlock()
		return keyCopy, nil
	}
	p.mu.RUnlock()

	// Load from Vault
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	path := fmt.Sprintf("%s/v%d", p.config.KeyPath, version)

	data, err := p.readFromVault(ctx, path)
	if err != nil {
		if errors.Is(err, ErrKeyNotFound) {
			return nil, fmt.Errorf("%w: version %d", ErrKeyNotFound, version)
		}
		return nil, err
	}

	// Check key status
	status := KeyStatusActive
	if statusStr, ok := data["status"].(string); ok {
		status = KeyStatus(statusStr)
		if status == KeyStatusRevoked {
			return nil, fmt.Errorf("%w: version %d", ErrKeyRevoked, version)
		}
	}

	// Decode key
	keyB64, ok := data["key"].(string)
	if !ok {
		return nil, fmt.Errorf("invalid key data for version %d", version)
	}

	key, err := base64.StdEncoding.DecodeString(keyB64)
	if err != nil {
		return nil, fmt.Errorf("failed to decode key: %w", err)
	}

	if len(key) != 32 {
		return nil, fmt.Errorf("%w: got %d bytes", ErrInvalidKeyLength, len(key))
	}

	// Parse metadata
	var createdAt time.Time
	if createdStr, ok := data["created_at"].(string); ok {
		if t, err := time.Parse(time.RFC3339, createdStr); err == nil {
			createdAt = t
		}
	}

	algorithm := "AES-256-GCM"
	if algo, ok := data["algorithm"].(string); ok {
		algorithm = algo
	}

	// Cache the key
	p.mu.Lock()
	p.keyCache[version] = &cachedKey{
		key:       key,
		expiresAt: time.Now().Add(p.config.CacheTTL),
		metadata: &KeyMetadata{
			Version:   version,
			Algorithm: algorithm,
			CreatedAt: createdAt,
			Status:    status,
		},
	}
	p.mu.Unlock()

	// Return a copy
	keyCopy := make([]byte, len(key))
	copy(keyCopy, key)
	return keyCopy, nil
}

// RotateKey generates a new key in Vault and marks the current one as rotated
func (p *VaultKeyProvider) RotateKey(ctx context.Context) (int, error) {
	p.mu.Lock()
	newVersion := p.currentVer + 1
	oldVersion := p.currentVer
	p.mu.Unlock()

	// Generate new key (32 bytes for AES-256)
	newKey := make([]byte, 32)
	if _, err := rand.Read(newKey); err != nil {
		return 0, fmt.Errorf("failed to generate new key: %w", err)
	}

	keyB64 := base64.StdEncoding.EncodeToString(newKey)

	// Store new key in Vault
	newKeyPath := fmt.Sprintf("%s/v%d", p.config.KeyPath, newVersion)
	newKeyData := map[string]interface{}{
		"key":        keyB64,
		"version":    newVersion,
		"algorithm":  "AES-256-GCM",
		"status":     string(KeyStatusActive),
		"created_at": time.Now().UTC().Format(time.RFC3339),
	}

	if err := p.writeToVault(ctx, newKeyPath, newKeyData); err != nil {
		return 0, fmt.Errorf("failed to store new key: %w", err)
	}

	// Update old key status to rotated
	if oldVersion > 0 {
		oldKeyPath := fmt.Sprintf("%s/v%d", p.config.KeyPath, oldVersion)
		oldKeyData, err := p.readFromVault(ctx, oldKeyPath)
		if err == nil {
			oldKeyData["status"] = string(KeyStatusRotated)
			oldKeyData["rotated_at"] = time.Now().UTC().Format(time.RFC3339)
			if err := p.writeToVault(ctx, oldKeyPath, oldKeyData); err != nil {
				// Log but continue - new key is already active
			}
		}
	}

	// Update current version in config
	configData := map[string]interface{}{
		"current_version": newVersion,
		"updated_at":      time.Now().UTC().Format(time.RFC3339),
	}
	if err := p.writeToVault(ctx, p.config.ConfigPath, configData); err != nil {
		return 0, fmt.Errorf("failed to update current version: %w", err)
	}

	// Update local state
	p.mu.Lock()
	p.currentVer = newVersion
	p.lastRefresh = time.Now()
	// Invalidate old key cache
	delete(p.keyCache, oldVersion)
	p.mu.Unlock()

	return newVersion, nil
}

// GetKeyMetadata returns key info without the key material
func (p *VaultKeyProvider) GetKeyMetadata(version int) (*KeyMetadata, error) {
	// Check cache first
	p.mu.RLock()
	cached, ok := p.keyCache[version]
	if ok && cached.metadata != nil {
		meta := *cached.metadata
		meta.UsageCount = p.usageCounts[version]
		p.mu.RUnlock()
		return &meta, nil
	}
	p.mu.RUnlock()

	// Load from Vault
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	path := fmt.Sprintf("%s/v%d", p.config.KeyPath, version)

	data, err := p.readFromVault(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("%w: version %d", ErrKeyNotFound, version)
	}

	meta := &KeyMetadata{
		Version:   version,
		Algorithm: "AES-256-GCM",
		Status:    KeyStatusActive,
	}

	if algo, ok := data["algorithm"].(string); ok {
		meta.Algorithm = algo
	}

	if status, ok := data["status"].(string); ok {
		meta.Status = KeyStatus(status)
	}

	if createdAt, ok := data["created_at"].(string); ok {
		if t, err := time.Parse(time.RFC3339, createdAt); err == nil {
			meta.CreatedAt = t
		}
	}

	p.mu.RLock()
	meta.UsageCount = p.usageCounts[version]
	p.mu.RUnlock()

	return meta, nil
}

// ListKeyVersions returns all available key versions
func (p *VaultKeyProvider) ListKeyVersions(ctx context.Context) ([]KeyMetadata, error) {
	// List keys from Vault metadata path
	listPath := strings.Replace(p.config.KeyPath, "/data/", "/metadata/", 1)
	url := fmt.Sprintf("%s/v1/%s", p.config.VaultAddr, listPath)

	if err := p.authenticate(ctx); err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, "LIST", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	p.mu.RLock()
	req.Header.Set("X-Vault-Token", p.token)
	p.mu.RUnlock()

	resp, err := p.config.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return []KeyMetadata{}, nil
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("vault request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var listResp struct {
		Data struct {
			Keys []string `json:"keys"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&listResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	var versions []KeyMetadata
	for _, key := range listResp.Data.Keys {
		// Parse version from key name (v1, v2, etc.)
		if strings.HasPrefix(key, "v") {
			vStr := strings.TrimPrefix(key, "v")
			version, err := strconv.Atoi(vStr)
			if err != nil {
				continue
			}

			meta, err := p.GetKeyMetadata(version)
			if err != nil {
				continue
			}
			versions = append(versions, *meta)
		}
	}

	return versions, nil
}

// IncrementUsageCount increments the usage counter for a key version
func (p *VaultKeyProvider) IncrementUsageCount(version int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.usageCounts[version]++
}

// Health checks if Vault is reachable and authenticated
func (p *VaultKeyProvider) Health(ctx context.Context) error {
	url := fmt.Sprintf("%s/v1/sys/health", p.config.VaultAddr)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create health request: %w", err)
	}

	resp, err := p.config.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrVaultUnavailable, err)
	}
	defer resp.Body.Close()

	// Vault returns 200 for active/standby, 429 for sealed, 501 for not initialized
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusTooManyRequests {
		return fmt.Errorf("vault health check failed with status %d", resp.StatusCode)
	}

	return nil
}

// Ensure VaultKeyProvider implements KeyProvider interface
var _ KeyProvider = (*VaultKeyProvider)(nil)
