package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"time"

	"github.com/aws/smithy-go"
	smithyhttp "github.com/aws/smithy-go/transport/http"

	"maagi/internal/shared/domain"
)

// RetryConfig configures retry behavior
type RetryConfig struct {
	MaxRetries     int
	InitialBackoff time.Duration
	MaxBackoff     time.Duration
	Multiplier     float64
}

// DefaultRetryConfig returns default retry configuration
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxRetries:     3,
		InitialBackoff: 100 * time.Millisecond,
		MaxBackoff:     5 * time.Second,
		Multiplier:     2.0,
	}
}

// RetryableError checks if an error is retryable
func RetryableError(err error) bool {
	if err == nil {
		return false
	}

	// The request never got an answer, or the answer couldn't be read
	var sendErr *smithyhttp.RequestSendError
	var decodeErr *smithy.DeserializationError
	if errors.As(err, &sendErr) || errors.As(err, &decodeErr) {
		return true
	}

	// Errors the service answered with
	var apiErr smithy.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.ErrorCode() {
		case
			"RequestTimeout",
			"ServiceUnavailable",
			"InternalError",
			"SlowDown",
			"RequestLimitExceeded",
			"ThrottlingException",
			"TooManyRequests",
			"ProvisionedThroughputExceededException":
			return true
		}
	}

	// Network errors
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return true
	}

	return false
}

// RetryWithBackoff retries an operation with exponential backoff
func RetryWithBackoff(ctx context.Context, config RetryConfig, operation func() error, logger domain.Logger) error {
	var lastErr error
	backoff := config.InitialBackoff

	for attempt := 0; attempt <= config.MaxRetries; attempt++ {
		// Try the operation
		err := operation()
		if err == nil {
			if attempt > 0 && logger != nil {
				logger.Info("Operation succeeded after retry",
					domain.Field{Key: "attempt", Value: attempt + 1})
			}
			return nil
		}

		lastErr = err

		// Check if error is retryable
		if !RetryableError(err) {
			return err
		}

		// Don't sleep after last attempt
		if attempt == config.MaxRetries {
			break
		}

		// Log retry attempt
		if logger != nil {
			logger.Warn("Retrying operation after error",
				domain.Field{Key: "attempt", Value: attempt + 1},
				domain.Field{Key: "max_attempts", Value: config.MaxRetries + 1},
				domain.Field{Key: "backoff", Value: backoff.String()},
				domain.Field{Key: "error", Value: err.Error()})
		}

		// Wait with exponential backoff
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(backoff):
		}

		// Calculate next backoff (exponential with max limit)
		backoff = time.Duration(float64(backoff) * config.Multiplier)
		if backoff > config.MaxBackoff {
			backoff = config.MaxBackoff
		}
	}

	return fmt.Errorf("operation failed after %d attempts: %w", config.MaxRetries+1, lastErr)
}

// S3ErrorHandler provides enhanced error handling for S3 operations
type S3ErrorHandler struct {
	logger domain.Logger
}

// NewS3ErrorHandler creates a new error handler
func NewS3ErrorHandler(logger domain.Logger) *S3ErrorHandler {
	return &S3ErrorHandler{logger: logger}
}

// HandleError provides contextual error information
func (h *S3ErrorHandler) HandleError(err error, operation string, context map[string]interface{}) error {
	if err == nil {
		return nil
	}

	fields := []domain.Field{
		{Key: "operation", Value: operation},
	}
	for k, v := range context {
		fields = append(fields, domain.Field{Key: k, Value: v})
	}

	var apiErr smithy.APIError
	if errors.As(err, &apiErr) {
		fields = append(fields, domain.Field{Key: "aws_error_code", Value: apiErr.ErrorCode()})
		fields = append(fields, domain.Field{Key: "aws_error_message", Value: apiErr.ErrorMessage()})

		switch apiErr.ErrorCode() {
		case "NoSuchBucket":
			if h.logger != nil {
				h.logger.Error("Bucket does not exist", fields...)
			}
			return fmt.Errorf("bucket does not exist: %w", err)

		case "NoSuchKey", "NotFound":
			if h.logger != nil {
				h.logger.Error("Object does not exist", fields...)
			}
			return fmt.Errorf("object does not exist: %w", err)

		case "AccessDenied", "Forbidden":
			if h.logger != nil {
				h.logger.Error("Access denied", fields...)
			}
			return fmt.Errorf("access denied: %w", err)

		case "InvalidAccessKeyId", "SignatureDoesNotMatch":
			if h.logger != nil {
				h.logger.Error("Invalid credentials", fields...)
			}
			return fmt.Errorf("invalid S3 credentials: %w", err)

		case "RequestTimeout", "ServiceUnavailable":
			if h.logger != nil {
				h.logger.Warn("S3 service temporarily unavailable", fields...)
			}
			return fmt.Errorf("S3 service temporarily unavailable: %w", err)

		case "SlowDown", "RequestLimitExceeded":
			if h.logger != nil {
				h.logger.Warn("S3 rate limit exceeded", fields...)
			}
			return fmt.Errorf("S3 rate limit exceeded: %w", err)

		default:
			if h.logger != nil {
				h.logger.Error("S3 operation failed", fields...)
			}
			return fmt.Errorf("S3 operation failed: %w", err)
		}
	}

	// Generic error
	if h.logger != nil {
		h.logger.Error("S3 operation failed with unknown error", fields...)
	}
	return fmt.Errorf("S3 operation failed: %w", err)
}

// UploadProgress tracks upload progress
type UploadProgress struct {
	TotalBytes     int64
	UploadedBytes  int64
	StartTime      time.Time
	LastUpdateTime time.Time
	logger         domain.Logger
}

// NewUploadProgress creates a new upload progress tracker
func NewUploadProgress(totalBytes int64, logger domain.Logger) *UploadProgress {
	return &UploadProgress{
		TotalBytes:     totalBytes,
		UploadedBytes:  0,
		StartTime:      time.Now(),
		LastUpdateTime: time.Now(),
		logger:         logger,
	}
}

// Update updates the upload progress
func (p *UploadProgress) Update(bytesUploaded int64) {
	p.UploadedBytes += bytesUploaded
	p.LastUpdateTime = time.Now()

	// Log progress every 25%
	percentage := float64(p.UploadedBytes) / float64(p.TotalBytes) * 100
	if percentage > 0 && int(percentage)%25 == 0 {
		elapsed := time.Since(p.StartTime)
		speed := float64(p.UploadedBytes) / elapsed.Seconds() / 1024 / 1024 // MB/s

		if p.logger != nil {
			p.logger.Info("Upload progress",
				domain.Field{Key: "percentage", Value: fmt.Sprintf("%.1f%%", percentage)},
				domain.Field{Key: "uploaded", Value: FormatBytes(p.UploadedBytes)},
				domain.Field{Key: "total", Value: FormatBytes(p.TotalBytes)},
				domain.Field{Key: "speed", Value: fmt.Sprintf("%.2f MB/s", speed)},
				domain.Field{Key: "elapsed", Value: elapsed.String()})
		}
	}
}

// EstimatedTimeRemaining estimates time remaining for upload
func (p *UploadProgress) EstimatedTimeRemaining() time.Duration {
	if p.UploadedBytes == 0 {
		return 0
	}

	elapsed := time.Since(p.StartTime)
	bytesPerSecond := float64(p.UploadedBytes) / elapsed.Seconds()
	remainingBytes := p.TotalBytes - p.UploadedBytes

	if bytesPerSecond == 0 {
		return 0
	}

	secondsRemaining := float64(remainingBytes) / bytesPerSecond
	return time.Duration(secondsRemaining) * time.Second
}

// FormatBytes formats bytes into human-readable format
func FormatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}

	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}

	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// CalculatePartSize calculates optimal part size for multipart upload
func CalculatePartSize(fileSize int64, maxParts int) int64 {
	const minPartSize = 5 * 1024 * 1024   // 5 MB minimum
	const maxPartSize = 100 * 1024 * 1024 // 100 MB maximum

	if maxParts == 0 {
		maxParts = 10000 // S3 limit
	}

	partSize := fileSize / int64(maxParts)

	if partSize < minPartSize {
		partSize = minPartSize
	}

	if partSize > maxPartSize {
		partSize = maxPartSize
	}

	return partSize
}

// ValidateBucketName validates S3 bucket naming rules
func ValidateBucketName(bucketName string) error {
	if len(bucketName) < 3 || len(bucketName) > 63 {
		return fmt.Errorf("bucket name must be between 3 and 63 characters")
	}

	// Bucket names can contain only lowercase letters, numbers, dots, and hyphens
	for _, char := range bucketName {
		if !(char >= 'a' && char <= 'z') &&
			!(char >= '0' && char <= '9') &&
			char != '.' && char != '-' {
			return fmt.Errorf("bucket name can only contain lowercase letters, numbers, dots, and hyphens")
		}
	}

	// Must start and end with letter or number
	if bucketName[0] == '.' || bucketName[0] == '-' ||
		bucketName[len(bucketName)-1] == '.' || bucketName[len(bucketName)-1] == '-' {
		return fmt.Errorf("bucket name must start and end with a letter or number")
	}

	return nil
}

// CircuitBreaker implements circuit breaker pattern for S3 operations
type CircuitBreaker struct {
	maxFailures     int
	resetTimeout    time.Duration
	failureCount    int
	lastFailureTime time.Time
	state           string // "closed", "open", "half-open"
	logger          domain.Logger
}

// NewCircuitBreaker creates a new circuit breaker
func NewCircuitBreaker(maxFailures int, resetTimeout time.Duration, logger domain.Logger) *CircuitBreaker {
	return &CircuitBreaker{
		maxFailures:  maxFailures,
		resetTimeout: resetTimeout,
		state:        "closed",
		logger:       logger,
	}
}

// Execute executes an operation through the circuit breaker
func (cb *CircuitBreaker) Execute(operation func() error) error {
	// Check circuit state
	if cb.state == "open" {
		if time.Since(cb.lastFailureTime) > cb.resetTimeout {
			cb.state = "half-open"
			if cb.logger != nil {
				cb.logger.Info("Circuit breaker entering half-open state")
			}
		} else {
			return fmt.Errorf("circuit breaker is open")
		}
	}

	// Execute operation
	err := operation()

	if err != nil {
		cb.failureCount++
		cb.lastFailureTime = time.Now()

		if cb.failureCount >= cb.maxFailures {
			cb.state = "open"
			if cb.logger != nil {
				cb.logger.Error("Circuit breaker opened after max failures",
					domain.Field{Key: "failure_count", Value: cb.failureCount},
					domain.Field{Key: "max_failures", Value: cb.maxFailures})
			}
		}

		return err
	}

	// Success - reset circuit breaker
	if cb.state == "half-open" {
		cb.state = "closed"
		cb.failureCount = 0
		if cb.logger != nil {
			cb.logger.Info("Circuit breaker closed after successful operation")
		}
	}

	return nil
}

// GetState returns the current circuit breaker state
func (cb *CircuitBreaker) GetState() string {
	return cb.state
}

// Reset resets the circuit breaker
func (cb *CircuitBreaker) Reset() {
	cb.state = "closed"
	cb.failureCount = 0
}

// CalculateExponentialBackoff calculates exponential backoff duration
func CalculateExponentialBackoff(attempt int, baseDelay time.Duration, maxDelay time.Duration) time.Duration {
	backoff := time.Duration(math.Pow(2, float64(attempt))) * baseDelay
	if backoff > maxDelay {
		backoff = maxDelay
	}
	return backoff
}
