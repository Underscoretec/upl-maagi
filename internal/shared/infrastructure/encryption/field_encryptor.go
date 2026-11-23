package encryption

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// Common errors for field encryption
var (
	ErrEncryptionFailed = errors.New("encryption failed")
	ErrDecryptionFailed = errors.New("decryption failed")
	ErrInvalidData      = errors.New("invalid encrypted data")
)

// EncryptedField represents an encrypted value with metadata for storage
type EncryptedField struct {
	Ciphertext []byte `json:"ct"`  // Encrypted data (includes GCM auth tag)
	Nonce      []byte `json:"n"`   // GCM nonce (12 bytes)
	KeyVersion int    `json:"kv"`  // Key version used for encryption
}

// FieldEncryptor provides field-level encryption using AES-256-GCM
type FieldEncryptor struct {
	keyProvider KeyProvider
}

// NewFieldEncryptor creates a new field encryptor with the given key provider
func NewFieldEncryptor(keyProvider KeyProvider) *FieldEncryptor {
	return &FieldEncryptor{
		keyProvider: keyProvider,
	}
}

// Encrypt encrypts a plaintext string and returns an EncryptedField
// Returns nil if the plaintext is empty
func (e *FieldEncryptor) Encrypt(plaintext string) (*EncryptedField, error) {
	if plaintext == "" {
		return nil, nil
	}

	key, version, err := e.keyProvider.GetCurrentKey()
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrEncryptionFailed, err)
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create cipher: %v", ErrEncryptionFailed, err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create GCM: %v", ErrEncryptionFailed, err)
	}

	// Generate random nonce
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("%w: failed to generate nonce: %v", ErrEncryptionFailed, err)
	}

	// Encrypt with GCM (automatically includes authentication tag)
	ciphertext := gcm.Seal(nil, nonce, []byte(plaintext), nil)

	// Increment usage count for metrics
	e.keyProvider.IncrementUsageCount(version)

	return &EncryptedField{
		Ciphertext: ciphertext,
		Nonce:      nonce,
		KeyVersion: version,
	}, nil
}

// Decrypt decrypts an EncryptedField back to plaintext
// Returns empty string if the encrypted field is nil
func (e *FieldEncryptor) Decrypt(encrypted *EncryptedField) (string, error) {
	if encrypted == nil {
		return "", nil
	}

	if len(encrypted.Ciphertext) == 0 || len(encrypted.Nonce) == 0 {
		return "", ErrInvalidData
	}

	key, err := e.keyProvider.GetKeyByVersion(encrypted.KeyVersion)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrDecryptionFailed, err)
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("%w: failed to create cipher: %v", ErrDecryptionFailed, err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("%w: failed to create GCM: %v", ErrDecryptionFailed, err)
	}

	if len(encrypted.Nonce) != gcm.NonceSize() {
		return "", fmt.Errorf("%w: invalid nonce size", ErrInvalidData)
	}

	plaintext, err := gcm.Open(nil, encrypted.Nonce, encrypted.Ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("%w: authentication failed: %v", ErrDecryptionFailed, err)
	}

	return string(plaintext), nil
}

// EncryptToBytes encrypts a plaintext string and returns JSON-encoded bytes
// Suitable for storing in BYTEA/BLOB database columns
func (e *FieldEncryptor) EncryptToBytes(plaintext string) ([]byte, error) {
	if plaintext == "" {
		return nil, nil
	}

	encrypted, err := e.Encrypt(plaintext)
	if err != nil {
		return nil, err
	}

	data, err := json.Marshal(encrypted)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to marshal encrypted field: %v", ErrEncryptionFailed, err)
	}

	return data, nil
}

// DecryptFromBytes decrypts JSON-encoded bytes back to plaintext
func (e *FieldEncryptor) DecryptFromBytes(data []byte) (string, error) {
	if len(data) == 0 {
		return "", nil
	}

	var encrypted EncryptedField
	if err := json.Unmarshal(data, &encrypted); err != nil {
		return "", fmt.Errorf("%w: failed to parse encrypted field: %v", ErrInvalidData, err)
	}

	return e.Decrypt(&encrypted)
}

// EncryptIfNotEmpty encrypts only if the value is not empty, otherwise returns nil
// Useful for optional fields
func (e *FieldEncryptor) EncryptIfNotEmpty(plaintext *string) ([]byte, error) {
	if plaintext == nil || *plaintext == "" {
		return nil, nil
	}
	return e.EncryptToBytes(*plaintext)
}

// DecryptToPointer decrypts bytes and returns a pointer to the plaintext
// Returns nil if the data is empty
func (e *FieldEncryptor) DecryptToPointer(data []byte) (*string, error) {
	if len(data) == 0 {
		return nil, nil
	}

	plaintext, err := e.DecryptFromBytes(data)
	if err != nil {
		return nil, err
	}

	if plaintext == "" {
		return nil, nil
	}

	return &plaintext, nil
}

// ReEncrypt decrypts data with the stored key version and re-encrypts with current key
// Used during key rotation to update encrypted data
func (e *FieldEncryptor) ReEncrypt(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, nil
	}

	// Decrypt with original key
	plaintext, err := e.DecryptFromBytes(data)
	if err != nil {
		return nil, fmt.Errorf("re-encryption failed during decrypt: %w", err)
	}

	// Re-encrypt with current key
	newData, err := e.EncryptToBytes(plaintext)
	if err != nil {
		return nil, fmt.Errorf("re-encryption failed during encrypt: %w", err)
	}

	return newData, nil
}

// NeedsReEncryption checks if the encrypted data was encrypted with an old key version
func (e *FieldEncryptor) NeedsReEncryption(data []byte) (bool, error) {
	if len(data) == 0 {
		return false, nil
	}

	var encrypted EncryptedField
	if err := json.Unmarshal(data, &encrypted); err != nil {
		return false, fmt.Errorf("%w: failed to parse encrypted field: %v", ErrInvalidData, err)
	}

	_, currentVersion, err := e.keyProvider.GetCurrentKey()
	if err != nil {
		return false, err
	}

	return encrypted.KeyVersion < currentVersion, nil
}

// GetKeyVersion extracts the key version from encrypted data without decrypting
func (e *FieldEncryptor) GetKeyVersion(data []byte) (int, error) {
	if len(data) == 0 {
		return 0, nil
	}

	var encrypted EncryptedField
	if err := json.Unmarshal(data, &encrypted); err != nil {
		return 0, fmt.Errorf("%w: failed to parse encrypted field: %v", ErrInvalidData, err)
	}

	return encrypted.KeyVersion, nil
}

// GetCurrentKeyVersion returns the current encryption key version
func (e *FieldEncryptor) GetCurrentKeyVersion() (int, error) {
	_, version, err := e.keyProvider.GetCurrentKey()
	return version, err
}
