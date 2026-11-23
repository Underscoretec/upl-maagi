package encryption

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNewVaultKeyProvider_MissingAuth(t *testing.T) {
	// Clear environment to ensure no accidental auth
	t.Setenv("VAULT_TOKEN", "")
	t.Setenv("VAULT_ROLE_ID", "")
	t.Setenv("VAULT_SECRET_ID", "")

	_, err := NewVaultKeyProvider(&VaultKeyProviderConfig{
		VaultAddr: "http://localhost:8200",
	})

	if err == nil {
		t.Error("expected error when no authentication is configured")
	}

	if err != ErrVaultNotConfigured {
		t.Errorf("expected ErrVaultNotConfigured, got: %v", err)
	}
}

func TestVaultKeyProvider_TokenAuth(t *testing.T) {
	// Create mock Vault server
	mockVault := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check token header
		token := r.Header.Get("X-Vault-Token")
		if token != "test-token" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		switch {
		case r.URL.Path == "/v1/secret/data/maagi/encryption/config":
			if r.Method == "GET" {
				json.NewEncoder(w).Encode(map[string]interface{}{
					"data": map[string]interface{}{
						"data": map[string]interface{}{
							"current_version": 1,
						},
					},
				})
			}
		case r.URL.Path == "/v1/secret/data/maagi/encryption/keys/v1":
			if r.Method == "GET" {
				// Generate a test key
				testKey := make([]byte, 32)
				for i := range testKey {
					testKey[i] = byte(i)
				}
				json.NewEncoder(w).Encode(map[string]interface{}{
					"data": map[string]interface{}{
						"data": map[string]interface{}{
							"key":        base64.StdEncoding.EncodeToString(testKey),
							"version":    1,
							"algorithm":  "AES-256-GCM",
							"status":     "active",
							"created_at": time.Now().Format(time.RFC3339),
						},
					},
				})
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer mockVault.Close()

	provider, err := NewVaultKeyProvider(&VaultKeyProviderConfig{
		VaultAddr: mockVault.URL,
		Token:     "test-token",
	})

	if err != nil {
		t.Fatalf("failed to create provider: %v", err)
	}

	// Test getting current key
	key, version, err := provider.GetCurrentKey()
	if err != nil {
		t.Fatalf("failed to get current key: %v", err)
	}

	if version != 1 {
		t.Errorf("expected version 1, got %d", version)
	}

	if len(key) != 32 {
		t.Errorf("expected 32-byte key, got %d bytes", len(key))
	}
}

func TestVaultKeyProvider_AppRoleAuth(t *testing.T) {
	// Create mock Vault server
	mockVault := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/v1/auth/approle/login":
			var payload map[string]string
			json.NewDecoder(r.Body).Decode(&payload)

			if payload["role_id"] == "test-role-id" && payload["secret_id"] == "test-secret-id" {
				json.NewEncoder(w).Encode(map[string]interface{}{
					"auth": map[string]interface{}{
						"client_token":   "generated-token",
						"lease_duration": 3600,
						"renewable":      true,
					},
				})
			} else {
				http.Error(w, "invalid credentials", http.StatusUnauthorized)
			}
		case r.URL.Path == "/v1/secret/data/maagi/encryption/config":
			json.NewEncoder(w).Encode(map[string]interface{}{
				"data": map[string]interface{}{
					"data": map[string]interface{}{
						"current_version": 1,
					},
				},
			})
		case r.URL.Path == "/v1/secret/data/maagi/encryption/keys/v1":
			testKey := make([]byte, 32)
			for i := range testKey {
				testKey[i] = byte(i)
			}
			json.NewEncoder(w).Encode(map[string]interface{}{
				"data": map[string]interface{}{
					"data": map[string]interface{}{
						"key":        base64.StdEncoding.EncodeToString(testKey),
						"version":    1,
						"algorithm":  "AES-256-GCM",
						"status":     "active",
						"created_at": time.Now().Format(time.RFC3339),
					},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer mockVault.Close()

	provider, err := NewVaultKeyProvider(&VaultKeyProviderConfig{
		VaultAddr: mockVault.URL,
		RoleID:    "test-role-id",
		SecretID:  "test-secret-id",
	})

	if err != nil {
		t.Fatalf("failed to create provider with AppRole: %v", err)
	}

	// Verify we can get keys
	_, version, err := provider.GetCurrentKey()
	if err != nil {
		t.Fatalf("failed to get current key: %v", err)
	}

	if version != 1 {
		t.Errorf("expected version 1, got %d", version)
	}
}

func TestVaultKeyProvider_KeyRotation(t *testing.T) {
	storedKeys := make(map[string]map[string]interface{})
	currentVersion := 1

	// Create mock Vault server
	mockVault := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/v1/secret/data/maagi/encryption/config":
			if r.Method == "GET" {
				json.NewEncoder(w).Encode(map[string]interface{}{
					"data": map[string]interface{}{
						"data": map[string]interface{}{
							"current_version": currentVersion,
						},
					},
				})
			} else if r.Method == "POST" {
				var payload map[string]interface{}
				json.NewDecoder(r.Body).Decode(&payload)
				data := payload["data"].(map[string]interface{})
				if v, ok := data["current_version"].(float64); ok {
					currentVersion = int(v)
				}
				w.WriteHeader(http.StatusOK)
			}
		case r.URL.Path == "/v1/secret/data/maagi/encryption/keys/v1" ||
			r.URL.Path == "/v1/secret/data/maagi/encryption/keys/v2":
			keyPath := r.URL.Path
			if r.Method == "GET" {
				if stored, ok := storedKeys[keyPath]; ok {
					json.NewEncoder(w).Encode(map[string]interface{}{
						"data": map[string]interface{}{
							"data": stored,
						},
					})
				} else if keyPath == "/v1/secret/data/maagi/encryption/keys/v1" {
					// Return initial key
					testKey := make([]byte, 32)
					for i := range testKey {
						testKey[i] = byte(i)
					}
					json.NewEncoder(w).Encode(map[string]interface{}{
						"data": map[string]interface{}{
							"data": map[string]interface{}{
								"key":        base64.StdEncoding.EncodeToString(testKey),
								"version":    1,
								"algorithm":  "AES-256-GCM",
								"status":     "active",
								"created_at": time.Now().Format(time.RFC3339),
							},
						},
					})
				} else {
					http.NotFound(w, r)
				}
			} else if r.Method == "POST" {
				var payload map[string]interface{}
				json.NewDecoder(r.Body).Decode(&payload)
				storedKeys[keyPath] = payload["data"].(map[string]interface{})
				w.WriteHeader(http.StatusOK)
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer mockVault.Close()

	provider, err := NewVaultKeyProvider(&VaultKeyProviderConfig{
		VaultAddr: mockVault.URL,
		Token:     "test-token",
	})
	if err != nil {
		t.Fatalf("failed to create provider: %v", err)
	}

	// Get initial key
	key1, version1, err := provider.GetCurrentKey()
	if err != nil {
		t.Fatalf("failed to get initial key: %v", err)
	}
	if version1 != 1 {
		t.Errorf("expected version 1, got %d", version1)
	}

	// Rotate key
	ctx := context.Background()
	newVersion, err := provider.RotateKey(ctx)
	if err != nil {
		t.Fatalf("failed to rotate key: %v", err)
	}

	if newVersion != 2 {
		t.Errorf("expected new version 2, got %d", newVersion)
	}

	// Get new current key
	key2, version2, err := provider.GetCurrentKey()
	if err != nil {
		t.Fatalf("failed to get new key: %v", err)
	}

	if version2 != 2 {
		t.Errorf("expected version 2, got %d", version2)
	}

	// Keys should be different
	if string(key1) == string(key2) {
		t.Error("rotated key should be different from original")
	}

	// Old key should still be retrievable
	oldKey, err := provider.GetKeyByVersion(1)
	if err != nil {
		t.Fatalf("failed to get old key: %v", err)
	}

	if string(oldKey) != string(key1) {
		t.Error("old key should match original key1")
	}
}

func TestVaultKeyProvider_KeyCaching(t *testing.T) {
	requestCount := 0

	mockVault := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/v1/secret/data/maagi/encryption/config":
			json.NewEncoder(w).Encode(map[string]interface{}{
				"data": map[string]interface{}{
					"data": map[string]interface{}{
						"current_version": 1,
					},
				},
			})
		case r.URL.Path == "/v1/secret/data/maagi/encryption/keys/v1":
			requestCount++
			testKey := make([]byte, 32)
			for i := range testKey {
				testKey[i] = byte(i)
			}
			json.NewEncoder(w).Encode(map[string]interface{}{
				"data": map[string]interface{}{
					"data": map[string]interface{}{
						"key":        base64.StdEncoding.EncodeToString(testKey),
						"version":    1,
						"algorithm":  "AES-256-GCM",
						"status":     "active",
						"created_at": time.Now().Format(time.RFC3339),
					},
				},
			})
		}
	}))
	defer mockVault.Close()

	provider, err := NewVaultKeyProvider(&VaultKeyProviderConfig{
		VaultAddr: mockVault.URL,
		Token:     "test-token",
		CacheTTL:  time.Hour, // Long cache TTL for testing
	})
	if err != nil {
		t.Fatalf("failed to create provider: %v", err)
	}

	// Reset counter after initialization
	requestCount = 0

	// Get key multiple times
	for i := 0; i < 5; i++ {
		_, _, err := provider.GetCurrentKey()
		if err != nil {
			t.Fatalf("failed to get key on iteration %d: %v", i, err)
		}
	}

	// Should only have made 1 request due to caching
	if requestCount != 1 {
		t.Errorf("expected 1 request due to caching, got %d", requestCount)
	}
}

func TestVaultKeyProvider_RevokedKey(t *testing.T) {
	mockVault := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/v1/secret/data/maagi/encryption/config":
			json.NewEncoder(w).Encode(map[string]interface{}{
				"data": map[string]interface{}{
					"data": map[string]interface{}{
						"current_version": 2,
					},
				},
			})
		case r.URL.Path == "/v1/secret/data/maagi/encryption/keys/v1":
			testKey := make([]byte, 32)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"data": map[string]interface{}{
					"data": map[string]interface{}{
						"key":        base64.StdEncoding.EncodeToString(testKey),
						"version":    1,
						"algorithm":  "AES-256-GCM",
						"status":     "revoked", // Key is revoked
						"created_at": time.Now().Format(time.RFC3339),
					},
				},
			})
		case r.URL.Path == "/v1/secret/data/maagi/encryption/keys/v2":
			testKey := make([]byte, 32)
			for i := range testKey {
				testKey[i] = byte(i + 100)
			}
			json.NewEncoder(w).Encode(map[string]interface{}{
				"data": map[string]interface{}{
					"data": map[string]interface{}{
						"key":        base64.StdEncoding.EncodeToString(testKey),
						"version":    2,
						"algorithm":  "AES-256-GCM",
						"status":     "active",
						"created_at": time.Now().Format(time.RFC3339),
					},
				},
			})
		}
	}))
	defer mockVault.Close()

	provider, err := NewVaultKeyProvider(&VaultKeyProviderConfig{
		VaultAddr: mockVault.URL,
		Token:     "test-token",
	})
	if err != nil {
		t.Fatalf("failed to create provider: %v", err)
	}

	// Getting revoked key should fail
	_, err = provider.GetKeyByVersion(1)
	if err == nil {
		t.Error("expected error when getting revoked key")
	}

	// Active key should work
	key, err := provider.GetKeyByVersion(2)
	if err != nil {
		t.Fatalf("failed to get active key: %v", err)
	}
	if len(key) != 32 {
		t.Errorf("expected 32-byte key, got %d bytes", len(key))
	}
}

func TestVaultKeyProvider_Health(t *testing.T) {
	mockVault := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/sys/health":
			json.NewEncoder(w).Encode(map[string]interface{}{
				"initialized": true,
				"sealed":      false,
				"standby":     false,
			})
		case "/v1/secret/data/maagi/encryption/config":
			json.NewEncoder(w).Encode(map[string]interface{}{
				"data": map[string]interface{}{
					"data": map[string]interface{}{
						"current_version": 1,
					},
				},
			})
		}
	}))
	defer mockVault.Close()

	provider, err := NewVaultKeyProvider(&VaultKeyProviderConfig{
		VaultAddr: mockVault.URL,
		Token:     "test-token",
	})
	if err != nil {
		t.Fatalf("failed to create provider: %v", err)
	}

	ctx := context.Background()
	err = provider.Health(ctx)
	if err != nil {
		t.Errorf("health check failed: %v", err)
	}
}

func TestVaultKeyProvider_UsageCount(t *testing.T) {
	mockVault := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/v1/secret/data/maagi/encryption/config":
			json.NewEncoder(w).Encode(map[string]interface{}{
				"data": map[string]interface{}{
					"data": map[string]interface{}{
						"current_version": 1,
					},
				},
			})
		case r.URL.Path == "/v1/secret/data/maagi/encryption/keys/v1":
			testKey := make([]byte, 32)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"data": map[string]interface{}{
					"data": map[string]interface{}{
						"key":        base64.StdEncoding.EncodeToString(testKey),
						"version":    1,
						"algorithm":  "AES-256-GCM",
						"status":     "active",
						"created_at": time.Now().Format(time.RFC3339),
					},
				},
			})
		}
	}))
	defer mockVault.Close()

	provider, err := NewVaultKeyProvider(&VaultKeyProviderConfig{
		VaultAddr: mockVault.URL,
		Token:     "test-token",
	})
	if err != nil {
		t.Fatalf("failed to create provider: %v", err)
	}

	// Increment usage count
	provider.IncrementUsageCount(1)
	provider.IncrementUsageCount(1)
	provider.IncrementUsageCount(1)

	meta, err := provider.GetKeyMetadata(1)
	if err != nil {
		t.Fatalf("failed to get metadata: %v", err)
	}

	if meta.UsageCount != 3 {
		t.Errorf("expected usage count 3, got %d", meta.UsageCount)
	}
}
