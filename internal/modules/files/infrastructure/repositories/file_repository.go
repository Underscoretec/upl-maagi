package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	documentssqlc "maagi/internal/modules/documents/infrastructure/sqlc"
	documentsdb "maagi/internal/modules/documents/infrastructure/sqlc/gen"
	"maagi/internal/modules/files/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// file_repository.go — sqlc/pgx implementation of the files sub-module's
// FileRepository (documents-module GORM-exit, Track C). storage.files has FORCE
// RLS + tenant_isolation (tenant_id = app.current_tenant_id), so every op runs
// through database.InTenantTx (SET LOCAL ROLE + tenant GUC). Methods without a
// tenantID parameter resolve it from the entity (Create/Update) or from ctx
// (database.TenantFromContext, set by TenantContextMiddleware), matching how the
// GORM request path was tenant-scoped. `version` (AggregateRoot, gorm:"-") is
// never written and never read — it stays at its DB DEFAULT 1, mirroring GORM.

// FileRepository is the sqlc/pgx file repository.
type FileRepository struct {
	pool   *pgxpool.Pool
	logger sharedDomain.Logger
}

// NewFileRepository creates a new file repository over the pgx pool.
func NewFileRepository(pool *pgxpool.Pool, logger sharedDomain.Logger) *FileRepository {
	return &FileRepository{pool: pool, logger: logger}
}

// inTenant runs fn in a tenant-scoped tx, resolving the user role from ctx.
func (r *FileRepository) inTenant(ctx context.Context, tenantID string, fn func(ctx context.Context, tx pgx.Tx) error) error {
	role := database.UserRoleFromContext(ctx)
	return database.InTenantTx(ctx, r.pool, tenantID, role, fn)
}

// Create creates a new file record.
func (r *FileRepository) Create(ctx context.Context, file *domain.File) error {
	err := r.inTenant(ctx, file.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		return documentssqlc.NewQuerier(tx).CreateFile(ctx, fileToCreateParams(file))
	})
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	return nil
}

// GetByID retrieves a non-deleted file by its ID (tenant from ctx).
func (r *FileRepository) GetByID(ctx context.Context, id sharedDomain.ID) (*domain.File, error) {
	var file *domain.File
	err := r.inTenant(ctx, database.TenantFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		row, err := documentssqlc.NewQuerier(tx).GetFileByID(ctx, documentsdb.GetFileByIDParams{
			ID:         idToPgUUID(id),
			FileStatus: nullFileStatus(string(domain.FileStatusDeleted)),
		})
		if err != nil {
			return err
		}
		file = fileRowToDomain(row)
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewNotFoundError("file", id.String())
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get file by ID: %w", err)
	}
	return file, nil
}

// GetByFileName retrieves a non-deleted file by its file name (tenant from ctx).
func (r *FileRepository) GetByFileName(ctx context.Context, fileName string) (*domain.File, error) {
	var file *domain.File
	err := r.inTenant(ctx, database.TenantFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		row, err := documentssqlc.NewQuerier(tx).GetFileByFileName(ctx, documentsdb.GetFileByFileNameParams{
			FileName:   fileName,
			FileStatus: nullFileStatus(string(domain.FileStatusDeleted)),
		})
		if err != nil {
			return err
		}
		file = fileRowToDomain(row)
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, sharedDomain.NewNotFoundError("file", fileName)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get file by filename: %w", err)
	}
	return file, nil
}

// GetByEntity retrieves active files associated with a specific entity.
func (r *FileRepository) GetByEntity(ctx context.Context, entityType string, entityID sharedDomain.ID, tenantID sharedDomain.ID) ([]*domain.File, error) {
	var files []*domain.File
	err := r.inTenant(ctx, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, err := documentssqlc.NewQuerier(tx).GetFilesByEntity(ctx, documentsdb.GetFilesByEntityParams{
			EntityType: pgText(entityType),
			EntityID:   idToPgUUID(entityID),
			TenantID:   idToPgUUID(tenantID),
			FileStatus: nullFileStatus(string(domain.FileStatusActive)),
		})
		if err != nil {
			return err
		}
		files = fileRowsToDomain(rows)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get files by entity: %w", err)
	}
	return files, nil
}

// GetByCategory retrieves active files by category for a tenant.
func (r *FileRepository) GetByCategory(ctx context.Context, category domain.FileCategory, tenantID sharedDomain.ID, limit, offset int) ([]*domain.File, error) {
	var files []*domain.File
	err := r.inTenant(ctx, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, err := documentssqlc.NewQuerier(tx).GetFilesByCategory(ctx, documentsdb.GetFilesByCategoryParams{
			FileCategory: string(category),
			TenantID:     idToPgUUID(tenantID),
			FileStatus:   nullFileStatus(string(domain.FileStatusActive)),
			Limit:        int32(limit),
			Offset:       int32(offset),
		})
		if err != nil {
			return err
		}
		files = fileRowsToDomain(rows)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get files by category: %w", err)
	}
	return files, nil
}

// GetByUploader retrieves active files uploaded by a specific user.
func (r *FileRepository) GetByUploader(ctx context.Context, uploaderID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.File, error) {
	var files []*domain.File
	err := r.inTenant(ctx, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, err := documentssqlc.NewQuerier(tx).GetFilesByUploader(ctx, documentsdb.GetFilesByUploaderParams{
			UploadedBy: idToPgUUID(uploaderID),
			TenantID:   idToPgUUID(tenantID),
			FileStatus: nullFileStatus(string(domain.FileStatusActive)),
			Limit:      int32(limit),
			Offset:     int32(offset),
		})
		if err != nil {
			return err
		}
		files = fileRowsToDomain(rows)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get files by uploader: %w", err)
	}
	return files, nil
}

// Update updates a file record (WHERE id; RLS scopes tenant).
func (r *FileRepository) Update(ctx context.Context, file *domain.File) error {
	var rows int64
	err := r.inTenant(ctx, file.TenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		n, err := documentssqlc.NewQuerier(tx).UpdateFile(ctx, fileToUpdateParams(file))
		rows = n
		return err
	})
	if err != nil {
		return fmt.Errorf("failed to update file: %w", err)
	}
	if rows == 0 {
		return sharedDomain.NewNotFoundError("file", file.ID.String())
	}
	return nil
}

// Delete soft deletes a file record (tenant from ctx).
func (r *FileRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	var rows int64
	err := r.inTenant(ctx, database.TenantFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		n, err := documentssqlc.NewQuerier(tx).SoftDeleteFile(ctx, documentsdb.SoftDeleteFileParams{
			ID:         idToPgUUID(id),
			FileStatus: nullFileStatus(string(domain.FileStatusDeleted)),
		})
		rows = n
		return err
	})
	if err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}
	if rows == 0 {
		return sharedDomain.NewNotFoundError("file", id.String())
	}
	return nil
}

// HardDelete permanently deletes a file record (tenant from ctx).
func (r *FileRepository) HardDelete(ctx context.Context, id sharedDomain.ID) error {
	var rows int64
	err := r.inTenant(ctx, database.TenantFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		n, err := documentssqlc.NewQuerier(tx).HardDeleteFile(ctx, idToPgUUID(id))
		rows = n
		return err
	})
	if err != nil {
		return fmt.Errorf("failed to hard delete file: %w", err)
	}
	if rows == 0 {
		return sharedDomain.NewNotFoundError("file", id.String())
	}
	return nil
}

// SearchByTenant returns one page of a tenant's active files and the total
// matching the search.
func (r *FileRepository) SearchByTenant(ctx context.Context, tenantID sharedDomain.ID, search domain.FileSearch) ([]*domain.File, int64, error) {
	typeMode, docTypes := search.DocumentTypeFilter()
	sortBy := search.SortBy
	if sortBy != domain.FileSortName && sortBy != domain.FileSortSize {
		sortBy = domain.FileSortDate
	}
	status := nullFileStatus(string(domain.FileStatusActive))

	var files []*domain.File
	var total int64
	err := r.inTenant(ctx, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		q := documentssqlc.NewQuerier(tx)
		rows, err := q.SearchFilesByTenant(ctx, documentsdb.SearchFilesByTenantParams{
			TenantID: idToPgUUID(tenantID), FileStatus: status,
			EntityType: search.EntityType, EntityID: entityIDParam(search),
			TypeMode: typeMode, DocTypes: docTypes, Query: search.Query,
			SortBy: sortBy, SortAsc: search.SortAsc,
			RowLimit: int32(search.Limit), RowOffset: int32(search.Offset),
		})
		if err != nil {
			return err
		}
		files = fileRowsToDomain(rows)
		total, err = q.CountFilesByTenantSearch(ctx, documentsdb.CountFilesByTenantSearchParams{
			TenantID: idToPgUUID(tenantID), FileStatus: status,
			EntityType: search.EntityType, EntityID: entityIDParam(search),
			TypeMode: typeMode, DocTypes: docTypes, Query: search.Query,
		})
		return err
	})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to search files by tenant: %w", err)
	}
	return files, total, nil
}

// GetExpiredFiles retrieves expired active files (tenant scoped via ctx/RLS).
func (r *FileRepository) GetExpiredFiles(ctx context.Context) ([]*domain.File, error) {
	var files []*domain.File
	err := r.inTenant(ctx, database.TenantFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		rows, err := documentssqlc.NewQuerier(tx).GetExpiredFiles(ctx, documentsdb.GetExpiredFilesParams{
			ExpiresAt:  pgTimestamptz(time.Now()),
			FileStatus: nullFileStatus(string(domain.FileStatusActive)),
		})
		if err != nil {
			return err
		}
		files = fileRowsToDomain(rows)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get expired files: %w", err)
	}
	return files, nil
}

// GetQuarantinedFiles retrieves deleted files for a tenant.
func (r *FileRepository) GetQuarantinedFiles(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.File, error) {
	var files []*domain.File
	err := r.inTenant(ctx, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, err := documentssqlc.NewQuerier(tx).GetQuarantinedFiles(ctx, documentsdb.GetQuarantinedFilesParams{
			TenantID:   idToPgUUID(tenantID),
			FileStatus: nullFileStatus(string(domain.FileStatusDeleted)),
		})
		if err != nil {
			return err
		}
		files = fileRowsToDomain(rows)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get quarantined files: %w", err)
	}
	return files, nil
}

// GetUsageStatsByTenant gets file usage statistics for a tenant.
func (r *FileRepository) GetUsageStatsByTenant(ctx context.Context, tenantID sharedDomain.ID) (*domain.FileUsageStats, error) {
	stats := &domain.FileUsageStats{TenantID: tenantID}
	err := r.inTenant(ctx, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		q := documentssqlc.NewQuerier(tx)
		totals, err := q.GetFileTotalUsageStats(ctx, documentsdb.GetFileTotalUsageStatsParams{
			TenantID:   idToPgUUID(tenantID),
			FileStatus: nullFileStatus(string(domain.FileStatusActive)),
		})
		if err != nil {
			return err
		}
		stats.TotalFiles = totals.TotalFiles
		stats.TotalSize = totals.TotalSize

		byType, err := q.GetFileUsageStatsByType(ctx, documentsdb.GetFileUsageStatsByTypeParams{
			TenantID:   idToPgUUID(tenantID),
			FileStatus: nullFileStatus(string(domain.FileStatusActive)),
		})
		if err != nil {
			return err
		}
		for _, ts := range byType {
			switch domain.FileType(ts.FileType) {
			case domain.FileTypeImage:
				stats.ImageCount = ts.Count
				stats.ImageSize = ts.Size
			case domain.FileTypeDocument:
				stats.DocumentCount = ts.Count
				stats.DocumentSize = ts.Size
			case domain.FileTypeVideo:
				stats.VideoCount = ts.Count
				stats.VideoSize = ts.Size
			default:
				stats.OtherCount = ts.Count
				stats.OtherSize = ts.Size
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get usage stats: %w", err)
	}
	return stats, nil
}

// --- mapping ----------------------------------------------------------------

// fileStatusOrDefault mirrors GORM's `default:'active'` tag: an empty status
// falls back to the DB default rather than writing "" (invalid enum).
func fileStatusOrDefault(s domain.FileStatus) string {
	if s == "" {
		return string(domain.FileStatusActive)
	}
	return string(s)
}

// securityClassificationOrAuto mirrors GORM's `default:'auto'` tag on the
// nullable, CHECK-constrained security_classification column.
func securityClassificationOrAuto(s domain.SecurityClassification) string {
	if s == "" {
		return string(domain.SecurityClassificationAuto)
	}
	return string(s)
}

func fileToCreateParams(f *domain.File) documentsdb.CreateFileParams {
	now := time.Now()
	createdAt := f.CreatedAt
	if createdAt.IsZero() {
		createdAt = now
	}
	updatedAt := f.UpdatedAt
	if updatedAt.IsZero() {
		updatedAt = now
	}
	uploadedAt := f.UploadedAt
	if uploadedAt.IsZero() {
		uploadedAt = now
	}
	return documentsdb.CreateFileParams{
		ID:                     idToPgUUID(f.ID),
		TenantID:               idToPgUUID(f.TenantID),
		OriginalName:           f.OriginalName,
		FileName:               f.FileName,
		FileSize:               f.FileSize,
		MimeType:               f.MimeType,
		ContentType:            f.ContentType,
		StorageProvider:        string(f.StorageProvider),
		StoragePath:            f.StoragePath,
		StorageUrl:             f.StorageURL,
		StorageBucket:          pgText(f.BucketName),
		ObjectKey:              pgText(f.ObjectKey),
		Etag:                   pgText(f.ETag),
		VersionID:              pgText(f.VersionID),
		Region:                 pgText(f.Region),
		FileType:               string(f.FileType),
		FileCategory:           string(f.FileCategory),
		FileStatus:             nullFileStatus(fileStatusOrDefault(f.FileStatus)),
		Width:                  pgInt4FromPtr(f.Width),
		Height:                 pgInt4FromPtr(f.Height),
		ThumbnailUrl:           pgTextFromPtr(f.ThumbnailURL),
		IsPublic:               pgBool(f.IsPublic),
		AccessKey:              pgText(f.AccessKey),
		EntityType:             pgTextFromPtr(f.EntityType),
		EntityID:               idPtrToPgUUID(f.EntityID),
		UploadedBy:             idToPgUUID(f.UploadedBy),
		UploadedAt:             pgTimestamptz(uploadedAt),
		LastAccessedAt:         pgTimestamptzFromPtr(f.LastAccessedAt),
		ExpiresAt:              pgTimestamptzFromPtr(f.ExpiresAt),
		IsScanned:              pgBool(f.IsScanned),
		ScanResult:             pgTextFromPtr(f.ScanResult),
		Checksum:               pgText(f.Checksum),
		CreatedAt:              pgTimestamptz(createdAt),
		UpdatedAt:              pgTimestamptz(updatedAt),
		CreatedBy:              idToPgUUID(f.CreatedBy),
		UpdatedBy:              idToPgUUID(f.UpdatedBy),
		IsEncrypted:            pgBool(f.IsEncrypted),
		EncryptionIv:           pgTextFromPtr(f.EncryptionIV),
		EncryptionKeyVersion:   pgInt4FromPtr(f.EncryptionKeyVersion),
		EncryptionAlgorithm:    pgTextFromPtr(f.EncryptionAlgorithm),
		OriginalFileSize:       pgInt8FromPtr(f.OriginalFileSize),
		InDocumentsHub:         f.InDocumentsHub,
		SecurityClassification: pgText(securityClassificationOrAuto(f.SecurityClassification)),
		ClassificationReason:   pgTextFromPtr(f.ClassificationReason),
		ClassificationSetBy:    idPtrToPgUUID(f.ClassificationSetBy),
		ClassificationSetAt:    pgTimestamptzFromPtr(f.ClassificationSetAt),
		Metadata:               jsonMapToBytes(f.Metadata),
	}
}

func fileToUpdateParams(f *domain.File) documentsdb.UpdateFileParams {
	// GORM Save() stamps updated_at via autoUpdateTime; reproduce it and mutate
	// the aggregate so the caller observes the persisted value.
	f.UpdatedAt = time.Now().UTC()
	return documentsdb.UpdateFileParams{
		ID:                     idToPgUUID(f.ID),
		TenantID:               idToPgUUID(f.TenantID),
		OriginalName:           f.OriginalName,
		FileName:               f.FileName,
		FileSize:               f.FileSize,
		MimeType:               f.MimeType,
		ContentType:            f.ContentType,
		StorageProvider:        string(f.StorageProvider),
		StoragePath:            f.StoragePath,
		StorageUrl:             f.StorageURL,
		StorageBucket:          pgText(f.BucketName),
		ObjectKey:              pgText(f.ObjectKey),
		Etag:                   pgText(f.ETag),
		VersionID:              pgText(f.VersionID),
		Region:                 pgText(f.Region),
		FileType:               string(f.FileType),
		FileCategory:           string(f.FileCategory),
		FileStatus:             nullFileStatus(fileStatusOrDefault(f.FileStatus)),
		Width:                  pgInt4FromPtr(f.Width),
		Height:                 pgInt4FromPtr(f.Height),
		ThumbnailUrl:           pgTextFromPtr(f.ThumbnailURL),
		IsPublic:               pgBool(f.IsPublic),
		AccessKey:              pgText(f.AccessKey),
		EntityType:             pgTextFromPtr(f.EntityType),
		EntityID:               idPtrToPgUUID(f.EntityID),
		UploadedBy:             idToPgUUID(f.UploadedBy),
		UploadedAt:             pgTimestamptz(f.UploadedAt),
		LastAccessedAt:         pgTimestamptzFromPtr(f.LastAccessedAt),
		ExpiresAt:              pgTimestamptzFromPtr(f.ExpiresAt),
		IsScanned:              pgBool(f.IsScanned),
		ScanResult:             pgTextFromPtr(f.ScanResult),
		Checksum:               pgText(f.Checksum),
		UpdatedAt:              pgTimestamptz(f.UpdatedAt),
		CreatedBy:              idToPgUUID(f.CreatedBy),
		UpdatedBy:              idToPgUUID(f.UpdatedBy),
		IsEncrypted:            pgBool(f.IsEncrypted),
		EncryptionIv:           pgTextFromPtr(f.EncryptionIV),
		EncryptionKeyVersion:   pgInt4FromPtr(f.EncryptionKeyVersion),
		EncryptionAlgorithm:    pgTextFromPtr(f.EncryptionAlgorithm),
		OriginalFileSize:       pgInt8FromPtr(f.OriginalFileSize),
		SecurityClassification: pgText(securityClassificationOrAuto(f.SecurityClassification)),
		ClassificationReason:   pgTextFromPtr(f.ClassificationReason),
		ClassificationSetBy:    idPtrToPgUUID(f.ClassificationSetBy),
		ClassificationSetAt:    pgTimestamptzFromPtr(f.ClassificationSetAt),
		Metadata:               jsonMapToBytes(f.Metadata),
	}
}

func fileRowsToDomain(rows []documentsdb.StorageFile) []*domain.File {
	files := make([]*domain.File, len(rows))
	for i := range rows {
		files[i] = fileRowToDomain(rows[i])
	}
	return files
}

func fileRowToDomain(row documentsdb.StorageFile) *domain.File {
	f := &domain.File{
		OriginalName:    row.OriginalName,
		FileName:        row.FileName,
		FileSize:        row.FileSize,
		MimeType:        row.MimeType,
		ContentType:     row.ContentType,
		StorageProvider: domain.StorageProvider(row.StorageProvider),
		StoragePath:     row.StoragePath,
		StorageURL:      row.StorageUrl,
		BucketName:      textVal(row.StorageBucket),
		ObjectKey:       textVal(row.ObjectKey),
		ETag:            textVal(row.Etag),
		VersionID:       textVal(row.VersionID),
		Region:          textVal(row.Region),
		FileType:        domain.FileType(row.FileType),
		FileCategory:    domain.FileCategory(row.FileCategory),
		FileStatus:      domain.FileStatus(fileStatusValue(row.FileStatus)),
		Width:           int4ToIntPtr(row.Width),
		Height:          int4ToIntPtr(row.Height),
		ThumbnailURL:    textPtr(row.ThumbnailUrl),
		IsPublic:        boolVal(row.IsPublic),
		AccessKey:       textVal(row.AccessKey),
		EntityType:      textPtr(row.EntityType),
		EntityID:        pgUUIDToIDPtr(row.EntityID),
		UploadedBy:      pgUUIDToID(row.UploadedBy),
		UploadedAt:      tstzToTime(row.UploadedAt),
		LastAccessedAt:  tstzToTimePtr(row.LastAccessedAt),
		ExpiresAt:       tstzToTimePtr(row.ExpiresAt),
		IsScanned:       boolVal(row.IsScanned),
		ScanResult:      textPtr(row.ScanResult),
		Checksum:        textVal(row.Checksum),

		IsEncrypted:          boolVal(row.IsEncrypted),
		InDocumentsHub:       row.InDocumentsHub,
		EncryptionIV:         textPtr(row.EncryptionIv),
		EncryptionKeyVersion: int4ToIntPtr(row.EncryptionKeyVersion),
		EncryptionAlgorithm:  textPtr(row.EncryptionAlgorithm),
		OriginalFileSize:     int8ToInt64Ptr(row.OriginalFileSize),

		SecurityClassification: domain.SecurityClassification(textVal(row.SecurityClassification)),
		ClassificationReason:   textPtr(row.ClassificationReason),
		ClassificationSetBy:    pgUUIDToIDPtr(row.ClassificationSetBy),
		ClassificationSetAt:    tstzToTimePtr(row.ClassificationSetAt),

		Metadata: jsonMapFromBytes(row.Metadata),
	}
	// Embedded AggregateRoot/Entity identity + audit fields. Version is
	// intentionally not populated (gorm:"-" — the GORM read never set it either).
	f.ID = pgUUIDToID(row.ID)
	f.TenantID = pgUUIDToID(row.TenantID)
	f.CreatedAt = tstzToTime(row.CreatedAt)
	f.UpdatedAt = tstzToTime(row.UpdatedAt)
	f.CreatedBy = pgUUIDToID(row.CreatedBy)
	f.UpdatedBy = pgUUIDToID(row.UpdatedBy)
	return f
}

// entityIDParam is the entity filter's id (NULL when the search isn't scoped
// to an entity).
func entityIDParam(search domain.FileSearch) pgtype.UUID {
	if search.EntityType == "" || search.EntityID.IsEmpty() {
		return pgtype.UUID{}
	}
	return idToPgUUID(search.EntityID)
}
