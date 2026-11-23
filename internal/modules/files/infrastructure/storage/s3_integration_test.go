package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"testing"
	"time"

	"maagi/internal/modules/files/application/interfaces"
	"maagi/internal/shared/infrastructure/logger"
)

// TestS3Integration tests S3 integration with Garage
func TestS3Integration(t *testing.T) {
	// Skip if S3 credentials are not set
	if os.Getenv("S3_ACCESS_KEY_ID") == "" {
		t.Skip("Skipping S3 integration test: S3_ACCESS_KEY_ID not set")
	}

	// Create logger
	log := logger.NewTestDomainLogger()

	// Create S3 config from environment
	config := S3Config{
		Region:          getEnv("S3_REGION", "garage"),
		Endpoint:        getEnv("S3_ENDPOINT", "http://localhost:3902"),
		AccessKeyID:     os.Getenv("S3_ACCESS_KEY_ID"),
		SecretAccessKey: os.Getenv("S3_SECRET_ACCESS_KEY"),
		UseSSL:          getEnv("S3_USE_SSL", "false") == "true",
		ForcePathStyle:  getEnv("S3_FORCE_PATH_STYLE", "true") == "true",
	}

	// Create S3 storage
	storage, err := NewS3Storage(config, log)
	if err != nil {
		t.Fatalf("Failed to create S3 storage: %v", err)
	}

	// Create bucket manager
	bucketManager := NewBucketManager(storage.s3Client, log)

	ctx := context.Background()
	testBucket := getEnv("S3_DEFAULT_BUCKET", "maagi-storage")
	tenantID := "test-tenant-" + fmt.Sprintf("%d", time.Now().Unix())

	t.Run("BucketOperations", func(t *testing.T) {
		// Test bucket existence check
		exists, err := bucketManager.BucketExists(ctx, testBucket)
		if err != nil {
			t.Fatalf("Failed to check bucket existence: %v", err)
		}

		if !exists {
			// Create bucket if it doesn't exist
			err = bucketManager.CreateBucket(ctx, testBucket, config.Region)
			if err != nil {
				t.Fatalf("Failed to create bucket: %v", err)
			}
		}

		// Verify bucket exists now
		exists, err = bucketManager.BucketExists(ctx, testBucket)
		if err != nil {
			t.Fatalf("Failed to check bucket existence after creation: %v", err)
		}
		if !exists {
			t.Fatal("Bucket should exist after creation")
		}
	})

	t.Run("UploadAndDownload", func(t *testing.T) {
		// Test file upload
		content := []byte("Hello from Garage S3 integration test!")
		uploadReq := interfaces.UploadRequest{
			BucketName:  testBucket,
			FileName:    "test-file.txt",
			Content:     bytes.NewReader(content),
			ContentType: "text/plain",
			FileSize:    int64(len(content)),
			Metadata: map[string]string{
				"tenant_id":   tenantID,
				"uploaded_by": "test-user",
				"category":    "test",
			},
		}

		result, err := storage.UploadFile(ctx, uploadReq)
		if err != nil {
			t.Fatalf("Failed to upload file: %v", err)
		}

		if result.StoragePath == "" {
			t.Fatal("Storage path should not be empty")
		}

		t.Logf("File uploaded successfully to: %s", result.StoragePath)

		// Test file download
		reader, err := storage.DownloadFile(ctx, result.StoragePath)
		if err != nil {
			t.Fatalf("Failed to download file: %v", err)
		}
		defer reader.Close()

		// Read and verify content
		buf := new(bytes.Buffer)
		_, err = buf.ReadFrom(reader)
		if err != nil {
			t.Fatalf("Failed to read downloaded content: %v", err)
		}

		if buf.String() != string(content) {
			t.Fatalf("Downloaded content mismatch. Expected: %s, Got: %s", string(content), buf.String())
		}

		t.Log("File downloaded and verified successfully")

		// Test file existence
		exists, err := storage.FileExists(ctx, result.StoragePath)
		if err != nil {
			t.Fatalf("Failed to check file existence: %v", err)
		}
		if !exists {
			t.Fatal("File should exist")
		}

		// Test file info
		fileInfo, err := storage.GetFileInfo(ctx, result.StoragePath)
		if err != nil {
			t.Fatalf("Failed to get file info: %v", err)
		}

		if fileInfo.Size != int64(len(content)) {
			t.Fatalf("File size mismatch. Expected: %d, Got: %d", len(content), fileInfo.Size)
		}

		t.Logf("File info: Name=%s, Size=%d, ContentType=%s", fileInfo.Name, fileInfo.Size, fileInfo.ContentType)

		// Test pre-signed URL
		url, err := storage.GetFileURL(ctx, result.StoragePath, 1*time.Hour)
		if err != nil {
			t.Fatalf("Failed to generate pre-signed URL: %v", err)
		}

		if url == "" {
			t.Fatal("Pre-signed URL should not be empty")
		}

		t.Logf("Generated pre-signed URL: %s", url)

		// Test tenant access validation
		err = storage.ValidateTenantAccess(ctx, result.StoragePath, tenantID)
		if err != nil {
			t.Fatalf("Tenant access validation failed: %v", err)
		}

		// Test cross-tenant access denial
		err = storage.ValidateTenantAccess(ctx, result.StoragePath, "different-tenant")
		if err == nil {
			t.Fatal("Cross-tenant access should be denied")
		}

		// Cleanup: Delete test file
		err = storage.DeleteFile(ctx, result.StoragePath)
		if err != nil {
			t.Fatalf("Failed to delete file: %v", err)
		}

		// Verify file is deleted
		exists, err = storage.FileExists(ctx, result.StoragePath)
		if err != nil {
			t.Fatalf("Failed to check file existence after deletion: %v", err)
		}
		if exists {
			t.Fatal("File should not exist after deletion")
		}

		t.Log("File deleted successfully")
	})

	t.Run("LargeFileUpload", func(t *testing.T) {
		// Test multipart upload with a larger file (10 MB)
		size := 10 * 1024 * 1024 // 10 MB
		content := make([]byte, size)
		for i := range content {
			content[i] = byte(i % 256)
		}

		uploadReq := interfaces.UploadRequest{
			BucketName:  testBucket,
			FileName:    "large-test-file.bin",
			Content:     bytes.NewReader(content),
			ContentType: "application/octet-stream",
			FileSize:    int64(len(content)),
			Metadata: map[string]string{
				"tenant_id":   tenantID,
				"uploaded_by": "test-user",
				"category":    "test",
			},
		}

		start := time.Now()
		result, err := storage.UploadFile(ctx, uploadReq)
		duration := time.Since(start)

		if err != nil {
			t.Fatalf("Failed to upload large file: %v", err)
		}

		t.Logf("Large file uploaded successfully in %v to: %s", duration, result.StoragePath)

		// Cleanup
		err = storage.DeleteFile(ctx, result.StoragePath)
		if err != nil {
			t.Logf("Warning: Failed to delete large test file: %v", err)
		}
	})

	t.Run("RetryLogic", func(t *testing.T) {
		// Test retry logic with error handler
		errorHandler := NewS3ErrorHandler(log)
		retryConfig := DefaultRetryConfig()

		// Simulate operation with retries using a retryable error
		var attempts int
		err := RetryWithBackoff(ctx, retryConfig, func() error {
			attempts++
			if attempts < 2 {
				// Fail first attempt to trigger retry with retryable error
				return io.ErrUnexpectedEOF
			}
			return nil
		}, log)

		if err != nil {
			t.Fatalf("Retry logic failed: %v", err)
		}

		if attempts != 2 {
			t.Fatalf("Expected 2 attempts, got %d", attempts)
		}

		t.Logf("Retry logic working correctly with %d attempts", attempts)

		// Test error handler
		testErr := fmt.Errorf("test error")
		handledErr := errorHandler.HandleError(testErr, "TestOperation", map[string]interface{}{
			"bucket": testBucket,
			"key":    "test-key",
		})

		if handledErr == nil {
			t.Fatal("Error handler should return error")
		}
	})

	t.Run("CircuitBreaker", func(t *testing.T) {
		// Test circuit breaker
		cb := NewCircuitBreaker(3, 1*time.Second, log)

		// Test circuit breaker with failures
		for i := 0; i < 3; i++ {
			err := cb.Execute(func() error {
				return fmt.Errorf("simulated error")
			})
			if err == nil {
				t.Fatal("Expected error")
			}
		}

		// Circuit should be open now
		err := cb.Execute(func() error {
			return nil
		})
		if err == nil || err.Error() != "circuit breaker is open" {
			t.Fatal("Circuit breaker should be open")
		}

		t.Logf("Circuit breaker state: %s", cb.GetState())

		// Wait for reset timeout
		time.Sleep(1100 * time.Millisecond)

		// Should be half-open, successful operation should close it
		err = cb.Execute(func() error {
			return nil
		})
		if err != nil {
			t.Fatalf("Operation should succeed in half-open state: %v", err)
		}

		if cb.GetState() != "closed" {
			t.Fatalf("Circuit breaker should be closed, got: %s", cb.GetState())
		}

		t.Log("Circuit breaker working correctly")
	})
}

// getEnv gets an environment variable with a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
