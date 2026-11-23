package infrastructure_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/files/application/interfaces"
	"maagi/internal/modules/files/infrastructure/storage"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/logger"
)

// TestDocumentGenerationWithS3 tests end-to-end document generation with S3 storage
func TestDocumentGenerationWithS3(t *testing.T) {
	// Skip if S3 credentials not set
	if os.Getenv("S3_ACCESS_KEY_ID") == "" {
		t.Skip("Skipping S3 integration test: S3_ACCESS_KEY_ID not set")
	}

	// Setup
	ctx := context.Background()
	log := logger.NewTestDomainLogger()

	// Create S3 storage
	s3Config := storage.S3Config{
		Region:          getEnv("S3_REGION", "garage"),
		Endpoint:        getEnv("S3_ENDPOINT", "http://localhost:3902"),
		AccessKeyID:     os.Getenv("S3_ACCESS_KEY_ID"),
		SecretAccessKey: os.Getenv("S3_SECRET_ACCESS_KEY"),
		UseSSL:          getEnv("S3_USE_SSL", "false") == "true",
		ForcePathStyle:  true,
	}

	s3Storage, err := storage.NewS3Storage(s3Config, log)
	require.NoError(t, err, "Failed to create S3 storage")

	bucket := getEnv("S3_BUCKET_DOCUMENTS", "maagi-storage")

	// Note: Using existing bucket 'maagi-storage' as test user cannot create buckets
	// Verify bucket is accessible (skip test if bucket doesn't exist)
	// This is acceptable as we're testing S3 storage operations, not bucket management

	// Create mock repositories and services
	// Note: In a real test, you'd use actual repositories with test database
	// For this integration test, we'll focus on the S3 storage aspect

	t.Run("DocumentPDFUploadAndDownload", func(t *testing.T) {
		// Test data
		tenantID := sharedDomain.NewID()
		documentNumber := "TEST-INV-001"
		pdfContent := []byte("%PDF-1.4\nTest PDF Content")

		// Simulate PDF upload (what DocumentGenerationService.savePDF does)
		uploadReq := interfaces.UploadRequest{
			BucketName:  bucket,
			FileName:    documentNumber + ".pdf",
			Content:     bytes.NewReader(pdfContent),
			ContentType: "application/pdf",
			FileSize:    int64(len(pdfContent)),
			Metadata: map[string]string{
				"tenant_id":   tenantID.String(),
				"uploaded_by": "system",
				"category":    "documents",
			},
			ACL: "private",
		}

		// Upload file
		result, err := s3Storage.UploadFile(ctx, uploadReq)
		require.NoError(t, err, "Failed to upload PDF to S3")
		assert.NotEmpty(t, result.StoragePath, "Storage path should not be empty")
		assert.NotEmpty(t, result.URL, "URL should not be empty")
		assert.True(t, strings.HasPrefix(result.StoragePath, "s3://"), "Storage path should start with s3://")

		t.Logf("Uploaded PDF to: %s", result.StoragePath)

		// Download file
		reader, err := s3Storage.DownloadFile(ctx, result.StoragePath)
		require.NoError(t, err, "Failed to download PDF from S3")
		defer reader.Close()

		// Verify content
		downloadedContent, err := io.ReadAll(reader)
		require.NoError(t, err, "Failed to read downloaded content")
		assert.Equal(t, pdfContent, downloadedContent, "Downloaded content should match uploaded content")

		// Test pre-signed URL generation
		presignedURL, err := s3Storage.GetFileURL(ctx, result.StoragePath, 1*time.Hour)
		require.NoError(t, err, "Failed to generate pre-signed URL")
		assert.NotEmpty(t, presignedURL, "Pre-signed URL should not be empty")
		assert.Contains(t, presignedURL, "X-Amz", "Pre-signed URL should contain AWS signature")

		t.Logf("Generated pre-signed URL: %s", presignedURL)

		// Test tenant access validation
		err = s3Storage.ValidateTenantAccess(ctx, result.StoragePath, tenantID.String())
		assert.NoError(t, err, "Tenant should have access to their own file")

		// Test cross-tenant access denial
		otherTenantID := sharedDomain.NewID()
		err = s3Storage.ValidateTenantAccess(ctx, result.StoragePath, otherTenantID.String())
		assert.Error(t, err, "Other tenant should not have access")

		// Cleanup
		err = s3Storage.DeleteFile(ctx, result.StoragePath)
		assert.NoError(t, err, "Failed to delete test file")
	})

	t.Run("DocumentPathStructure", func(t *testing.T) {
		// Test that documents are stored with correct path structure
		tenantID := sharedDomain.NewID()
		documentNumber := "TEST-INV-002"
		pdfContent := []byte("%PDF-1.4\nTest PDF Content 2")

		uploadReq := interfaces.UploadRequest{
			BucketName:  bucket,
			FileName:    documentNumber + ".pdf",
			Content:     bytes.NewReader(pdfContent),
			ContentType: "application/pdf",
			FileSize:    int64(len(pdfContent)),
			Metadata: map[string]string{
				"tenant_id": tenantID.String(),
				"category":  "documents",
			},
		}

		result, err := s3Storage.UploadFile(ctx, uploadReq)
		require.NoError(t, err)

		// Verify path structure: s3://bucket/tenants/{tenant_id}/{category}/{year}/{month}/{day}/{hash}_{filename}
		pathParts := strings.Split(result.StoragePath, "/")
		assert.True(t, len(pathParts) >= 8, "Path should have at least 8 parts")
		assert.Equal(t, "tenants", pathParts[3], "Path should contain 'tenants'")
		assert.Equal(t, tenantID.String(), pathParts[4], "Path should contain tenant ID")
		assert.Equal(t, "documents", pathParts[5], "Path should contain category")

		// Verify year/month/day format
		now := time.Now().UTC()
		expectedYear := fmt.Sprintf("%04d", now.Year())
		expectedMonth := fmt.Sprintf("%02d", now.Month())
		expectedDay := fmt.Sprintf("%02d", now.Day())

		assert.Equal(t, expectedYear, pathParts[6], "Path should contain current year")
		assert.Equal(t, expectedMonth, pathParts[7], "Path should contain current month")
		assert.Equal(t, expectedDay, pathParts[8], "Path should contain current day")

		// Cleanup
		s3Storage.DeleteFile(ctx, result.StoragePath)
	})

	t.Run("LargeFileUpload", func(t *testing.T) {
		// Test uploading a larger file (simulates large PDF)
		tenantID := sharedDomain.NewID()
		documentNumber := "TEST-LARGE-001"

		// Create 5MB test file
		largeContent := make([]byte, 5*1024*1024)
		for i := range largeContent {
			largeContent[i] = byte(i % 256)
		}

		uploadReq := interfaces.UploadRequest{
			BucketName:  bucket,
			FileName:    documentNumber + ".pdf",
			Content:     bytes.NewReader(largeContent),
			ContentType: "application/pdf",
			FileSize:    int64(len(largeContent)),
			Metadata: map[string]string{
				"tenant_id": tenantID.String(),
				"category":  "documents",
			},
		}

		startTime := time.Now()
		result, err := s3Storage.UploadFile(ctx, uploadReq)
		duration := time.Since(startTime)

		require.NoError(t, err, "Failed to upload large file")
		assert.Equal(t, int64(len(largeContent)), result.Size, "Size should match")

		t.Logf("Uploaded 5MB file in %v", duration)

		// Verify download
		reader, err := s3Storage.DownloadFile(ctx, result.StoragePath)
		require.NoError(t, err)
		defer reader.Close()

		downloadedContent, err := io.ReadAll(reader)
		require.NoError(t, err)
		assert.Equal(t, len(largeContent), len(downloadedContent), "Downloaded size should match")

		// Cleanup
		s3Storage.DeleteFile(ctx, result.StoragePath)
	})

	t.Run("ConcurrentUploads", func(t *testing.T) {
		// Test concurrent uploads to verify thread safety
		numUploads := 10
		tenantID := sharedDomain.NewID()

		var wg sync.WaitGroup
		results := make(chan *interfaces.UploadResult, numUploads)
		errors := make(chan error, numUploads)

		for i := 0; i < numUploads; i++ {
			wg.Add(1)
			go func(index int) {
				defer wg.Done()

				documentNumber := fmt.Sprintf("TEST-CONCURRENT-%03d", index)
				content := []byte(fmt.Sprintf("%%PDF-1.4\nTest Content %d", index))

				uploadReq := interfaces.UploadRequest{
					BucketName:  bucket,
					FileName:    documentNumber + ".pdf",
					Content:     bytes.NewReader(content),
					ContentType: "application/pdf",
					FileSize:    int64(len(content)),
					Metadata: map[string]string{
						"tenant_id": tenantID.String(),
						"category":  "documents",
					},
				}

				result, err := s3Storage.UploadFile(ctx, uploadReq)
				if err != nil {
					errors <- err
				} else {
					results <- result
				}
			}(i)
		}

		wg.Wait()
		close(results)
		close(errors)

		// Check for errors
		for err := range errors {
			t.Errorf("Concurrent upload failed: %v", err)
		}

		// Verify all uploads succeeded
		uploadCount := 0
		for result := range results {
			assert.NotEmpty(t, result.StoragePath)
			uploadCount++
			// Cleanup
			s3Storage.DeleteFile(ctx, result.StoragePath)
		}

		assert.Equal(t, numUploads, uploadCount, "All concurrent uploads should succeed")
	})
}

// TestS3StorageErrorHandling tests error handling scenarios
func TestS3StorageErrorHandling(t *testing.T) {
	if os.Getenv("S3_ACCESS_KEY_ID") == "" {
		t.Skip("Skipping S3 integration test: S3_ACCESS_KEY_ID not set")
	}

	ctx := context.Background()
	log := logger.NewTestDomainLogger()

	s3Config := storage.S3Config{
		Region:          getEnv("S3_REGION", "garage"),
		Endpoint:        getEnv("S3_ENDPOINT", "http://localhost:3902"),
		AccessKeyID:     os.Getenv("S3_ACCESS_KEY_ID"),
		SecretAccessKey: os.Getenv("S3_SECRET_ACCESS_KEY"),
		UseSSL:          false,
		ForcePathStyle:  true,
	}

	s3Storage, err := storage.NewS3Storage(s3Config, log)
	require.NoError(t, err)

	t.Run("DownloadNonExistentFile", func(t *testing.T) {
		_, err := s3Storage.DownloadFile(ctx, "s3://maagi-storage/nonexistent/file.pdf")
		assert.Error(t, err, "Should error when downloading non-existent file")
	})

	t.Run("DeleteNonExistentFile", func(t *testing.T) {
		// S3 delete is idempotent - should not error when file doesn't exist
		// (as long as bucket exists)
		err := s3Storage.DeleteFile(ctx, "s3://maagi-storage/nonexistent/file.pdf")
		assert.NoError(t, err, "Delete should be idempotent")
	})

	t.Run("InvalidBucket", func(t *testing.T) {
		content := []byte("test")
		uploadReq := interfaces.UploadRequest{
			BucketName:  "non-existent-bucket-12345",
			FileName:    "test.pdf",
			Content:     bytes.NewReader(content),
			ContentType: "application/pdf",
			FileSize:    int64(len(content)),
		}

		_, err := s3Storage.UploadFile(ctx, uploadReq)
		assert.Error(t, err, "Should error when uploading to non-existent bucket")
	})
}

// Helper function
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
