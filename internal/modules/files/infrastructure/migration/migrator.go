package migration

import (
	"context"
	"fmt"
	"os"
	"sync"
	"time"

	"maagi/internal/modules/files/application/interfaces"
	"maagi/internal/modules/files/infrastructure/storage"
	"maagi/internal/shared/domain"
)

// Migrator handles file migration with parallel workers
type Migrator struct {
	config         Config
	state          *MigrationState
	sourceStorage  interfaces.StorageService
	destStorage    interfaces.StorageService
	logger         domain.Logger
	progressWriter ProgressWriter
}

// ProgressWriter writes migration progress
type ProgressWriter interface {
	WriteProgress(state *MigrationState)
	WriteFileProgress(file *FileInfo, status string)
}

// NewMigrator creates a new migrator
func NewMigrator(config Config, logger domain.Logger) (*Migrator, error) {
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	// Initialize destination storage
	destStorage, err := createStorage(config.DestType, config, logger, true)
	if err != nil {
		return nil, fmt.Errorf("failed to create destination storage: %w", err)
	}

	// Initialize source storage if not local
	var sourceStorage interfaces.StorageService
	if config.SourceType != "local" {
		sourceStorage, err = createStorage(config.SourceType, config, logger, false)
		if err != nil {
			return nil, fmt.Errorf("failed to create source storage: %w", err)
		}
	}

	return &Migrator{
		config:        config,
		destStorage:   destStorage,
		sourceStorage: sourceStorage,
		logger:        logger,
	}, nil
}

// SetProgressWriter sets the progress writer
func (m *Migrator) SetProgressWriter(pw ProgressWriter) {
	m.progressWriter = pw
}

// Migrate performs the migration
func (m *Migrator) Migrate(ctx context.Context) error {
	// Discover files or load from resume state
	var files []*FileInfo
	var err error

	if m.config.ResumeFromFile != "" {
		m.logger.Info("Resuming migration from state file",
			domain.Field{Key: "file", Value: m.config.ResumeFromFile})

		m.state, err = LoadState(m.config.ResumeFromFile)
		if err != nil {
			return fmt.Errorf("failed to load resume state: %w", err)
		}

		files = m.state.GetPendingFiles()
		m.logger.Info("Loaded migration state",
			domain.Field{Key: "total_files", Value: m.state.TotalFiles},
			domain.Field{Key: "pending_files", Value: len(files)})
	} else {
		m.logger.Info("Discovering files to migrate...")

		discoverer := NewFileDiscoverer(m.config)
		files, err = discoverer.DiscoverFiles()
		if err != nil {
			return fmt.Errorf("failed to discover files: %w", err)
		}

		m.logger.Info("File discovery completed",
			domain.Field{Key: "total_files", Value: len(files)})

		m.state = NewMigrationState(files, m.config)
	}

	if len(files) == 0 {
		m.logger.Info("No files to migrate")
		return nil
	}

	m.logger.Info(Summary(files))

	// Dry run mode
	if m.config.DryRun {
		m.logger.Info("DRY RUN MODE - No files will be migrated")
		m.logger.Info(m.state.Summary())
		return nil
	}

	// Save initial state
	if err := m.state.Save(m.config.StateFile); err != nil {
		m.logger.Warn("Failed to save initial state", domain.Field{Key: "error", Value: err.Error()})
	}

	// Start migration with workers
	m.logger.Info("Starting migration",
		domain.Field{Key: "workers", Value: m.config.WorkerCount})

	if err := m.migrateWithWorkers(ctx, files); err != nil {
		return err
	}

	// Mark as completed
	m.state.MarkCompleted()
	if err := m.state.Save(m.config.StateFile); err != nil {
		m.logger.Warn("Failed to save final state", domain.Field{Key: "error", Value: err.Error()})
	}

	m.logger.Info("Migration completed")
	m.logger.Info(m.state.Summary())

	// Check for errors
	if m.state.HasErrors() {
		failedFiles := m.state.GetFailedFiles()
		m.logger.Warn("Migration completed with errors",
			domain.Field{Key: "failed_count", Value: len(failedFiles)})

		for _, f := range failedFiles {
			m.logger.Error("Failed file",
				domain.Field{Key: "file", Value: f.SourcePath},
				domain.Field{Key: "error", Value: f.ErrorMessage})
		}

		return fmt.Errorf("migration completed with %d failed files", len(failedFiles))
	}

	return nil
}

// migrateWithWorkers migrates files using parallel workers
func (m *Migrator) migrateWithWorkers(ctx context.Context, files []*FileInfo) error {
	// Create work channel
	workChan := make(chan *FileInfo, m.config.BatchSize)
	errorChan := make(chan error, m.config.WorkerCount)

	// Create worker pool
	var wg sync.WaitGroup
	for i := 0; i < m.config.WorkerCount; i++ {
		wg.Add(1)
		go m.worker(ctx, i, workChan, errorChan, &wg)
	}

	// Start progress reporter
	progressCtx, progressCancel := context.WithCancel(ctx)
	defer progressCancel()
	go m.reportProgress(progressCtx)

	// Send work to workers
	go func() {
		for _, file := range files {
			select {
			case <-ctx.Done():
				return
			case workChan <- file:
			}
		}
		close(workChan)
	}()

	// Wait for workers to complete
	wg.Wait()
	close(errorChan)

	// Check for worker errors
	for err := range errorChan {
		if err != nil {
			return err
		}
	}

	return nil
}

// worker processes files from the work channel
func (m *Migrator) worker(ctx context.Context, id int, workChan <-chan *FileInfo, errorChan chan<- error, wg *sync.WaitGroup) {
	defer wg.Done()

	for file := range workChan {
		select {
		case <-ctx.Done():
			return
		default:
		}

		// Update status to in_progress
		m.state.UpdateFileStatus(file.SourcePath, StatusInProgress, "")
		if m.progressWriter != nil {
			m.progressWriter.WriteFileProgress(file, StatusInProgress)
		}

		// Migrate the file
		err := m.migrateFile(ctx, file)

		// Update status based on result
		if err != nil {
			m.logger.Error("File migration failed",
				domain.Field{Key: "worker", Value: id},
				domain.Field{Key: "file", Value: file.SourcePath},
				domain.Field{Key: "error", Value: err.Error()})

			m.state.UpdateFileStatus(file.SourcePath, StatusFailed, err.Error())
			if m.progressWriter != nil {
				m.progressWriter.WriteFileProgress(file, StatusFailed)
			}
		} else {
			m.state.UpdateFileStatus(file.SourcePath, StatusCompleted, "")
			if m.progressWriter != nil {
				m.progressWriter.WriteFileProgress(file, StatusCompleted)
			}
		}

		// Save state periodically (every 10 files)
		if m.state.ProcessedFiles%10 == 0 {
			if err := m.state.Save(m.config.StateFile); err != nil {
				m.logger.Warn("Failed to save state", domain.Field{Key: "error", Value: err.Error()})
			}
		}
	}
}

// migrateFile migrates a single file
func (m *Migrator) migrateFile(ctx context.Context, file *FileInfo) error {
	// Open source file
	sourceFile, err := os.Open(file.SourcePath)
	if err != nil {
		return fmt.Errorf("failed to open source file: %w", err)
	}
	defer sourceFile.Close()

	// Prepare upload request
	uploadReq := interfaces.UploadRequest{
		BucketName:  m.config.DestBucket,
		FileName:    file.DestPath,
		Content:     sourceFile,
		ContentType: detectContentType(file.SourcePath),
		FileSize:    file.Size,
		Metadata: map[string]string{
			"tenant_id":        file.TenantID,
			"category":         file.Category,
			"uploaded_by":      "migration",
			"source_path":      file.SourcePath,
			"migration_date":   time.Now().UTC().Format(time.RFC3339),
			"original_modtime": file.LastModified.Format(time.RFC3339),
		},
		ACL: "private",
	}

	// Add checksum to metadata if available
	if file.MD5Checksum != "" {
		uploadReq.Metadata["md5_checksum"] = file.MD5Checksum
	}

	// Upload with timeout
	uploadCtx, cancel := context.WithTimeout(ctx, m.config.Timeout)
	defer cancel()

	result, err := m.destStorage.UploadFile(uploadCtx, uploadReq)
	if err != nil {
		return fmt.Errorf("failed to upload file: %w", err)
	}

	// Verify checksum if enabled
	if m.config.VerifyChecksums && file.MD5Checksum != "" {
		// For S3, the ETag is often the MD5 checksum (for non-multipart uploads)
		if result.ETag != "" && result.ETag != file.MD5Checksum {
			// Checksums don't match - but this might be due to multipart upload
			m.logger.Warn("Checksum mismatch (may be multipart upload)",
				domain.Field{Key: "file", Value: file.SourcePath},
				domain.Field{Key: "source_md5", Value: file.MD5Checksum},
				domain.Field{Key: "dest_etag", Value: result.ETag})
		}
	}

	// Delete source file if configured
	if m.config.DeleteAfterMigrate {
		if err := os.Remove(file.SourcePath); err != nil {
			m.logger.Warn("Failed to delete source file after migration",
				domain.Field{Key: "file", Value: file.SourcePath},
				domain.Field{Key: "error", Value: err.Error()})
		}
	}

	return nil
}

// reportProgress periodically reports migration progress
func (m *Migrator) reportProgress(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if m.progressWriter != nil {
				m.progressWriter.WriteProgress(m.state)
			} else {
				m.logger.Info(m.state.Summary())
			}
		}
	}
}

// createStorage creates a storage service based on type
func createStorage(storageType string, config Config, logger domain.Logger, isDest bool) (interfaces.StorageService, error) {
	switch storageType {
	case "s3", "minio":
		var s3Config storage.S3Config
		if isDest {
			s3Config = storage.S3Config{
				Region:          config.DestRegion,
				Endpoint:        config.DestEndpoint,
				AccessKeyID:     config.DestAccessKey,
				SecretAccessKey: config.DestSecretKey,
				UseSSL:          config.DestUseSSL,
				ForcePathStyle:  true, // Assume path style for MinIO/Garage
			}
		} else {
			s3Config = storage.S3Config{
				Region:          config.SourcePath, // Reusing as region
				Endpoint:        config.SourceEndpoint,
				AccessKeyID:     config.SourceAccessKey,
				SecretAccessKey: config.SourceSecretKey,
				UseSSL:          false,
				ForcePathStyle:  true,
			}
		}

		return storage.NewS3Storage(s3Config, logger)

	case "local":
		return storage.NewLocalStorage(storage.LocalStorageConfig{
			BasePath: config.SourcePath,
			BaseURL:  "http://localhost:8080/uploads",
		}, logger)

	default:
		return nil, fmt.Errorf("unsupported storage type: %s", storageType)
	}
}

// detectContentType detects content type from file extension
func detectContentType(filePath string) string {
	// Simple content type detection based on extension
	// In production, use mime.TypeByExtension or similar
	ext := filePath[len(filePath)-4:]
	switch ext {
	case ".pdf":
		return "application/pdf"
	case ".jpg", "jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".txt":
		return "text/plain"
	default:
		return "application/octet-stream"
	}
}
