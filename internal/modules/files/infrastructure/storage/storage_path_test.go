package storage

import (
	"bytes"
	"context"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/files/application/interfaces"
)

// TestS3ParseStoragePath tests the S3 storage path parsing logic
func TestS3ParseStoragePath(t *testing.T) {
	s3 := &S3Storage{}

	tests := []struct {
		name           string
		storagePath    string
		expectedBucket string
		expectedKey    string
	}{
		{
			name:           "standard s3 URI",
			storagePath:    "s3://maagi-files/tenants/abc/other/2026/03/10/file.csv",
			expectedBucket: "maagi-files",
			expectedKey:    "tenants/abc/other/2026/03/10/file.csv",
		},
		{
			name:           "s3 URI with different bucket",
			storagePath:    "s3://maagi-documents/tenants/abc/invoices/inv.pdf",
			expectedBucket: "maagi-documents",
			expectedKey:    "tenants/abc/invoices/inv.pdf",
		},
		{
			name:           "no protocol prefix falls back to default bucket",
			storagePath:    "tenants/abc/other/file.csv",
			expectedBucket: "default-bucket",
			expectedKey:    "tenants/abc/other/file.csv",
		},
		{
			name:           "corrupted double-prefix path (legacy bug)",
			storagePath:    "maagi-files/s3://maagi-files/tenants/abc/file.csv",
			expectedBucket: "maagi-files",
			expectedKey:    "tenants/abc/file.csv",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bucket, key := s3.parseStoragePath(tt.storagePath)
			assert.Equal(t, tt.expectedBucket, bucket, "bucket mismatch")
			assert.Equal(t, tt.expectedKey, key, "key mismatch")
		})
	}
}

// TestLocalStoragePathNoDuplicateBucket verifies local storage upload+download
// does not produce doubled bucket prefixes in the storage path
func TestLocalStoragePathNoDuplicateBucket(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "storage-path-test-")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	logger := &testLogger{}
	localStorage, err := NewLocalStorage(LocalStorageConfig{
		BasePath: tempDir,
		BaseURL:  "http://localhost:8080/files",
	}, logger)
	require.NoError(t, err)

	buckets := []string{"maagi-files", "maagi-documents", "invoices"}

	for _, bucket := range buckets {
		t.Run("bucket_"+bucket, func(t *testing.T) {
			content := "test content for " + bucket
			req := interfaces.UploadRequest{
				FileName:    "test.txt",
				ContentType: "text/plain",
				FileSize:    int64(len(content)),
				Content:     bytes.NewReader([]byte(content)),
				BucketName:  bucket,
				ACL:         "private",
				Metadata: map[string]string{
					"tenant_id": "test-tenant",
					"category":  "other",
				},
			}

			result, err := localStorage.UploadFile(context.Background(), req)
			require.NoError(t, err)

			// Storage path should contain the bucket exactly once
			doubledPrefix := bucket + "/" + bucket + "/"
			assert.False(t, strings.Contains(result.StoragePath, doubledPrefix),
				"Storage path must not contain doubled bucket prefix, got: %s", result.StoragePath)

			// Storage path should start with bucket
			assert.True(t, strings.HasPrefix(result.StoragePath, bucket+"/"),
				"Storage path should start with bucket, got: %s", result.StoragePath)

			// Download using the returned storage path should succeed
			reader, err := localStorage.DownloadFile(context.Background(), result.StoragePath)
			require.NoError(t, err, "Download failed for path: %s", result.StoragePath)
			defer reader.Close()

			downloaded, err := io.ReadAll(reader)
			require.NoError(t, err)
			assert.Equal(t, content, string(downloaded))
		})
	}
}

// testLogger is already defined in secure_path_generator_test.go
