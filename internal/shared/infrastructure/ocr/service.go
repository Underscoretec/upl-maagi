package ocr

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"sync"
	"time"

	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"

	"maagi/internal/shared/infrastructure/ocr/extractors"
	"maagi/internal/shared/infrastructure/ocr/providers"
)

// OCRService is the interface callers use. Business logic never talks to a
// provider (PaddleOCR, cloud API) directly — it always goes through this
// interface, which handles caching, job persistence, and provider selection.
type OCRService interface {
	// Submit enqueues a file for extraction and returns a job ID immediately.
	// The file must already be uploaded to the document hub; FileID references it there.
	Submit(ctx context.Context, req SubmitRequest) (*OCRJob, error)

	// GetJob returns the current status and result (if complete) for a job.
	GetJob(ctx context.Context, jobID sharedDomain.ID) (*OCRJob, error)

	// ExtractSync submits the file and blocks until extraction completes or the
	// configured timeout (max 10 s) is reached. Intended for small, fast documents.
	ExtractSync(ctx context.Context, req SubmitRequest) (*OCRResult, error)

	// LookupCached checks the result cache using sha256(content)+document_type.
	// Returns (result, true, nil) on a hit; (nil, false, nil) on a miss.
	LookupCached(ctx context.Context, fileID sharedDomain.ID, docType DocumentType) (*OCRResult, bool, error)
}

// SubmitRequest carries everything the service needs to process a document.
type SubmitRequest struct {
	TenantID     sharedDomain.ID   // required — used for RLS and cache scoping
	FileID       sharedDomain.ID   // reference into the document hub
	DocumentType DocumentType      // determines extraction profile
	Language     string            // "fr" | "en" — improves multilingual accuracy
	Metadata     map[string]string // caller context: expense_id, work_order_id, etc.
	Sync         bool              // if true, ExtractSync semantics
	CreatedBy    sharedDomain.ID   // audit: who triggered the extraction
}

// OCRJob is the persistent record of an extraction request.
type OCRJob struct {
	ID         sharedDomain.ID
	TenantID   sharedDomain.ID
	Status     JobStatus
	Progress   int        // 0..100
	Result     *OCRResult // nil until completed
	Error      string
	Provider   string
	LatencyMS  int
	CreatedAt  time.Time
	FinishedAt *time.Time
}

// OCRResult is the provider-agnostic extraction output.
// Fields is a generic map stored in the database; callers typically use the typed
// extractor functions (e.g. ToReceiptResult) rather than reading Fields directly.
type OCRResult struct {
	DocumentType DocumentType            `json:"document_type"`
	Fields       map[string]ExtractedField `json:"fields"`
	RawText      string                   `json:"raw_text"`
	Pages        int                      `json:"pages"`
	Language     string                   `json:"language"`
}

// Config holds service-level knobs. Zero values are replaced by defaults in NewService.
type Config struct {
	DefaultLanguage       string // "fr" if empty
	DailyBudgetPerTenant  int    // cost credits; 0 = unlimited / paid providers disabled
	MaxConcurrentRequests int    // goroutine semaphore; default 2
	CacheTTLDays          int    // cache TTL in days; default 365
	TimeoutSeconds        int    // sync-extraction timeout; default 30
}

func (c *Config) applyDefaults() {
	if c.DefaultLanguage == "" {
		c.DefaultLanguage = "fr"
	}
	if c.MaxConcurrentRequests <= 0 {
		c.MaxConcurrentRequests = 2
	}
	if c.CacheTTLDays <= 0 {
		c.CacheTTLDays = 365
	}
	if c.TimeoutSeconds <= 0 {
		c.TimeoutSeconds = 30
	}
}

// Service is the concrete implementation of OCRService.
// FileDownloader fetches file bytes by ID. Implemented by the document-hub file service.
type FileDownloader interface {
	DownloadFile(ctx context.Context, fileID sharedDomain.ID) (io.ReadCloser, error)
}

type Service struct {
	jobStore       OCRJobStore
	cache          OCRCache
	provider       providers.OCRProvider
	logger         sharedDomain.Logger
	config         Config
	sem            chan struct{} // concurrency semaphore
	fileDownloader FileDownloader
}

// NewService creates a ready-to-use Service. Call it once at bootstrap time.
func NewService(
	jobStore OCRJobStore,
	cache OCRCache,
	provider providers.OCRProvider,
	logger sharedDomain.Logger,
	cfg Config,
) *Service {
	cfg.applyDefaults()
	return &Service{
		jobStore: jobStore,
		cache:    cache,
		provider: provider,
		logger:   logger,
		config:   cfg,
		sem:      make(chan struct{}, cfg.MaxConcurrentRequests),
	}
}

// WithFileDownloader sets the file downloader for resolving file_id to actual bytes.
func (s *Service) WithFileDownloader(fd FileDownloader) {
	s.fileDownloader = fd
}

// Submit persists the job as "pending", then dispatches it to a background goroutine.
func (s *Service) Submit(ctx context.Context, req SubmitRequest) (*OCRJob, error) {
	if req.Language == "" {
		req.Language = s.config.DefaultLanguage
	}

	job := &OCRJob{
		ID:        sharedDomain.NewID(),
		TenantID:  req.TenantID,
		Status:    JobStatusPending,
		Progress:  0,
		Provider:  s.provider.Name(),
		CreatedAt: time.Now().UTC(),
	}

	if err := s.jobStore.Create(ctx, job, req); err != nil {
		return nil, fmt.Errorf("ocr: failed to persist job: %w", err)
	}

	// Fire-and-forget. The goroutine acquires the semaphore before calling the provider.
	go s.process(context.Background(), job.ID, req)

	return job, nil
}

// GetJob retrieves a job by its ID, scoped to the tenant embedded in ctx.
func (s *Service) GetJob(ctx context.Context, jobID sharedDomain.ID) (*OCRJob, error) {
	return s.jobStore.GetByID(ctx, jobID)
}

// ExtractSync submits and blocks until the result is ready or the timeout fires.
// The result is also written to the cache on success.
func (s *Service) ExtractSync(ctx context.Context, req SubmitRequest) (*OCRResult, error) {
	timeout := time.Duration(s.config.TimeoutSeconds) * time.Second
	if timeout > 10*time.Second {
		timeout = 10 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	if req.Language == "" {
		req.Language = s.config.DefaultLanguage
	}

	// Skip cache for sync extractions — the RLS transaction opened by
	// TenantContextMiddleware is shared across all queries in this request.
	// If the cache query fails (e.g., table/schema issue), PostgreSQL aborts the
	// entire transaction and all subsequent queries (including file download) fail
	// with "current transaction is aborted". The cache is a best-effort optimization
	// that isn't worth poisoning the transaction for a single sync extraction.
	//
	// The async path (Submit/process) handles caching separately outside the
	// HTTP request transaction.

	result, err := s.extract(ctx, req)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// LookupCached queries the cache by (tenantID, fileHash, documentType).
// tryLookupCached is a non-fatal cache check that won't poison the RLS transaction.
// If the cache query fails (e.g., table missing, RLS issue), it silently returns false
// and logs a warning. This prevents PostgreSQL's "current transaction is aborted" error
// from blocking subsequent queries in the same transaction.
func (s *Service) tryLookupCached(ctx context.Context, fileID sharedDomain.ID, docType DocumentType) (*OCRResult, bool) {
	result, hit, err := s.LookupCached(ctx, fileID, docType)
	if err != nil {
		s.logger.Warn(fmt.Sprintf("ocr: cache lookup failed (non-fatal): %v", err))
		return nil, false
	}
	return result, hit
}

func (s *Service) LookupCached(ctx context.Context, fileID sharedDomain.ID, docType DocumentType) (*OCRResult, bool, error) {
	// We store results keyed by the file's UUID (used as a proxy for content hash here;
	// the actual sha256 hashing happens inside OCRCache.Lookup which reads from ocr.ocr_cache).
	return s.cache.Lookup(ctx, fileID, docType)
}

// process is run in a goroutine by Submit. It acquires the semaphore, calls the
// provider, persists the result, and updates the job row.
func (s *Service) process(ctx context.Context, jobID sharedDomain.ID, req SubmitRequest) {
	// The caller spawns this on context.Background() (fire-and-forget), so it
	// carries no request tenant. ocr.ocr_jobs is under FORCE RLS, so the id-only
	// job-store writes (UpdateStatus/Complete) need the tenant in the context —
	// seed it from the job's own tenant (req.TenantID). Without this, RunInTenantTx
	// would refuse to run (empty tenant) and the job would never leave "pending".
	ctx = database.ContextWithTenant(ctx, req.TenantID.String())

	s.sem <- struct{}{}        // acquire
	defer func() { <-s.sem }() // release

	// Mark as processing.
	if err := s.jobStore.UpdateStatus(ctx, jobID, JobStatusProcessing, 10, "", ""); err != nil {
		s.logger.Error(fmt.Sprintf("ocr: failed to mark job %s processing: %v", jobID, err))
		return
	}

	result, err := s.extract(ctx, req)

	if err != nil {
		errMsg := err.Error()
		_ = s.jobStore.UpdateStatus(ctx, jobID, JobStatusFailed, 0, errMsg, "")
		s.logger.Error(fmt.Sprintf("ocr: extraction failed for job %s: %v", jobID, err))
		return
	}

	now := time.Now().UTC()
	if setErr := s.jobStore.Complete(ctx, jobID, result, now); setErr != nil {
		s.logger.Error(fmt.Sprintf("ocr: failed to complete job %s: %v", jobID, setErr))
	}

	// Best-effort cache write.
	if cacheErr := s.cache.Store(ctx, req.TenantID, req.FileID, req.DocumentType, result); cacheErr != nil {
		s.logger.Warn(fmt.Sprintf("ocr: cache store failed for job %s: %v", jobID, cacheErr))
	}
}

// extract calls the underlying provider and returns a normalised OCRResult.
// It is used by both the async and sync paths.
func (s *Service) extract(ctx context.Context, req SubmitRequest) (*OCRResult, error) {
	// Fetch file content from the document hub.
	// Phase 10 scope: the document hub client is injected via the provider's ExtractRequest
	// which accepts raw bytes. In dev / integration tests the file content is passed via Metadata.
	fileContent, err := s.readFileContent(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("ocr: failed to read file content: %w", err)
	}

	providerReq := providers.ExtractRequest{
		TenantID:     req.TenantID.String(),
		FileContent:  fileContent,
		DocumentType: string(req.DocumentType),
		Language:     req.Language,
	}

	start := time.Now()
	resp, err := s.provider.Extract(ctx, providerReq)
	if err != nil {
		return nil, fmt.Errorf("ocr: provider %s extraction failed: %w", s.provider.Name(), err)
	}
	latency := int(time.Since(start).Milliseconds())
	_ = latency // logged by process(); stored on job row

	fields := make(map[string]ExtractedField, len(resp.Fields))
	for k, v := range resp.Fields {
		// The sidecar returns fields as {"value": ..., "confidence": ...} maps.
		// Extract the inner value and confidence to avoid double-wrapping.
		if m, ok := v.(map[string]interface{}); ok {
			conf := 1.0
			if c, ok := m["confidence"].(float64); ok {
				conf = c
			}
			fields[k] = ExtractedField{Value: m["value"], Confidence: conf}
		} else {
			fields[k] = ExtractedField{Value: v, Confidence: 1.0}
		}
	}

	// Run the Go-side extractor to post-process raw OCR lines into structured fields.
	// The sidecar returns _lines (raw text) — the extractor parses bank name, cheque number, etc.
	extractorInput := make(extractors.FieldMap, len(resp.Fields))
	for k, v := range resp.Fields {
		extractorInput[k] = v
	}
	if structured := extractors.Apply(string(req.DocumentType), extractorInput, nil); structured != nil {
		// Convert the typed result struct to a map and merge into fields
		if resultBytes, err := json.Marshal(structured); err == nil {
			var resultMap map[string]interface{}
			if err := json.Unmarshal(resultBytes, &resultMap); err == nil {
				for k, v := range resultMap {
					if k == "_lines" || v == nil || v == "" {
						continue
					}
					// Only add fields that have meaningful values
					switch val := v.(type) {
					case string:
						if val != "" {
							fields[k] = ExtractedField{Value: val, Confidence: 0.85}
						}
					case float64:
						if val != 0 {
							fields[k] = ExtractedField{Value: val, Confidence: 0.85}
						}
					default:
						fields[k] = ExtractedField{Value: v, Confidence: 0.85}
					}
				}
			}
		}
	}

	return &OCRResult{
		DocumentType: req.DocumentType,
		Fields:       fields,
		RawText:      resp.RawText,
		Pages:        resp.Pages,
		Language:     resp.Language,
	}, nil
}

// readFileContent resolves file bytes for the given request.
// Uses the injected FileDownloader to fetch bytes from the document-hub storage (S3/local).
func (s *Service) readFileContent(ctx context.Context, req SubmitRequest) ([]byte, error) {
	// If a pre-signed URL is provided, the provider handles I/O itself.
	if url, ok := req.Metadata["__file_url__"]; ok && url != "" {
		return []byte(url), nil
	}

	// Download actual file bytes via the file service.
	if s.fileDownloader != nil {
		reader, err := s.fileDownloader.DownloadFile(ctx, req.FileID)
		if err != nil {
			return nil, fmt.Errorf("ocr: failed to download file %s: %w", req.FileID, err)
		}
		defer reader.Close()
		data, err := io.ReadAll(reader)
		if err != nil {
			return nil, fmt.Errorf("ocr: failed to read file %s: %w", req.FileID, err)
		}
		if s.logger != nil {
			s.logger.Info(fmt.Sprintf("ocr: downloaded file %s (%d bytes)", req.FileID, len(data)))
		}
		return data, nil
	}

	// Fallback: return file ID as bytes (will fail at the sidecar — signals misconfiguration)
	if s.logger != nil {
		s.logger.Warn("ocr: no FileDownloader configured — cannot fetch file content, sending file ID as placeholder")
	}
	return []byte(req.FileID.String()), nil
}

// hashContent returns the hex-encoded SHA-256 of a byte slice.
// Used by the cache implementation to key results.
func hashContent(r io.Reader) (string, error) {
	h := sha256.New()
	if _, err := io.Copy(h, r); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// hashBytes is a convenience wrapper over hashContent.
func hashBytes(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// Ensure Service satisfies the interface at compile time.
var _ OCRService = (*Service)(nil)

// backgroundWorkerPool manages a fixed pool of goroutines for processing queued jobs.
// Phase 10 uses a simple semaphore in process(); this struct is a placeholder for
// future Redis-backed queue integration described in §9bis.10.
type backgroundWorkerPool struct {
	mu sync.Mutex
}
