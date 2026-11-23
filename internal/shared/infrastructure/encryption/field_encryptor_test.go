package encryption

import (
	"context"
	"testing"
)

// mockKeyProvider implements KeyProvider for testing
type mockKeyProvider struct {
	currentKey     []byte
	currentVersion int
	keys           map[int][]byte
	usageCount     map[int]int64
}

func newMockKeyProvider() *mockKeyProvider {
	// Generate a test key (32 bytes for AES-256)
	testKey := []byte("01234567890123456789012345678901")
	return &mockKeyProvider{
		currentKey:     testKey,
		currentVersion: 1,
		keys: map[int][]byte{
			1: testKey,
		},
		usageCount: make(map[int]int64),
	}
}

func (m *mockKeyProvider) GetCurrentKey() ([]byte, int, error) {
	return m.currentKey, m.currentVersion, nil
}

func (m *mockKeyProvider) GetKeyByVersion(version int) ([]byte, error) {
	if key, ok := m.keys[version]; ok {
		return key, nil
	}
	return nil, ErrKeyNotFound
}

func (m *mockKeyProvider) RotateKey(ctx context.Context) (int, error) {
	newKey := []byte("98765432109876543210987654321098")
	m.currentVersion++
	m.keys[m.currentVersion] = newKey
	m.currentKey = newKey
	return m.currentVersion, nil
}

func (m *mockKeyProvider) GetKeyMetadata(version int) (*KeyMetadata, error) {
	if _, ok := m.keys[version]; ok {
		return &KeyMetadata{
			Version:    version,
			Algorithm:  "AES-256-GCM",
			Status:     KeyStatusActive,
			UsageCount: m.usageCount[version],
		}, nil
	}
	return nil, ErrKeyNotFound
}

func (m *mockKeyProvider) ListKeyVersions(ctx context.Context) ([]KeyMetadata, error) {
	result := make([]KeyMetadata, 0, len(m.keys))
	for version := range m.keys {
		result = append(result, KeyMetadata{
			Version:    version,
			Algorithm:  "AES-256-GCM",
			Status:     KeyStatusActive,
			UsageCount: m.usageCount[version],
		})
	}
	return result, nil
}

func (m *mockKeyProvider) IncrementUsageCount(version int) {
	m.usageCount[version]++
}

func TestFieldEncryptor_EncryptDecrypt(t *testing.T) {
	provider := newMockKeyProvider()
	encryptor := NewFieldEncryptor(provider)

	tests := []struct {
		name      string
		plaintext string
		wantErr   bool
	}{
		{
			name:      "simple string",
			plaintext: "Hello, World!",
			wantErr:   false,
		},
		{
			name:      "account number",
			plaintext: "1234567890",
			wantErr:   false,
		},
		{
			name:      "IBAN",
			plaintext: "DE89370400440532013000",
			wantErr:   false,
		},
		{
			name:      "unicode characters",
			plaintext: "日本語テスト 🔐",
			wantErr:   false,
		},
		{
			name:      "empty string returns nil",
			plaintext: "",
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encrypted, err := encryptor.Encrypt(tt.plaintext)
			if (err != nil) != tt.wantErr {
				t.Errorf("Encrypt() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.plaintext == "" {
				if encrypted != nil {
					t.Error("Encrypt() should return nil for empty string")
				}
				return
			}

			if encrypted == nil {
				t.Error("Encrypt() returned nil for non-empty string")
				return
			}

			// Verify encrypted data has required fields
			if len(encrypted.Ciphertext) == 0 {
				t.Error("Ciphertext is empty")
			}
			if len(encrypted.Nonce) == 0 {
				t.Error("Nonce is empty")
			}
			if encrypted.KeyVersion != 1 {
				t.Errorf("KeyVersion = %d, want 1", encrypted.KeyVersion)
			}

			// Decrypt and verify
			decrypted, err := encryptor.Decrypt(encrypted)
			if err != nil {
				t.Errorf("Decrypt() error = %v", err)
				return
			}

			if decrypted != tt.plaintext {
				t.Errorf("Decrypt() = %v, want %v", decrypted, tt.plaintext)
			}
		})
	}
}

func TestFieldEncryptor_EncryptToBytes(t *testing.T) {
	provider := newMockKeyProvider()
	encryptor := NewFieldEncryptor(provider)

	plaintext := "test-account-number-12345"

	// Encrypt to bytes
	data, err := encryptor.EncryptToBytes(plaintext)
	if err != nil {
		t.Fatalf("EncryptToBytes() error = %v", err)
	}

	if len(data) == 0 {
		t.Error("EncryptToBytes() returned empty data")
	}

	// Decrypt from bytes
	decrypted, err := encryptor.DecryptFromBytes(data)
	if err != nil {
		t.Fatalf("DecryptFromBytes() error = %v", err)
	}

	if decrypted != plaintext {
		t.Errorf("DecryptFromBytes() = %v, want %v", decrypted, plaintext)
	}
}

func TestFieldEncryptor_EncryptEmptyBytes(t *testing.T) {
	provider := newMockKeyProvider()
	encryptor := NewFieldEncryptor(provider)

	// Empty string should return nil
	data, err := encryptor.EncryptToBytes("")
	if err != nil {
		t.Fatalf("EncryptToBytes() error = %v", err)
	}
	if data != nil {
		t.Error("EncryptToBytes() should return nil for empty string")
	}

	// Empty data should return empty string
	decrypted, err := encryptor.DecryptFromBytes(nil)
	if err != nil {
		t.Fatalf("DecryptFromBytes() error = %v", err)
	}
	if decrypted != "" {
		t.Error("DecryptFromBytes() should return empty string for nil data")
	}
}

func TestFieldEncryptor_ReEncrypt(t *testing.T) {
	provider := newMockKeyProvider()
	encryptor := NewFieldEncryptor(provider)

	plaintext := "sensitive-data-to-reencrypt"

	// Initial encryption
	originalData, err := encryptor.EncryptToBytes(plaintext)
	if err != nil {
		t.Fatalf("Initial EncryptToBytes() error = %v", err)
	}

	// Get original key version
	originalVersion, err := encryptor.GetKeyVersion(originalData)
	if err != nil {
		t.Fatalf("GetKeyVersion() error = %v", err)
	}

	// Rotate key
	_, err = provider.RotateKey(context.Background())
	if err != nil {
		t.Fatalf("RotateKey() error = %v", err)
	}

	// Re-encrypt with new key
	newData, err := encryptor.ReEncrypt(originalData)
	if err != nil {
		t.Fatalf("ReEncrypt() error = %v", err)
	}

	// Get new key version
	newVersion, err := encryptor.GetKeyVersion(newData)
	if err != nil {
		t.Fatalf("GetKeyVersion() error = %v", err)
	}

	if newVersion <= originalVersion {
		t.Errorf("New version %d should be greater than original %d", newVersion, originalVersion)
	}

	// Verify decryption still works
	decrypted, err := encryptor.DecryptFromBytes(newData)
	if err != nil {
		t.Fatalf("DecryptFromBytes() after re-encrypt error = %v", err)
	}

	if decrypted != plaintext {
		t.Errorf("Decrypted = %v, want %v", decrypted, plaintext)
	}
}

func TestFieldEncryptor_NeedsReEncryption(t *testing.T) {
	provider := newMockKeyProvider()
	encryptor := NewFieldEncryptor(provider)

	// Encrypt with version 1
	data, err := encryptor.EncryptToBytes("test-data")
	if err != nil {
		t.Fatalf("EncryptToBytes() error = %v", err)
	}

	// Should not need re-encryption yet
	needsReencrypt, err := encryptor.NeedsReEncryption(data)
	if err != nil {
		t.Fatalf("NeedsReEncryption() error = %v", err)
	}
	if needsReencrypt {
		t.Error("Should not need re-encryption before key rotation")
	}

	// Rotate key
	_, err = provider.RotateKey(context.Background())
	if err != nil {
		t.Fatalf("RotateKey() error = %v", err)
	}

	// Should need re-encryption now
	needsReencrypt, err = encryptor.NeedsReEncryption(data)
	if err != nil {
		t.Fatalf("NeedsReEncryption() after rotation error = %v", err)
	}
	if !needsReencrypt {
		t.Error("Should need re-encryption after key rotation")
	}
}

func TestFieldEncryptor_DecryptInvalidData(t *testing.T) {
	provider := newMockKeyProvider()
	encryptor := NewFieldEncryptor(provider)

	tests := []struct {
		name    string
		data    []byte
		wantErr bool
	}{
		{
			name:    "invalid JSON",
			data:    []byte("not-json"),
			wantErr: true,
		},
		{
			name:    "empty ciphertext",
			data:    []byte(`{"ct":"","n":"MTIzNDU2Nzg5MDEy","kv":1}`),
			wantErr: true,
		},
		{
			name:    "tampered ciphertext",
			data:    []byte(`{"ct":"dGFtcGVyZWQ=","n":"MTIzNDU2Nzg5MDEy","kv":1}`),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := encryptor.DecryptFromBytes(tt.data)
			if (err != nil) != tt.wantErr {
				t.Errorf("DecryptFromBytes() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestFieldEncryptor_UsageCount(t *testing.T) {
	provider := newMockKeyProvider()
	encryptor := NewFieldEncryptor(provider)

	// Initial count should be 0
	if provider.usageCount[1] != 0 {
		t.Errorf("Initial usage count = %d, want 0", provider.usageCount[1])
	}

	// Encrypt some data
	for i := 0; i < 5; i++ {
		_, err := encryptor.Encrypt("test-data")
		if err != nil {
			t.Fatalf("Encrypt() error = %v", err)
		}
	}

	// Usage count should be 5
	if provider.usageCount[1] != 5 {
		t.Errorf("Usage count after 5 encryptions = %d, want 5", provider.usageCount[1])
	}
}
