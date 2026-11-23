package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"maagi/internal/shared/infrastructure/encryption"
)

func main() {
	// Command line flags
	var (
		action         = flag.String("action", "status", "Action to perform: status, rotate, generate-key, validate, history")
		scheduleAt     = flag.String("schedule", "", "Schedule rotation for a specific time (RFC3339 format)")
		outputFormat   = flag.String("output", "text", "Output format: text, json")
		rotationDays   = flag.Int("rotation-days", 90, "Key rotation interval in days")
		warningDays    = flag.Int("warning-days", 7, "Warning threshold in days before rotation")
		verbose        = flag.Bool("verbose", false, "Verbose output")
	)

	flag.Parse()

	fmt.Println("=== MAAGI Key Rotation Management Tool ===")
	fmt.Println()

	// Initialize key provider
	keyProvider, err := encryption.NewLocalKeyProvider(nil)
	if err != nil {
		fmt.Printf("Error: Failed to initialize key provider: %v\n", err)
		fmt.Println("Hint: Set ENCRYPTION_MASTER_KEY environment variable (base64-encoded 32-byte key)")
		os.Exit(1)
	}

	// Initialize rotation service
	config := encryption.DefaultKeyRotationConfig()
	config.RotationInterval = time.Duration(*rotationDays) * 24 * time.Hour
	config.WarningThreshold = time.Duration(*warningDays) * 24 * time.Hour

	logger := &cliLogger{verbose: *verbose}
	rotationService := encryption.NewKeyRotationService(keyProvider, config, logger)

	// Handle context and signals
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		fmt.Println("\nReceived interrupt signal. Stopping...")
		cancel()
	}()

	// Execute action
	switch *action {
	case "status":
		showStatus(ctx, rotationService, keyProvider, *outputFormat)

	case "rotate":
		performRotation(ctx, rotationService, *outputFormat)

	case "generate-key":
		generateNewKey()

	case "validate":
		validateKeyIntegrity(ctx, rotationService)

	case "history":
		showKeyHistory(ctx, rotationService, *outputFormat)

	case "schedule":
		if *scheduleAt == "" {
			fmt.Println("Error: -schedule flag is required for schedule action")
			fmt.Println("Example: -action schedule -schedule 2025-01-01T00:00:00Z")
			os.Exit(1)
		}
		scheduleRotation(ctx, rotationService, *scheduleAt)

	default:
		fmt.Printf("Unknown action: %s\n", *action)
		fmt.Println("Available actions: status, rotate, generate-key, validate, history, schedule")
		os.Exit(1)
	}
}

func showStatus(ctx context.Context, service *encryption.KeyRotationService, keyProvider encryption.KeyProvider, format string) {
	status, err := service.GetStatus(ctx)
	if err != nil {
		fmt.Printf("Error getting status: %v\n", err)
		os.Exit(1)
	}

	if format == "json" {
		output, _ := json.MarshalIndent(status, "", "  ")
		fmt.Println(string(output))
		return
	}

	fmt.Println("=== Key Rotation Status ===")
	fmt.Println()
	fmt.Printf("Current Key Version:     %d\n", status.CurrentKeyVersion)
	fmt.Printf("Key Created At:          %s\n", status.KeyCreatedAt.Format(time.RFC3339))
	fmt.Printf("Next Rotation Due:       %s\n", status.NextRotationDue.Format(time.RFC3339))
	fmt.Printf("Days Until Rotation:     %d\n", status.DaysUntilRotation)

	if status.RotationWarning {
		fmt.Println()
		fmt.Println("WARNING: Key rotation is approaching!")
		fmt.Printf("         Consider rotating the key within %d days\n", status.DaysUntilRotation)
	}

	if !status.LastRotationAt.IsZero() {
		fmt.Printf("\nLast Rotation:           %s\n", status.LastRotationAt.Format(time.RFC3339))
	}

	fmt.Printf("\nRecords Needing Update:  %d\n", status.RecordsNeedingUpdate)

	if status.ReEncryptionInProgress {
		fmt.Println("\nRe-encryption in progress...")
		progress := service.GetReEncryptionProgress()
		if progress != nil {
			fmt.Printf("  Phase: %s\n", progress.CurrentPhase)
			fmt.Printf("  Processed: %d\n", progress.ProcessedRecords)
			fmt.Printf("  Failed: %d\n", progress.FailedRecords)
		}
	}

	// Show key metadata
	meta, err := keyProvider.GetKeyMetadata(status.CurrentKeyVersion)
	if err == nil {
		fmt.Println("\n=== Current Key Metadata ===")
		fmt.Printf("Algorithm:    %s\n", meta.Algorithm)
		fmt.Printf("Status:       %s\n", meta.Status)
		fmt.Printf("Usage Count:  %d\n", meta.UsageCount)
	}
}

func performRotation(ctx context.Context, service *encryption.KeyRotationService, format string) {
	fmt.Println("Performing key rotation...")
	fmt.Println()

	newVersion, err := service.RotateKey(ctx)
	if err != nil {
		fmt.Printf("Error during rotation: %v\n", err)
		os.Exit(1)
	}

	result := map[string]interface{}{
		"success":     true,
		"new_version": newVersion,
		"timestamp":   time.Now().Format(time.RFC3339),
	}

	if format == "json" {
		output, _ := json.MarshalIndent(result, "", "  ")
		fmt.Println(string(output))
		return
	}

	fmt.Println("Key rotation completed successfully!")
	fmt.Printf("New key version: %d\n", newVersion)
	fmt.Printf("Timestamp: %s\n", time.Now().Format(time.RFC3339))
	fmt.Println()
	fmt.Println("IMPORTANT: Store the new key securely and update your production configuration.")
	fmt.Println("           The old key will remain available for decrypting existing data.")
}

func generateNewKey() {
	fmt.Println("Generating new encryption key...")
	fmt.Println()

	// Generate 32 bytes for AES-256
	key := make([]byte, 32)
	if _, err := cryptoRandRead(key); err != nil {
		fmt.Printf("Error generating key: %v\n", err)
		os.Exit(1)
	}

	keyB64 := base64.StdEncoding.EncodeToString(key)

	fmt.Println("=== New Encryption Key Generated ===")
	fmt.Println()
	fmt.Printf("Base64 Encoded Key: %s\n", keyB64)
	fmt.Println()
	fmt.Println("SECURITY WARNING:")
	fmt.Println("  - Store this key securely (e.g., in a secrets manager)")
	fmt.Println("  - Never commit this key to version control")
	fmt.Println("  - Set as ENCRYPTION_MASTER_KEY environment variable")
	fmt.Println()
	fmt.Println("Example usage:")
	fmt.Printf("  export ENCRYPTION_MASTER_KEY='%s'\n", keyB64)
}

func validateKeyIntegrity(ctx context.Context, service *encryption.KeyRotationService) {
	fmt.Println("Validating key integrity...")
	fmt.Println()

	if err := service.ValidateKeyIntegrity(ctx); err != nil {
		fmt.Printf("Key validation FAILED: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Key validation PASSED!")
	fmt.Println("  - Active key is available")
	fmt.Println("  - Key length is correct (256 bits)")
	fmt.Println("  - Key metadata is valid")
}

func showKeyHistory(ctx context.Context, service *encryption.KeyRotationService, format string) {
	history, err := service.GetKeyRotationHistory(ctx)
	if err != nil {
		fmt.Printf("Error getting key history: %v\n", err)
		os.Exit(1)
	}

	if format == "json" {
		output, _ := json.MarshalIndent(history, "", "  ")
		fmt.Println(string(output))
		return
	}

	fmt.Println("=== Key Rotation History ===")
	fmt.Println()

	if len(history) == 0 {
		fmt.Println("No key history available")
		return
	}

	fmt.Printf("%-10s %-20s %-15s %-12s\n", "Version", "Created At", "Status", "Usage Count")
	fmt.Println("--------------------------------------------------------------")

	for _, meta := range history {
		fmt.Printf("%-10d %-20s %-15s %-12d\n",
			meta.Version,
			meta.CreatedAt.Format("2006-01-02 15:04:05"),
			meta.Status,
			meta.UsageCount)
	}
}

func scheduleRotation(ctx context.Context, service *encryption.KeyRotationService, scheduleAt string) {
	at, err := time.Parse(time.RFC3339, scheduleAt)
	if err != nil {
		fmt.Printf("Invalid schedule time format: %v\n", err)
		fmt.Println("Expected format: RFC3339 (e.g., 2025-01-01T00:00:00Z)")
		os.Exit(1)
	}

	if err := service.ScheduleRotation(ctx, at); err != nil {
		fmt.Printf("Failed to schedule rotation: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Key rotation scheduled for: %s\n", at.Format(time.RFC3339))
	fmt.Printf("Time until rotation: %s\n", time.Until(at).Round(time.Minute))
	fmt.Println()
	fmt.Println("Note: Keep this process running for the scheduled rotation to occur.")
	fmt.Println("      For production, use a cron job or scheduled task instead.")

	// Wait for context cancellation
	<-ctx.Done()
}

// cryptoRandRead is a wrapper for crypto/rand.Read
var cryptoRandRead = rand.Read

// cliLogger implements the encryption.Logger interface for CLI output
type cliLogger struct {
	verbose bool
}

func (l *cliLogger) Debug(msg string, fields ...encryption.LogField) {
	if l.verbose {
		fmt.Printf("[DEBUG] %s %v\n", msg, formatFields(fields))
	}
}

func (l *cliLogger) Info(msg string, fields ...encryption.LogField) {
	fmt.Printf("[INFO] %s %v\n", msg, formatFields(fields))
}

func (l *cliLogger) Warn(msg string, fields ...encryption.LogField) {
	fmt.Printf("[WARN] %s %v\n", msg, formatFields(fields))
}

func (l *cliLogger) Error(msg string, fields ...encryption.LogField) {
	fmt.Printf("[ERROR] %s %v\n", msg, formatFields(fields))
}

func formatFields(fields []encryption.LogField) string {
	if len(fields) == 0 {
		return ""
	}
	result := "{"
	for i, f := range fields {
		if i > 0 {
			result += ", "
		}
		result += fmt.Sprintf("%s=%v", f.Key, f.Value)
	}
	result += "}"
	return result
}
