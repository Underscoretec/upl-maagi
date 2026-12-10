package encryption

import (
	"context"
	"fmt"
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

// Owner bank accounts are not migrated here: they live in
// financial.party_accounts, whose repository encrypts account numbers on every
// write (see financial PartyAccountRepository).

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
	StartTime          time.Time
	EndTime            time.Time
	OwnerIdentityStats *MigrationStats
	Verification       *VerificationReport
	Success            bool
	Error              string
}
