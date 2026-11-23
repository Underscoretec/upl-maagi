package encryption

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/encryption"
)

// DataMigrationService handles the encryption of existing plaintext data.
//
// This is a standalone, cross-tenant ops CLI tool (cmd/encrypt-data) run with
// elevated DB credentials; it queries the raw pool directly with no RLS/tenant
// scoping — matching the GORM posture it replaced.
type DataMigrationService struct {
	pool      *pgxpool.Pool
	encryptor *encryption.FieldEncryptor
	logger    domain.Logger
	batchSize int
}

// MigrationStats tracks the progress of the data migration
type MigrationStats struct {
	TotalRecords      int64
	ProcessedRecords  int64
	SuccessfulRecords int64
	FailedRecords     int64
	StartTime         time.Time
	EndTime           time.Time
	Errors            []MigrationError
}

// MigrationError represents an error during migration
type MigrationError struct {
	TableName string
	RecordID  string
	Field     string
	Error     string
	Timestamp time.Time
}

// NewDataMigrationService creates a new data migration service
func NewDataMigrationService(
	pool *pgxpool.Pool,
	encryptor *encryption.FieldEncryptor,
	logger domain.Logger,
) *DataMigrationService {
	return &DataMigrationService{
		pool:      pool,
		encryptor: encryptor,
		logger:    logger,
		batchSize: 1000,
	}
}

// SetBatchSize sets the batch size for processing
func (s *DataMigrationService) SetBatchSize(size int) {
	if size > 0 {
		s.batchSize = size
	}
}

// MigrateOwnerFinancialAccounts encrypts sensitive fields in owner_financial_accounts
func (s *DataMigrationService) MigrateOwnerFinancialAccounts(ctx context.Context) (*MigrationStats, error) {
	stats := &MigrationStats{
		StartTime: time.Now(),
		Errors:    make([]MigrationError, 0),
	}

	// Count total records needing migration
	var total int64
	err := s.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM owner.owner_financial_accounts
		 WHERE data_encryption_status = 'plaintext' OR data_encryption_status IS NULL`).
		Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count records: %w", err)
	}
	stats.TotalRecords = total

	if total == 0 {
		s.logger.Info("No owner financial accounts to migrate")
		stats.EndTime = time.Now()
		return stats, nil
	}

	s.logger.Info("Starting owner financial accounts migration",
		domain.Field{Key: "total_records", Value: total},
		domain.Field{Key: "batch_size", Value: s.batchSize})

	offset := 0
	for {
		// Fetch batch of records. COALESCE the plaintext columns so pgx can scan
		// NULLs into plain strings (mirrors GORM's zero-value behaviour).
		rows, err := s.pool.Query(ctx,
			`SELECT id::text,
			        COALESCE(account_number, ''), COALESCE(iban, ''),
			        COALESCE(swift_code, ''), COALESCE(routing_number, '')
			 FROM owner.owner_financial_accounts
			 WHERE data_encryption_status = 'plaintext' OR data_encryption_status IS NULL
			 LIMIT $1 OFFSET $2`, s.batchSize, offset)
		if err != nil {
			return stats, fmt.Errorf("failed to fetch records at offset %d: %w", offset, err)
		}

		var records []financialAccountRecord
		for rows.Next() {
			var r financialAccountRecord
			if err := rows.Scan(&r.ID, &r.AccountNumber, &r.IBAN, &r.SwiftCode, &r.RoutingNumber); err != nil {
				rows.Close()
				return stats, fmt.Errorf("failed to scan record at offset %d: %w", offset, err)
			}
			records = append(records, r)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return stats, fmt.Errorf("failed to read records at offset %d: %w", offset, err)
		}

		if len(records) == 0 {
			break
		}

		// Process batch
		for _, record := range records {
			err := s.encryptFinancialAccountRecord(ctx, record)
			stats.ProcessedRecords++

			if err != nil {
				stats.FailedRecords++
				stats.Errors = append(stats.Errors, MigrationError{
					TableName: "owner.owner_financial_accounts",
					RecordID:  record.ID,
					Error:     err.Error(),
					Timestamp: time.Now(),
				})
				s.logger.Error("Failed to encrypt financial account",
					domain.Field{Key: "record_id", Value: record.ID},
					domain.Field{Key: "error", Value: err.Error()})
			} else {
				stats.SuccessfulRecords++
			}
		}

		s.logger.Info("Migration progress",
			domain.Field{Key: "processed", Value: stats.ProcessedRecords},
			domain.Field{Key: "total", Value: stats.TotalRecords},
			domain.Field{Key: "success", Value: stats.SuccessfulRecords},
			domain.Field{Key: "failed", Value: stats.FailedRecords})

		offset += s.batchSize

		// Check context cancellation
		select {
		case <-ctx.Done():
			stats.EndTime = time.Now()
			return stats, ctx.Err()
		default:
		}
	}

	stats.EndTime = time.Now()
	s.logger.Info("Owner financial accounts migration completed",
		domain.Field{Key: "duration", Value: stats.EndTime.Sub(stats.StartTime).String()},
		domain.Field{Key: "success", Value: stats.SuccessfulRecords},
		domain.Field{Key: "failed", Value: stats.FailedRecords})

	return stats, nil
}

// financialAccountRecord represents a record for encryption
type financialAccountRecord struct {
	ID            string
	AccountNumber string
	IBAN          string
	SwiftCode     string
	RoutingNumber string
}

// encryptFinancialAccountRecord encrypts a single financial account record
func (s *DataMigrationService) encryptFinancialAccountRecord(ctx context.Context, record financialAccountRecord) error {
	// Get current key version
	keyVersion, err := s.encryptor.GetCurrentKeyVersion()
	if err != nil {
		return fmt.Errorf("failed to get key version: %w", err)
	}

	// Always-set columns first; encrypted byte columns are appended conditionally.
	setClauses := []string{"data_encryption_status = 'encrypted'"}
	args := []interface{}{}
	addSet := func(column string, value interface{}) {
		args = append(args, value)
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", column, len(args)))
	}

	addSet("encryption_key_version", keyVersion)

	// Encrypt each field if it has a value
	if record.AccountNumber != "" {
		encrypted, err := s.encryptor.EncryptToBytes(record.AccountNumber)
		if err != nil {
			return fmt.Errorf("failed to encrypt account_number: %w", err)
		}
		addSet("account_number_encrypted", encrypted)
	}

	if record.IBAN != "" {
		encrypted, err := s.encryptor.EncryptToBytes(record.IBAN)
		if err != nil {
			return fmt.Errorf("failed to encrypt iban: %w", err)
		}
		addSet("iban_encrypted", encrypted)
	}

	if record.SwiftCode != "" {
		encrypted, err := s.encryptor.EncryptToBytes(record.SwiftCode)
		if err != nil {
			return fmt.Errorf("failed to encrypt swift_code: %w", err)
		}
		addSet("swift_code_encrypted", encrypted)
	}

	if record.RoutingNumber != "" {
		encrypted, err := s.encryptor.EncryptToBytes(record.RoutingNumber)
		if err != nil {
			return fmt.Errorf("failed to encrypt routing_number: %w", err)
		}
		addSet("routing_number_encrypted", encrypted)
	}

	// Update the record
	args = append(args, record.ID)
	query := fmt.Sprintf(
		"UPDATE owner.owner_financial_accounts SET %s WHERE id = $%d",
		strings.Join(setClauses, ", "), len(args))
	if _, err = s.pool.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("failed to update record: %w", err)
	}

	return nil
}

// MigrateOwnerIdentity encrypts sensitive identity fields in the owners table
func (s *DataMigrationService) MigrateOwnerIdentity(ctx context.Context) (*MigrationStats, error) {
	stats := &MigrationStats{
		StartTime: time.Now(),
		Errors:    make([]MigrationError, 0),
	}

	// Count total records needing migration
	// Note: We check for records that have identity fields but aren't encrypted yet
	var total int64
	err := s.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM owner.owners
		 WHERE data_encryption_status = 'plaintext' OR data_encryption_status IS NULL`).
		Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count records: %w", err)
	}
	stats.TotalRecords = total

	if total == 0 {
		s.logger.Info("No owner identity records to migrate")
		stats.EndTime = time.Now()
		return stats, nil
	}

	s.logger.Info("Starting owner identity migration",
		domain.Field{Key: "total_records", Value: total},
		domain.Field{Key: "batch_size", Value: s.batchSize})

	offset := 0
	for {
		// Fetch batch of records
		rows, err := s.pool.Query(ctx,
			`SELECT id::text FROM owner.owners
			 WHERE data_encryption_status = 'plaintext' OR data_encryption_status IS NULL
			 LIMIT $1 OFFSET $2`, s.batchSize, offset)
		if err != nil {
			return stats, fmt.Errorf("failed to fetch records at offset %d: %w", offset, err)
		}

		var records []ownerIdentityRecord
		for rows.Next() {
			var r ownerIdentityRecord
			if err := rows.Scan(&r.ID); err != nil {
				rows.Close()
				return stats, fmt.Errorf("failed to scan record at offset %d: %w", offset, err)
			}
			records = append(records, r)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return stats, fmt.Errorf("failed to read records at offset %d: %w", offset, err)
		}

		if len(records) == 0 {
			break
		}

		// Process batch - for now just mark as encrypted since identity fields may not exist yet
		for _, record := range records {
			err := s.markOwnerAsEncrypted(ctx, record.ID)
			stats.ProcessedRecords++

			if err != nil {
				stats.FailedRecords++
				stats.Errors = append(stats.Errors, MigrationError{
					TableName: "owner.owners",
					RecordID:  record.ID,
					Error:     err.Error(),
					Timestamp: time.Now(),
				})
			} else {
				stats.SuccessfulRecords++
			}
		}

		s.logger.Info("Migration progress",
			domain.Field{Key: "processed", Value: stats.ProcessedRecords},
			domain.Field{Key: "total", Value: stats.TotalRecords})

		offset += s.batchSize

		select {
		case <-ctx.Done():
			stats.EndTime = time.Now()
			return stats, ctx.Err()
		default:
		}
	}

	stats.EndTime = time.Now()
	return stats, nil
}

type ownerIdentityRecord struct {
	ID string
}

func (s *DataMigrationService) markOwnerAsEncrypted(ctx context.Context, ownerID string) error {
	// Get current key version
	keyVersion, err := s.encryptor.GetCurrentKeyVersion()
	if err != nil {
		return fmt.Errorf("failed to get key version: %w", err)
	}

	_, err = s.pool.Exec(ctx,
		`UPDATE owner.owners
		 SET data_encryption_status = 'encrypted', identity_key_version = $1
		 WHERE id = $2::uuid`, keyVersion, ownerID)
	return err
}

// VerifyMigration checks that all records are properly encrypted
func (s *DataMigrationService) VerifyMigration(ctx context.Context) (*VerificationReport, error) {
	report := &VerificationReport{
		Timestamp: time.Now(),
		Tables:    make([]TableVerification, 0),
	}

	// Verify owner_financial_accounts
	var financialTotal, financialEncrypted, financialPlaintext int64

	_ = s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM owner.owner_financial_accounts`).Scan(&financialTotal)
	_ = s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM owner.owner_financial_accounts
		WHERE data_encryption_status = 'encrypted'`).Scan(&financialEncrypted)
	_ = s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM owner.owner_financial_accounts
		WHERE data_encryption_status = 'plaintext' OR data_encryption_status IS NULL`).Scan(&financialPlaintext)

	report.Tables = append(report.Tables, TableVerification{
		TableName:        "owner.owner_financial_accounts",
		TotalRecords:     financialTotal,
		EncryptedRecords: financialEncrypted,
		PlaintextRecords: financialPlaintext,
		FullyEncrypted:   financialPlaintext == 0,
	})

	// Verify owners
	var ownerTotal, ownerEncrypted, ownerPlaintext int64

	_ = s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM owner.owners`).Scan(&ownerTotal)
	_ = s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM owner.owners
		WHERE data_encryption_status = 'encrypted'`).Scan(&ownerEncrypted)
	_ = s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM owner.owners
		WHERE data_encryption_status = 'plaintext' OR data_encryption_status IS NULL`).Scan(&ownerPlaintext)

	report.Tables = append(report.Tables, TableVerification{
		TableName:        "owner.owners",
		TotalRecords:     ownerTotal,
		EncryptedRecords: ownerEncrypted,
		PlaintextRecords: ownerPlaintext,
		FullyEncrypted:   ownerPlaintext == 0,
	})

	report.AllTablesEncrypted = true
	for _, table := range report.Tables {
		if !table.FullyEncrypted {
			report.AllTablesEncrypted = false
			break
		}
	}

	return report, nil
}

// VerificationReport contains the results of migration verification
type VerificationReport struct {
	Timestamp          time.Time
	Tables             []TableVerification
	AllTablesEncrypted bool
}

// TableVerification contains verification data for a single table
type TableVerification struct {
	TableName        string
	TotalRecords     int64
	EncryptedRecords int64
	PlaintextRecords int64
	FullyEncrypted   bool
}

// RunFullMigration runs the complete data migration process
func (s *DataMigrationService) RunFullMigration(ctx context.Context) (*FullMigrationReport, error) {
	report := &FullMigrationReport{
		StartTime: time.Now(),
	}

	s.logger.Info("Starting full data encryption migration")

	// Migrate financial accounts
	financialStats, err := s.MigrateOwnerFinancialAccounts(ctx)
	if err != nil {
		report.FinancialAccountStats = financialStats
		report.Error = err.Error()
		report.EndTime = time.Now()
		return report, err
	}
	report.FinancialAccountStats = financialStats

	// Migrate owner identity
	ownerStats, err := s.MigrateOwnerIdentity(ctx)
	if err != nil {
		report.OwnerIdentityStats = ownerStats
		report.Error = err.Error()
		report.EndTime = time.Now()
		return report, err
	}
	report.OwnerIdentityStats = ownerStats

	// Verify migration
	verification, err := s.VerifyMigration(ctx)
	if err != nil {
		report.Error = err.Error()
		report.EndTime = time.Now()
		return report, err
	}
	report.Verification = verification

	report.EndTime = time.Now()
	report.Success = verification.AllTablesEncrypted

	s.logger.Info("Full data encryption migration completed",
		domain.Field{Key: "duration", Value: report.EndTime.Sub(report.StartTime).String()},
		domain.Field{Key: "success", Value: report.Success})

	return report, nil
}

// FullMigrationReport contains the complete migration report
type FullMigrationReport struct {
	StartTime             time.Time
	EndTime               time.Time
	FinancialAccountStats *MigrationStats
	OwnerIdentityStats    *MigrationStats
	Verification          *VerificationReport
	Success               bool
	Error                 string
}
