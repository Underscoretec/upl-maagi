package ocr

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	ocrdb "maagi/internal/shared/infrastructure/ocr/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// OCRCache stores and retrieves extraction results keyed by content hash + document type.
// The same document never runs through OCR twice — the cache is checked before submission.
type OCRCache interface {
	// Lookup returns a cached OCRResult for the given file and document type.
	// Returns (result, true, nil) on a cache hit; (nil, false, nil) on a miss.
	Lookup(ctx context.Context, fileID sharedDomain.ID, docType DocumentType) (*OCRResult, bool, error)

	// Store persists an OCRResult so future Lookup calls can find it.
	Store(ctx context.Context, tenantID, fileID sharedDomain.ID, docType DocumentType, result *OCRResult) error
}

// PgxCache implements OCRCache backed by PostgreSQL via sqlc/pgx over the shared
// pilot pool. ocr.ocr_cache has FORCE row-level security (tenant_isolation on
// tenant_id = app.current_tenant()), so every query runs inside
// database.RunInTenantTx, which sets the tenant GUC — exactly the RLS scoping the
// retired GORM path got from the request connection.
//
// Cache key: sha256(file_id) used as a proxy for content hash in Phase 10.
type PgxCache struct {
	pilotPool *pgxpool.Pool
	ttlDays   int
}

// NewCache creates a sqlc/pgx-backed OCRCache.
func NewCache(pilotPool *pgxpool.Pool, ttlDays int) OCRCache {
	if ttlDays <= 0 {
		ttlDays = 365
	}
	return &PgxCache{pilotPool: pilotPool, ttlDays: ttlDays}
}

// Lookup queries ocr.ocr_cache for a matching row within the TTL window. The
// tenant is taken from the request context (RLS scopes the row to it).
func (c *PgxCache) Lookup(ctx context.Context, fileID sharedDomain.ID, docType DocumentType) (*OCRResult, bool, error) {
	hash := hashBytes([]byte(fileID.String()))
	cutoff := time.Now().UTC().AddDate(0, 0, -c.ttlDays)

	var resultJSON []byte
	found := false
	err := database.RunInTenantTx(ctx, c.pilotPool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := ocrdb.New(tx).LookupOcrCache(ctx, ocrdb.LookupOcrCacheParams{
				FileHash:     hash,
				DocumentType: string(docType),
				CreatedAt:    pgTimestamptzFromTime(cutoff),
			})
			if errors.Is(err, pgx.ErrNoRows) {
				return nil // miss → leave found=false
			}
			if err != nil {
				return err
			}
			resultJSON = row.ResultJson
			found = true
			return nil
		})
	if err != nil {
		return nil, false, fmt.Errorf("ocr_cache: lookup failed: %w", err)
	}
	if !found {
		return nil, false, nil
	}

	var result OCRResult
	if err := json.Unmarshal(resultJSON, &result); err != nil {
		return nil, false, fmt.Errorf("ocr_cache: unmarshal result failed: %w", err)
	}
	return &result, true, nil
}

// Store upserts a result row. ON CONFLICT the row is ignored (prefer existing
// entry). Tenant comes from the explicit tenantID param (RLS write scope).
func (c *PgxCache) Store(
	ctx context.Context,
	tenantID, fileID sharedDomain.ID,
	docType DocumentType,
	result *OCRResult,
) error {
	resultJSON, err := json.Marshal(result)
	if err != nil {
		return fmt.Errorf("ocr_cache: marshal failed: %w", err)
	}
	hash := hashBytes([]byte(fileID.String()))

	if err := database.RunInTenantTx(ctx, c.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return ocrdb.New(tx).InsertOcrCacheIfAbsent(ctx, ocrdb.InsertOcrCacheIfAbsentParams{
				ID:           idToPgUUID(sharedDomain.NewID()),
				TenantID:     idToPgUUID(tenantID),
				FileHash:     hash,
				DocumentType: string(docType),
				ResultJson:   resultJSON,
			})
		}); err != nil {
		return fmt.Errorf("ocr_cache: store failed: %w", err)
	}
	return nil
}
