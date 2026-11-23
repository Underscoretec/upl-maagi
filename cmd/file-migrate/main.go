package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"maagi/internal/modules/files/infrastructure/migration"
	"maagi/internal/shared/infrastructure/logger"
)

// ConsoleProgressWriter writes progress to console
type ConsoleProgressWriter struct {
	verbose bool
}

func (w *ConsoleProgressWriter) WriteProgress(state *migration.MigrationState) {
	if w.verbose {
		fmt.Println("\n" + state.Summary())
	} else {
		fmt.Printf("\rProgress: %.1f%% (%d/%d files) | Success: %d | Failed: %d | Speed: %.2f MB/s",
			state.GetProgress(),
			state.ProcessedFiles,
			state.TotalFiles,
			state.SuccessFiles,
			state.FailedFiles,
			calculateSpeed(state))
	}
}

func (w *ConsoleProgressWriter) WriteFileProgress(file *migration.FileInfo, status string) {
	if w.verbose {
		fmt.Printf("[%s] %s -> %s\n", status, file.SourcePath, file.DestPath)
	}
}

func calculateSpeed(state *migration.MigrationState) float64 {
	duration := state.GetDuration().Seconds()
	if duration == 0 {
		return 0
	}
	return float64(state.ProcessedBytes) / 1024 / 1024 / duration
}

func main() {
	// Command line flags
	var (
		sourceType      = flag.String("source-type", "local", "Source storage type (local, s3, minio)")
		sourcePath      = flag.String("source-path", "", "Source path (for local) or bucket (for s3/minio)")
		sourceEndpoint  = flag.String("source-endpoint", "", "Source S3 endpoint (for s3/minio)")
		sourceAccessKey = flag.String("source-access-key", "", "Source access key (for s3/minio)")
		sourceSecretKey = flag.String("source-secret-key", "", "Source secret key (for s3/minio)")

		destType      = flag.String("dest-type", "s3", "Destination storage type (s3, minio)")
		destBucket    = flag.String("dest-bucket", "", "Destination bucket")
		destEndpoint  = flag.String("dest-endpoint", "", "Destination S3 endpoint")
		destAccessKey = flag.String("dest-access-key", "", "Destination access key")
		destSecretKey = flag.String("dest-secret-key", "", "Destination secret key")
		destRegion    = flag.String("dest-region", "garage", "Destination region")
		destUseSSL    = flag.Bool("dest-use-ssl", false, "Use SSL for destination")

		workers         = flag.Int("workers", 5, "Number of parallel workers")
		batchSize       = flag.Int("batch-size", 100, "Batch size for processing")
		verifyChecksums = flag.Bool("verify-checksums", true, "Verify file integrity with checksums")
		deleteAfter     = flag.Bool("delete-after", false, "Delete source files after successful migration")
		dryRun          = flag.Bool("dry-run", false, "Perform a dry run without actually migrating")
		resume          = flag.String("resume", "", "Resume from previous migration state file")
		stateFile       = flag.String("state-file", "./migration-state.json", "File to save migration state")
		timeout         = flag.Duration("timeout", 5*time.Minute, "Timeout per file upload")

		tenantID     = flag.String("tenant", "", "Filter by tenant ID")
		category     = flag.String("category", "", "Filter by category")
		filePatterns = flag.String("patterns", "", "File patterns to include (comma-separated, e.g., '*.pdf,*.jpg')")
		verbose      = flag.Bool("verbose", false, "Verbose output")
	)

	flag.Parse()

	// Validate required flags
	if *sourceType == "local" && *sourcePath == "" {
		fmt.Println("Error: -source-path is required for local source")
		flag.Usage()
		os.Exit(1)
	}

	if (*destType == "s3" || *destType == "minio") && (*destBucket == "" || *destAccessKey == "" || *destSecretKey == "") {
		fmt.Println("Error: -dest-bucket, -dest-access-key, and -dest-secret-key are required for S3/MinIO destination")
		flag.Usage()
		os.Exit(1)
	}

	// Create configuration
	config := migration.DefaultConfig()
	config.SourceType = *sourceType
	config.SourcePath = *sourcePath
	config.SourceEndpoint = *sourceEndpoint
	config.SourceAccessKey = *sourceAccessKey
	config.SourceSecretKey = *sourceSecretKey

	config.DestType = *destType
	config.DestBucket = *destBucket
	config.DestEndpoint = *destEndpoint
	config.DestAccessKey = *destAccessKey
	config.DestSecretKey = *destSecretKey
	config.DestRegion = *destRegion
	config.DestUseSSL = *destUseSSL

	config.WorkerCount = *workers
	config.BatchSize = *batchSize
	config.VerifyChecksums = *verifyChecksums
	config.DeleteAfterMigrate = *deleteAfter
	config.DryRun = *dryRun
	config.ResumeFromFile = *resume
	config.StateFile = *stateFile
	config.Timeout = *timeout

	config.TenantID = *tenantID
	config.Category = *category
	if *filePatterns != "" {
		config.FilePatterns = strings.Split(*filePatterns, ",")
	}

	// Allow environment variables to override flags
	if val := os.Getenv("S3_ACCESS_KEY_ID"); val != "" && *destAccessKey == "" {
		config.DestAccessKey = val
	}
	if val := os.Getenv("S3_SECRET_ACCESS_KEY"); val != "" && *destSecretKey == "" {
		config.DestSecretKey = val
	}
	if val := os.Getenv("S3_ENDPOINT"); val != "" && *destEndpoint == "" {
		config.DestEndpoint = val
	}
	if val := os.Getenv("S3_REGION"); val != "" && *destRegion == "garage" {
		config.DestRegion = val
	}

	// Create logger
	log := logger.NewDefaultDomainLogger()

	// Print configuration summary
	fmt.Println("=== File Migration Tool ===")
	fmt.Println(config.Summary())
	fmt.Println()

	if *dryRun {
		fmt.Println("⚠️  DRY RUN MODE - No files will be migrated")
		fmt.Println()
	}

	// Create migrator
	migrator, err := migration.NewMigrator(config, log)
	if err != nil {
		fmt.Printf("Error: Failed to create migrator: %v\n", err)
		os.Exit(1)
	}

	// Set progress writer
	progressWriter := &ConsoleProgressWriter{verbose: *verbose}
	migrator.SetProgressWriter(progressWriter)

	// Handle interruption gracefully
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		fmt.Println("\n\nReceived interrupt signal. Saving state and shutting down...")
		cancel()
	}()

	// Start migration
	fmt.Println("Starting migration...")
	fmt.Println()

	startTime := time.Now()

	if err := migrator.Migrate(ctx); err != nil {
		fmt.Printf("\n\n❌ Migration failed: %v\n", err)
		fmt.Printf("State saved to: %s\n", config.StateFile)
		fmt.Printf("Resume with: -resume %s\n", config.StateFile)
		os.Exit(1)
	}

	duration := time.Since(startTime)

	fmt.Println("\n\n✅ Migration completed successfully!")
	fmt.Printf("Total duration: %s\n", duration.Round(time.Second))
	fmt.Printf("State file: %s\n", config.StateFile)
}
