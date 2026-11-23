package encryption

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"sync"
)

// DocumentEncryptionMetadata contains metadata needed for decryption
type DocumentEncryptionMetadata struct {
	// IV is the initialization vector used for encryption (base64 encoded)
	IV string `json:"iv"`

	// KeyVersion is the version of the encryption key used
	KeyVersion int `json:"key_version"`

	// Algorithm is the encryption algorithm used
	Algorithm string `json:"algorithm"`

	// OriginalSize is the size of the original unencrypted file
	OriginalSize int64 `json:"original_size"`

	// EncryptedSize is the size of the encrypted file
	EncryptedSize int64 `json:"encrypted_size"`

	// ChunkSize is the size of chunks used for streaming encryption
	ChunkSize int `json:"chunk_size"`
}

// DocumentEncryptor handles streaming encryption/decryption of documents
// Uses AES-256-CTR mode for streaming without authentication overhead per chunk
type DocumentEncryptor struct {
	keyProvider KeyProvider
	logger      Logger

	// Configuration
	chunkSize int // Default: 64KB chunks

	// Metrics
	mu              sync.RWMutex
	encryptedCount  int64
	encryptedBytes  int64
	decryptedCount  int64
	decryptedBytes  int64
}

// DocumentEncryptorConfig holds configuration for DocumentEncryptor
type DocumentEncryptorConfig struct {
	// ChunkSize is the size of chunks for streaming encryption (default: 64KB)
	ChunkSize int
}

// DefaultDocumentEncryptorConfig returns default configuration
func DefaultDocumentEncryptorConfig() DocumentEncryptorConfig {
	return DocumentEncryptorConfig{
		ChunkSize: 64 * 1024, // 64KB chunks
	}
}

// NewDocumentEncryptor creates a new DocumentEncryptor
func NewDocumentEncryptor(keyProvider KeyProvider, logger Logger, config DocumentEncryptorConfig) (*DocumentEncryptor, error) {
	if keyProvider == nil {
		return nil, fmt.Errorf("key provider is required")
	}

	if config.ChunkSize <= 0 {
		config.ChunkSize = 64 * 1024 // Default 64KB
	}

	return &DocumentEncryptor{
		keyProvider: keyProvider,
		logger:      logger,
		chunkSize:   config.ChunkSize,
	}, nil
}

// EncryptDocument encrypts a document using streaming AES-256-CTR
// Returns an io.Reader that produces encrypted content and metadata for decryption
func (e *DocumentEncryptor) EncryptDocument(ctx context.Context, reader io.Reader, originalSize int64) (io.Reader, *DocumentEncryptionMetadata, error) {
	// Get the current encryption key
	key, keyVersion, err := e.keyProvider.GetCurrentKey()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get encryption key: %w", err)
	}

	// Generate random IV (16 bytes for AES)
	iv := make([]byte, aes.BlockSize)
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return nil, nil, fmt.Errorf("failed to generate IV: %w", err)
	}

	// Create AES cipher block
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create cipher: %w", err)
	}

	// Create CTR stream cipher
	stream := cipher.NewCTR(block, iv)

	// Create encrypted reader
	encReader := &encryptedReader{
		reader:    reader,
		stream:    stream,
		chunkSize: e.chunkSize,
		buffer:    make([]byte, e.chunkSize),
	}

	// Create metadata
	metadata := &DocumentEncryptionMetadata{
		IV:           base64.StdEncoding.EncodeToString(iv),
		KeyVersion:   keyVersion,
		Algorithm:    "AES-256-CTR",
		OriginalSize: originalSize,
		ChunkSize:    e.chunkSize,
	}

	// Update metrics
	e.mu.Lock()
	e.encryptedCount++
	e.encryptedBytes += originalSize
	e.mu.Unlock()

	// Track key usage
	e.keyProvider.IncrementUsageCount(keyVersion)

	if e.logger != nil {
		e.logger.Debug("Document encryption started",
			LogField{Key: "key_version", Value: keyVersion},
			LogField{Key: "original_size", Value: originalSize},
			LogField{Key: "chunk_size", Value: e.chunkSize},
		)
	}

	return encReader, metadata, nil
}

// DecryptDocument decrypts a document using the metadata stored during encryption
func (e *DocumentEncryptor) DecryptDocument(ctx context.Context, reader io.Reader, metadata *DocumentEncryptionMetadata) (io.Reader, error) {
	if metadata == nil {
		return nil, fmt.Errorf("encryption metadata is required")
	}

	// Decode IV
	iv, err := base64.StdEncoding.DecodeString(metadata.IV)
	if err != nil {
		return nil, fmt.Errorf("failed to decode IV: %w", err)
	}

	if len(iv) != aes.BlockSize {
		return nil, fmt.Errorf("invalid IV length: expected %d, got %d", aes.BlockSize, len(iv))
	}

	// Get the key for the version used during encryption
	key, err := e.keyProvider.GetKeyByVersion(metadata.KeyVersion)
	if err != nil {
		return nil, fmt.Errorf("failed to get encryption key for version %d: %w", metadata.KeyVersion, err)
	}

	// Create AES cipher block
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %w", err)
	}

	// Create CTR stream cipher with same IV
	stream := cipher.NewCTR(block, iv)

	// Determine chunk size (use stored value or default)
	chunkSize := metadata.ChunkSize
	if chunkSize <= 0 {
		chunkSize = e.chunkSize
	}

	// Create decrypted reader
	decReader := &decryptedReader{
		reader:    reader,
		stream:    stream,
		chunkSize: chunkSize,
		buffer:    make([]byte, chunkSize),
	}

	// Update metrics
	e.mu.Lock()
	e.decryptedCount++
	e.decryptedBytes += metadata.OriginalSize
	e.mu.Unlock()

	if e.logger != nil {
		e.logger.Debug("Document decryption started",
			LogField{Key: "key_version", Value: metadata.KeyVersion},
			LogField{Key: "original_size", Value: metadata.OriginalSize},
		)
	}

	return decReader, nil
}

// EncryptToWriter encrypts from reader and writes to writer (for large files)
// Returns metadata and number of bytes written
func (e *DocumentEncryptor) EncryptToWriter(ctx context.Context, reader io.Reader, writer io.Writer, originalSize int64) (*DocumentEncryptionMetadata, int64, error) {
	encReader, metadata, err := e.EncryptDocument(ctx, reader, originalSize)
	if err != nil {
		return nil, 0, err
	}

	bytesWritten, err := io.Copy(writer, encReader)
	if err != nil {
		return nil, bytesWritten, fmt.Errorf("failed to write encrypted content: %w", err)
	}

	metadata.EncryptedSize = bytesWritten
	return metadata, bytesWritten, nil
}

// DecryptToWriter decrypts from reader and writes to writer
func (e *DocumentEncryptor) DecryptToWriter(ctx context.Context, reader io.Reader, writer io.Writer, metadata *DocumentEncryptionMetadata) (int64, error) {
	decReader, err := e.DecryptDocument(ctx, reader, metadata)
	if err != nil {
		return 0, err
	}

	return io.Copy(writer, decReader)
}

// GetStats returns encryption statistics
func (e *DocumentEncryptor) GetStats() DocumentEncryptorStats {
	e.mu.RLock()
	defer e.mu.RUnlock()

	return DocumentEncryptorStats{
		EncryptedCount: e.encryptedCount,
		EncryptedBytes: e.encryptedBytes,
		DecryptedCount: e.decryptedCount,
		DecryptedBytes: e.decryptedBytes,
	}
}

// DocumentEncryptorStats holds encryption statistics
type DocumentEncryptorStats struct {
	EncryptedCount int64 `json:"encrypted_count"`
	EncryptedBytes int64 `json:"encrypted_bytes"`
	DecryptedCount int64 `json:"decrypted_count"`
	DecryptedBytes int64 `json:"decrypted_bytes"`
}

// encryptedReader implements io.Reader for streaming encryption
type encryptedReader struct {
	reader    io.Reader
	stream    cipher.Stream
	chunkSize int
	buffer    []byte
	eof       bool
}

func (r *encryptedReader) Read(p []byte) (int, error) {
	if r.eof {
		return 0, io.EOF
	}

	// Read from underlying reader
	n, err := r.reader.Read(p)
	if err != nil && err != io.EOF {
		return n, err
	}

	// Encrypt the data in place
	if n > 0 {
		r.stream.XORKeyStream(p[:n], p[:n])
	}

	if err == io.EOF {
		r.eof = true
		if n == 0 {
			return 0, io.EOF
		}
	}

	return n, nil
}

// decryptedReader implements io.Reader for streaming decryption
type decryptedReader struct {
	reader    io.Reader
	stream    cipher.Stream
	chunkSize int
	buffer    []byte
	eof       bool
}

func (r *decryptedReader) Read(p []byte) (int, error) {
	if r.eof {
		return 0, io.EOF
	}

	// Read from underlying reader
	n, err := r.reader.Read(p)
	if err != nil && err != io.EOF {
		return n, err
	}

	// Decrypt the data in place (CTR mode is symmetric)
	if n > 0 {
		r.stream.XORKeyStream(p[:n], p[:n])
	}

	if err == io.EOF {
		r.eof = true
		if n == 0 {
			return 0, io.EOF
		}
	}

	return n, nil
}

// ShouldEncryptDocument determines if a document should be encrypted based on category
func ShouldEncryptDocument(category string) bool {
	sensitiveCategories := map[string]bool{
		"owner_document":      true,
		"tenant_document":     true,
		"financial_document":  true,
		"contract_document":   true,
		"legal_document":      true,
		"user_document":       true,
		"lease_document":      true,
	}
	return sensitiveCategories[category]
}

// SensitiveDocumentCategories returns list of categories that require encryption
func SensitiveDocumentCategories() []string {
	return []string{
		"owner_document",
		"tenant_document",
		"financial_document",
		"contract_document",
		"legal_document",
		"user_document",
		"lease_document",
	}
}
