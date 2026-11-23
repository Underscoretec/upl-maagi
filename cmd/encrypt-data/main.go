package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	ownerEncryption "maagi/internal/modules/owner/infrastructure/encryption"
	"maagi/internal/shared/infrastructure/encryption"
	"maagi/internal/shared/infrastructure/logger"
)

func main() {
	// Command line flags
	var (
		databaseURL = flag.String("database-url", "", "PostgreSQL connection string")
		batchSize   = flag.Int("batch-size", 1000, "Number of records to process per batch")
		dryRun      = flag.Bool("dry-run", false, "Show what would be done without making changes")
		verify      = flag.Bool("verify", false, "Only verify encryption status without migrating")
		verbose     = flag.Bool("verbose", false, "Verbose output")
		table       = flag.String("table", "all", "Table to migrate (all, financial_accounts, owners)")
	)

	flag.Parse()

	// Get database URL from environment if not provided
	dbURL := *databaseURL
	if dbURL == "" {
		dbURL = os.Getenv("DATABASE_URL")
	}
	if dbURL == "" {
		fmt.Println("Error: -database-url is required or set DATABASE_URL environment variable")
		flag.Usage()
		os.Exit(1)
	}

	// Create logger
	domainLogger := logger.NewDefaultDomainLogger()

	fmt.Println("=== Sensitive Data Encryption Migration Tool ===")
	fmt.Println()
	fmt.Printf("Mode: %s\n", getModeString(*dryRun, *verify))
	fmt.Printf("Batch size: %d\n", *batchSize)
	fmt.Printf("Target table(s): %s\n", *table)
	fmt.Println()

	if *dryRun {
		fmt.Println("⚠️  DRY RUN MODE - No changes will be made")
		fmt.Println()
	}

	// Connect to database
	fmt.Println("Connecting to database...")
	pool, err := connectToDatabase(dbURL)
	if err != nil {
		fmt.Printf("Error: Failed to connect to database: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()
	fmt.Println("✅ Connected to database")
	if *verbose {
		fmt.Printf("Pool max connections: %d\n", pool.Config().MaxConns)
	}
	fmt.Println()

	// Initialize encryption key provider
	fmt.Println("Initializing encryption key provider...")
	keyProvider, err := encryption.NewLocalKeyProvider(nil)
	if err != nil {
		fmt.Printf("Error: Failed to initialize key provider: %v\n", err)
		fmt.Println("Hint: Set ENCRYPTION_MASTER_KEY environment variable (base64-encoded 32-byte key)")
		os.Exit(1)
	}
	fmt.Println("✅ Key provider initialized")
	fmt.Println()

	// Create field encryptor
	fieldEncryptor := encryption.NewFieldEncryptor(keyProvider)

	// Create migration service
	migrationService := ownerEncryption.NewDataMigrationService(pool, fieldEncryptor, domainLogger)
	migrationService.SetBatchSize(*batchSize)

	// Handle interruption gracefully
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		fmt.Println("\n\nReceived interrupt signal. Stopping gracefully...")
		cancel()
	}()

	// Verify only mode
	if *verify {
		fmt.Println("Verifying encryption status...")
		report, err := migrationService.VerifyMigration(ctx)
		if err != nil {
			fmt.Printf("Error: Verification failed: %v\n", err)
			os.Exit(1)
		}
		printVerificationReport(report)
		return
	}

	// Dry run - just show counts
	if *dryRun {
		fmt.Println("Analyzing records...")
		report, err := migrationService.VerifyMigration(ctx)
		if err != nil {
			fmt.Printf("Error: Analysis failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println()
		fmt.Println("Records that would be encrypted:")
		for _, table := range report.Tables {
			fmt.Printf("  - %s: %d plaintext records\n", table.TableName, table.PlaintextRecords)
		}
		fmt.Println()
		fmt.Println("Run without -dry-run to perform the migration.")
		return
	}

	// Start migration
	fmt.Println("Starting encryption migration...")
	fmt.Println()
	startTime := time.Now()

	var migrationErr error
	switch *table {
	case "financial_accounts":
		stats, err := migrationService.MigrateOwnerFinancialAccounts(ctx)
		migrationErr = err
		if stats != nil {
			printMigrationStats("Owner Financial Accounts", stats)
		}
	case "owners":
		stats, err := migrationService.MigrateOwnerIdentity(ctx)
		migrationErr = err
		if stats != nil {
			printMigrationStats("Owners", stats)
		}
	case "all":
		report, err := migrationService.RunFullMigration(ctx)
		migrationErr = err
		if report != nil {
			printFullMigrationReport(report)
		}
	default:
		fmt.Printf("Error: Unknown table: %s\n", *table)
		os.Exit(1)
	}

	duration := time.Since(startTime)

	if migrationErr != nil {
		fmt.Printf("\n❌ Migration failed: %v\n", migrationErr)
		os.Exit(1)
	}

	fmt.Println()
	fmt.Println("✅ Migration completed successfully!")
	fmt.Printf("Total duration: %s\n", duration.Round(time.Second))

	// Final verification
	fmt.Println()
	fmt.Println("Running final verification...")
	report, err := migrationService.VerifyMigration(ctx)
	if err != nil {
		fmt.Printf("Warning: Verification failed: %v\n", err)
	} else {
		printVerificationReport(report)
	}
}

func connectToDatabase(dbURL string) (*pgxpool.Pool, error) {
	return pgxpool.New(context.Background(), dbURL)
}

func getModeString(dryRun, verify bool) string {
	if verify {
		return "VERIFY ONLY"
	}
	if dryRun {
		return "DRY RUN"
	}
	return "MIGRATION"
}

func printMigrationStats(tableName string, stats *ownerEncryption.MigrationStats) {
	fmt.Printf("\n--- %s Migration Stats ---\n", tableName)
	fmt.Printf("Total records: %d\n", stats.TotalRecords)
	fmt.Printf("Processed: %d\n", stats.ProcessedRecords)
	fmt.Printf("Successful: %d\n", stats.SuccessfulRecords)
	fmt.Printf("Failed: %d\n", stats.FailedRecords)
	fmt.Printf("Duration: %s\n", stats.EndTime.Sub(stats.StartTime).Round(time.Second))

	if len(stats.Errors) > 0 {
		fmt.Println("\nErrors:")
		for _, err := range stats.Errors {
			fmt.Printf("  - [%s] %s: %s\n", err.TableName, err.RecordID, err.Error)
		}
	}
}

func printFullMigrationReport(report *ownerEncryption.FullMigrationReport) {
	fmt.Println("\n=== Full Migration Report ===")
	fmt.Printf("Duration: %s\n", report.EndTime.Sub(report.StartTime).Round(time.Second))
	fmt.Printf("Success: %v\n", report.Success)

	if report.FinancialAccountStats != nil {
		printMigrationStats("Financial Accounts", report.FinancialAccountStats)
	}
	if report.OwnerIdentityStats != nil {
		printMigrationStats("Owner Identity", report.OwnerIdentityStats)
	}

	if report.Verification != nil {
		fmt.Println("\n--- Verification ---")
		printVerificationReport(report.Verification)
	}

	if report.Error != "" {
		fmt.Printf("\nError: %s\n", report.Error)
	}
}

func printVerificationReport(report *ownerEncryption.VerificationReport) {
	fmt.Println("\n=== Encryption Verification Report ===")
	fmt.Printf("Timestamp: %s\n", report.Timestamp.Format(time.RFC3339))
	fmt.Printf("All tables fully encrypted: %v\n", report.AllTablesEncrypted)
	fmt.Println()

	for _, table := range report.Tables {
		status := "✅"
		if !table.FullyEncrypted {
			status = "⚠️"
		}
		fmt.Printf("%s %s:\n", status, table.TableName)
		fmt.Printf("   Total: %d | Encrypted: %d | Plaintext: %d\n",
			table.TotalRecords, table.EncryptedRecords, table.PlaintextRecords)
	}
}
