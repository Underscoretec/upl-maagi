package migration

import (
	"fmt"
	"time"
)

// Config represents migration configuration
type Config struct {
	// Source configuration
	SourceType      string // "local", "s3", "minio"
	SourcePath      string
	SourceBucket    string
	SourceEndpoint  string
	SourceAccessKey string
	SourceSecretKey string

	// Destination configuration
	DestType      string // "s3", "minio"
	DestBucket    string
	DestEndpoint  string
	DestAccessKey string
	DestSecretKey string
	DestRegion    string
	DestUseSSL    bool

	// Migration settings
	WorkerCount        int           // Number of parallel workers
	BatchSize          int           // Files per batch
	VerifyChecksums    bool          // Verify integrity with checksums
	DeleteAfterMigrate bool          // Delete source files after successful migration
	DryRun             bool          // Simulate without actually migrating
	ResumeFromFile     string        // Resume from previous migration state
	StateFile          string        // File to save migration state
	Timeout            time.Duration // Timeout per file upload

	// Filtering
	FilePatterns    []string // File patterns to include (e.g., "*.pdf", "*.jpg")
	ExcludePatterns []string // Patterns to exclude
	TenantID        string   // Migrate only specific tenant
	Category        string   // Migrate only specific category
	AfterDate       *time.Time
	BeforeDate      *time.Time
}

// DefaultConfig returns default migration configuration
func DefaultConfig() Config {
	return Config{
		WorkerCount:     5,
		BatchSize:       100,
		VerifyChecksums: true,
		DryRun:          false,
		StateFile:       "./migration-state.json",
		Timeout:         5 * time.Minute,
	}
}

// Validate validates the migration configuration
func (c *Config) Validate() error {
	if c.SourceType == "" {
		return fmt.Errorf("source type is required")
	}

	if c.DestType == "" {
		return fmt.Errorf("destination type is required")
	}

	if c.WorkerCount < 1 {
		return fmt.Errorf("worker count must be at least 1")
	}

	if c.WorkerCount > 100 {
		return fmt.Errorf("worker count cannot exceed 100")
	}

	if c.BatchSize < 1 {
		return fmt.Errorf("batch size must be at least 1")
	}

	// Validate source configuration
	switch c.SourceType {
	case "local":
		if c.SourcePath == "" {
			return fmt.Errorf("source path is required for local source")
		}
	case "s3", "minio":
		if c.SourceBucket == "" {
			return fmt.Errorf("source bucket is required for S3/MinIO source")
		}
		if c.SourceAccessKey == "" || c.SourceSecretKey == "" {
			return fmt.Errorf("source credentials are required for S3/MinIO source")
		}
	default:
		return fmt.Errorf("invalid source type: %s", c.SourceType)
	}

	// Validate destination configuration
	switch c.DestType {
	case "s3", "minio":
		if c.DestBucket == "" {
			return fmt.Errorf("destination bucket is required")
		}
		if c.DestAccessKey == "" || c.DestSecretKey == "" {
			return fmt.Errorf("destination credentials are required")
		}
		// For non-AWS S3 (Garage, MinIO), endpoint is required
		if c.DestType == "minio" || (c.DestType == "s3" && c.DestRegion != "us-east-1" && c.DestRegion != "us-west-2") {
			if c.DestEndpoint == "" {
				return fmt.Errorf("destination endpoint is required for MinIO/Garage (use -dest-endpoint)")
			}
		}
	default:
		return fmt.Errorf("invalid destination type: %s", c.DestType)
	}

	return nil
}

// Summary returns a human-readable summary of the configuration
func (c *Config) Summary() string {
	summary := fmt.Sprintf(`Migration Configuration:
  Source: %s
  Destination: %s
  Workers: %d
  Batch Size: %d
  Verify Checksums: %t
  Delete After Migrate: %t
  Dry Run: %t
`, c.SourceType, c.DestType, c.WorkerCount, c.BatchSize,
		c.VerifyChecksums, c.DeleteAfterMigrate, c.DryRun)

	if c.TenantID != "" {
		summary += fmt.Sprintf("  Tenant Filter: %s\n", c.TenantID)
	}

	if c.Category != "" {
		summary += fmt.Sprintf("  Category Filter: %s\n", c.Category)
	}

	if len(c.FilePatterns) > 0 {
		summary += fmt.Sprintf("  File Patterns: %v\n", c.FilePatterns)
	}

	return summary
}
