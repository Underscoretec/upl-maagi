package encryption

import (
	"bytes"
	"context"
	"crypto/rand"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewDocumentEncryptor(t *testing.T) {
	t.Run("creates encryptor with valid config", func(t *testing.T) {
		keyProvider, err := NewLocalKeyProvider(nil)
		require.NoError(t, err)

		config := DefaultDocumentEncryptorConfig()
		encryptor, err := NewDocumentEncryptor(keyProvider, nil, config)

		require.NoError(t, err)
		assert.NotNil(t, encryptor)
		assert.Equal(t, 64*1024, encryptor.chunkSize)
	})

	t.Run("uses default chunk size when not specified", func(t *testing.T) {
		keyProvider, err := NewLocalKeyProvider(nil)
		require.NoError(t, err)

		config := DocumentEncryptorConfig{ChunkSize: 0}
		encryptor, err := NewDocumentEncryptor(keyProvider, nil, config)

		require.NoError(t, err)
		assert.Equal(t, 64*1024, encryptor.chunkSize)
	})

	t.Run("fails without key provider", func(t *testing.T) {
		config := DefaultDocumentEncryptorConfig()
		encryptor, err := NewDocumentEncryptor(nil, nil, config)

		require.Error(t, err)
		assert.Nil(t, encryptor)
		assert.Contains(t, err.Error(), "key provider is required")
	})

	t.Run("accepts custom chunk size", func(t *testing.T) {
		keyProvider, err := NewLocalKeyProvider(nil)
		require.NoError(t, err)

		config := DocumentEncryptorConfig{ChunkSize: 32 * 1024} // 32KB
		encryptor, err := NewDocumentEncryptor(keyProvider, nil, config)

		require.NoError(t, err)
		assert.Equal(t, 32*1024, encryptor.chunkSize)
	})
}

func TestDocumentEncryptor_EncryptDecrypt(t *testing.T) {
	keyProvider, err := NewLocalKeyProvider(nil)
	require.NoError(t, err)

	encryptor, err := NewDocumentEncryptor(keyProvider, nil, DefaultDocumentEncryptorConfig())
	require.NoError(t, err)

	ctx := context.Background()

	t.Run("encrypts and decrypts small document", func(t *testing.T) {
		originalData := []byte("This is a small test document for encryption.")
		reader := bytes.NewReader(originalData)

		// Encrypt
		encReader, metadata, err := encryptor.EncryptDocument(ctx, reader, int64(len(originalData)))
		require.NoError(t, err)
		require.NotNil(t, metadata)

		assert.NotEmpty(t, metadata.IV)
		assert.Greater(t, metadata.KeyVersion, 0)
		assert.Equal(t, "AES-256-CTR", metadata.Algorithm)
		assert.Equal(t, int64(len(originalData)), metadata.OriginalSize)

		// Read encrypted content
		encryptedData, err := io.ReadAll(encReader)
		require.NoError(t, err)
		assert.Equal(t, len(originalData), len(encryptedData))

		// Verify encrypted data is different from original
		assert.NotEqual(t, originalData, encryptedData)

		// Decrypt
		decReader, err := encryptor.DecryptDocument(ctx, bytes.NewReader(encryptedData), metadata)
		require.NoError(t, err)

		decryptedData, err := io.ReadAll(decReader)
		require.NoError(t, err)

		// Verify decrypted matches original
		assert.Equal(t, originalData, decryptedData)
	})

	t.Run("encrypts and decrypts large document (100KB)", func(t *testing.T) {
		// Generate 100KB of random data
		originalData := make([]byte, 100*1024)
		_, err := rand.Read(originalData)
		require.NoError(t, err)

		reader := bytes.NewReader(originalData)

		// Encrypt
		encReader, metadata, err := encryptor.EncryptDocument(ctx, reader, int64(len(originalData)))
		require.NoError(t, err)

		encryptedData, err := io.ReadAll(encReader)
		require.NoError(t, err)

		// Decrypt
		decReader, err := encryptor.DecryptDocument(ctx, bytes.NewReader(encryptedData), metadata)
		require.NoError(t, err)

		decryptedData, err := io.ReadAll(decReader)
		require.NoError(t, err)

		assert.Equal(t, originalData, decryptedData)
	})

	t.Run("encrypts and decrypts 1MB document without OOM", func(t *testing.T) {
		// Generate 1MB of random data
		originalData := make([]byte, 1024*1024)
		_, err := rand.Read(originalData)
		require.NoError(t, err)

		reader := bytes.NewReader(originalData)

		// Encrypt
		encReader, metadata, err := encryptor.EncryptDocument(ctx, reader, int64(len(originalData)))
		require.NoError(t, err)

		encryptedData, err := io.ReadAll(encReader)
		require.NoError(t, err)

		// Decrypt
		decReader, err := encryptor.DecryptDocument(ctx, bytes.NewReader(encryptedData), metadata)
		require.NoError(t, err)

		decryptedData, err := io.ReadAll(decReader)
		require.NoError(t, err)

		assert.Equal(t, originalData, decryptedData)
	})

	t.Run("handles empty document", func(t *testing.T) {
		originalData := []byte{}
		reader := bytes.NewReader(originalData)

		// Encrypt
		encReader, metadata, err := encryptor.EncryptDocument(ctx, reader, 0)
		require.NoError(t, err)

		encryptedData, err := io.ReadAll(encReader)
		require.NoError(t, err)
		assert.Empty(t, encryptedData)

		// Decrypt
		decReader, err := encryptor.DecryptDocument(ctx, bytes.NewReader(encryptedData), metadata)
		require.NoError(t, err)

		decryptedData, err := io.ReadAll(decReader)
		require.NoError(t, err)
		assert.Empty(t, decryptedData)
	})

	t.Run("different encryptions produce different ciphertext (different IV)", func(t *testing.T) {
		originalData := []byte("Same content encrypted twice")

		// First encryption
		enc1Reader, meta1, err := encryptor.EncryptDocument(ctx, bytes.NewReader(originalData), int64(len(originalData)))
		require.NoError(t, err)
		encrypted1, err := io.ReadAll(enc1Reader)
		require.NoError(t, err)

		// Second encryption
		enc2Reader, meta2, err := encryptor.EncryptDocument(ctx, bytes.NewReader(originalData), int64(len(originalData)))
		require.NoError(t, err)
		encrypted2, err := io.ReadAll(enc2Reader)
		require.NoError(t, err)

		// Different IVs
		assert.NotEqual(t, meta1.IV, meta2.IV)

		// Different ciphertext
		assert.NotEqual(t, encrypted1, encrypted2)

		// But both decrypt to same plaintext
		dec1Reader, _ := encryptor.DecryptDocument(ctx, bytes.NewReader(encrypted1), meta1)
		dec1, _ := io.ReadAll(dec1Reader)

		dec2Reader, _ := encryptor.DecryptDocument(ctx, bytes.NewReader(encrypted2), meta2)
		dec2, _ := io.ReadAll(dec2Reader)

		assert.Equal(t, dec1, dec2)
		assert.Equal(t, originalData, dec1)
	})
}

func TestDocumentEncryptor_EncryptToWriter(t *testing.T) {
	keyProvider, err := NewLocalKeyProvider(nil)
	require.NoError(t, err)

	encryptor, err := NewDocumentEncryptor(keyProvider, nil, DefaultDocumentEncryptorConfig())
	require.NoError(t, err)

	ctx := context.Background()

	t.Run("encrypts to writer and tracks bytes", func(t *testing.T) {
		originalData := []byte("Test content for writer encryption")
		reader := bytes.NewReader(originalData)
		writer := &bytes.Buffer{}

		metadata, bytesWritten, err := encryptor.EncryptToWriter(ctx, reader, writer, int64(len(originalData)))
		require.NoError(t, err)

		assert.Equal(t, int64(len(originalData)), bytesWritten)
		assert.Equal(t, bytesWritten, metadata.EncryptedSize)

		// Verify we can decrypt
		decReader, err := encryptor.DecryptDocument(ctx, bytes.NewReader(writer.Bytes()), metadata)
		require.NoError(t, err)

		decrypted, err := io.ReadAll(decReader)
		require.NoError(t, err)
		assert.Equal(t, originalData, decrypted)
	})
}

func TestDocumentEncryptor_DecryptToWriter(t *testing.T) {
	keyProvider, err := NewLocalKeyProvider(nil)
	require.NoError(t, err)

	encryptor, err := NewDocumentEncryptor(keyProvider, nil, DefaultDocumentEncryptorConfig())
	require.NoError(t, err)

	ctx := context.Background()

	t.Run("decrypts to writer", func(t *testing.T) {
		originalData := []byte("Test content for writer decryption")

		// First encrypt
		encReader, metadata, err := encryptor.EncryptDocument(ctx, bytes.NewReader(originalData), int64(len(originalData)))
		require.NoError(t, err)
		encrypted, err := io.ReadAll(encReader)
		require.NoError(t, err)

		// Decrypt to writer
		decWriter := &bytes.Buffer{}
		bytesWritten, err := encryptor.DecryptToWriter(ctx, bytes.NewReader(encrypted), decWriter, metadata)
		require.NoError(t, err)

		assert.Equal(t, int64(len(originalData)), bytesWritten)
		assert.Equal(t, originalData, decWriter.Bytes())
	})
}

func TestDocumentEncryptor_DecryptWithInvalidMetadata(t *testing.T) {
	keyProvider, err := NewLocalKeyProvider(nil)
	require.NoError(t, err)

	encryptor, err := NewDocumentEncryptor(keyProvider, nil, DefaultDocumentEncryptorConfig())
	require.NoError(t, err)

	ctx := context.Background()

	t.Run("fails with nil metadata", func(t *testing.T) {
		_, err := encryptor.DecryptDocument(ctx, bytes.NewReader([]byte("data")), nil)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "metadata is required")
	})

	t.Run("fails with invalid IV", func(t *testing.T) {
		metadata := &DocumentEncryptionMetadata{
			IV:         "invalid-base64!!",
			KeyVersion: 1,
		}
		_, err := encryptor.DecryptDocument(ctx, bytes.NewReader([]byte("data")), metadata)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to decode IV")
	})

	t.Run("fails with wrong IV length", func(t *testing.T) {
		metadata := &DocumentEncryptionMetadata{
			IV:         "dG9vc2hvcnQ=", // "tooshort" in base64
			KeyVersion: 1,
		}
		_, err := encryptor.DecryptDocument(ctx, bytes.NewReader([]byte("data")), metadata)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid IV length")
	})

	t.Run("fails with non-existent key version", func(t *testing.T) {
		// Valid 16-byte IV
		validIV := "AAAAAAAAAAAAAAAAAAAAAA==" // 16 bytes of zeros
		metadata := &DocumentEncryptionMetadata{
			IV:         validIV,
			KeyVersion: 999, // Non-existent version
		}
		_, err := encryptor.DecryptDocument(ctx, bytes.NewReader([]byte("data")), metadata)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to get encryption key")
	})
}

func TestDocumentEncryptor_TamperedCiphertext(t *testing.T) {
	keyProvider, err := NewLocalKeyProvider(nil)
	require.NoError(t, err)

	encryptor, err := NewDocumentEncryptor(keyProvider, nil, DefaultDocumentEncryptorConfig())
	require.NoError(t, err)

	ctx := context.Background()

	t.Run("tampered ciphertext produces garbage (not detected in CTR mode)", func(t *testing.T) {
		originalData := []byte("Sensitive document content that must not be tampered with")

		// Encrypt
		encReader, metadata, err := encryptor.EncryptDocument(ctx, bytes.NewReader(originalData), int64(len(originalData)))
		require.NoError(t, err)

		encrypted, err := io.ReadAll(encReader)
		require.NoError(t, err)

		// Tamper with ciphertext
		if len(encrypted) > 5 {
			encrypted[5] ^= 0xFF // Flip bits
		}

		// Decrypt - will succeed but produce different content
		// Note: CTR mode doesn't provide authentication, so tampering isn't detected
		// This is acceptable for our use case where files have checksums
		decReader, err := encryptor.DecryptDocument(ctx, bytes.NewReader(encrypted), metadata)
		require.NoError(t, err)

		decrypted, err := io.ReadAll(decReader)
		require.NoError(t, err)

		// Decrypted content should NOT match original (tampering affected output)
		assert.NotEqual(t, originalData, decrypted)
	})
}

func TestDocumentEncryptor_GetStats(t *testing.T) {
	keyProvider, err := NewLocalKeyProvider(nil)
	require.NoError(t, err)

	encryptor, err := NewDocumentEncryptor(keyProvider, nil, DefaultDocumentEncryptorConfig())
	require.NoError(t, err)

	ctx := context.Background()

	// Initial stats should be zero
	stats := encryptor.GetStats()
	assert.Equal(t, int64(0), stats.EncryptedCount)
	assert.Equal(t, int64(0), stats.EncryptedBytes)
	assert.Equal(t, int64(0), stats.DecryptedCount)
	assert.Equal(t, int64(0), stats.DecryptedBytes)

	// Encrypt some data
	data1 := []byte("First document")
	enc1, meta1, _ := encryptor.EncryptDocument(ctx, bytes.NewReader(data1), int64(len(data1)))
	io.ReadAll(enc1)

	data2 := []byte("Second document with more content")
	enc2, meta2, _ := encryptor.EncryptDocument(ctx, bytes.NewReader(data2), int64(len(data2)))
	encrypted2, _ := io.ReadAll(enc2)

	stats = encryptor.GetStats()
	assert.Equal(t, int64(2), stats.EncryptedCount)
	assert.Equal(t, int64(len(data1)+len(data2)), stats.EncryptedBytes)

	// Decrypt one
	dec, _ := encryptor.DecryptDocument(ctx, bytes.NewReader(encrypted2), meta2)
	io.ReadAll(dec)

	stats = encryptor.GetStats()
	assert.Equal(t, int64(1), stats.DecryptedCount)
	assert.Equal(t, meta1.OriginalSize+meta2.OriginalSize-meta1.OriginalSize, stats.DecryptedBytes) // Only second was decrypted
}

func TestShouldEncryptDocument(t *testing.T) {
	tests := []struct {
		category string
		expected bool
	}{
		{"owner_document", true},
		{"tenant_document", true},
		{"financial_document", true},
		{"contract_document", true},
		{"legal_document", true},
		{"user_document", true},
		{"lease_document", true},
		{"property_image", false},
		{"property_document", false},
		{"user_avatar", false},
		{"maintenance_photo", false},
		{"marketing_material", false},
		{"other", false},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(tt.category, func(t *testing.T) {
			result := ShouldEncryptDocument(tt.category)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestSensitiveDocumentCategories(t *testing.T) {
	categories := SensitiveDocumentCategories()
	assert.Len(t, categories, 7)
	assert.Contains(t, categories, "owner_document")
	assert.Contains(t, categories, "tenant_document")
	assert.Contains(t, categories, "financial_document")
}

// Benchmark tests
func BenchmarkDocumentEncryptor_Encrypt1MB(b *testing.B) {
	keyProvider, _ := NewLocalKeyProvider(nil)
	encryptor, _ := NewDocumentEncryptor(keyProvider, nil, DefaultDocumentEncryptorConfig())
	ctx := context.Background()

	data := make([]byte, 1024*1024)
	rand.Read(data)

	b.ResetTimer()
	b.SetBytes(int64(len(data)))

	for i := 0; i < b.N; i++ {
		reader := bytes.NewReader(data)
		encReader, _, _ := encryptor.EncryptDocument(ctx, reader, int64(len(data)))
		io.Copy(io.Discard, encReader)
	}
}

func BenchmarkDocumentEncryptor_Decrypt1MB(b *testing.B) {
	keyProvider, _ := NewLocalKeyProvider(nil)
	encryptor, _ := NewDocumentEncryptor(keyProvider, nil, DefaultDocumentEncryptorConfig())
	ctx := context.Background()

	data := make([]byte, 1024*1024)
	rand.Read(data)

	// Pre-encrypt
	encReader, metadata, _ := encryptor.EncryptDocument(ctx, bytes.NewReader(data), int64(len(data)))
	encrypted, _ := io.ReadAll(encReader)

	b.ResetTimer()
	b.SetBytes(int64(len(data)))

	for i := 0; i < b.N; i++ {
		decReader, _ := encryptor.DecryptDocument(ctx, bytes.NewReader(encrypted), metadata)
		io.Copy(io.Discard, decReader)
	}
}
