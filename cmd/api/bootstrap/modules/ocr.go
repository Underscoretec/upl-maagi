package modules

import (
	"context"

	"maagi/cmd/api/bootstrap"
	"maagi/internal/shared/config"
	ocr "maagi/internal/shared/infrastructure/ocr"
	ocrHTTP "maagi/internal/shared/infrastructure/ocr/http"
	ocrProviders "maagi/internal/shared/infrastructure/ocr/providers"
	ocrRoutes "maagi/internal/shared/infrastructure/ocr/routes"
)

// OCRModule — Phase 10 generic OCR capability initialization.
// Following the Hybrid Modular Bootstrapping pattern.
//
// Responsibilities:
//   - Instantiate the OCR job store + cache backed by ocr.ocr_jobs / ocr.ocr_cache
//   - Instantiate the self-hosted HTTP provider pointing at the maagi-ocr sidecar
//   - Instantiate the OCRService
//   - Instantiate the OCRHandler
//   - Register HTTP routes under /api/v1/ocr
//
// Resource budget (production VPS 4 vCPU / 8 GB total):
//   - MaxConcurrentRequests = 2 (tight — forces queueing on bursts)
//   - Sidecar container: 1.5 CPU / 1.5 GB RAM limit (defined in docker-compose.production-infra.yml)
//   - TrOCR handwriting model disabled by default — tenant opt-in if the box can spare it
type OCRModule struct {
	service *ocr.Service
	handler *ocrHTTP.Handler
}

// NewOCRModule creates a new OCR module.
func NewOCRModule() *OCRModule {
	return &OCRModule{}
}

// Name returns the module name for logging.
func (m *OCRModule) Name() string {
	return "OCR"
}

// Startup initializes the OCR module.
//
// The service runs as a thin orchestration layer on top of:
//   - ocr.ocr_jobs table (via GORMJobStore)
//   - ocr.ocr_cache table (via GORMCache)
//   - maagi-ocr sidecar (via SelfHostedHTTPProvider, URL from OCR_SIDECAR_URL env var)
//
// If the sidecar is unreachable at startup we still register the routes — every
// extraction request will then fail with the provider error, which is surfaced
// to the client as a 503 by the handler. This matches the "graceful degradation"
// principle from the proposal: OCR is a UX accelerator, never on the critical path.
func (m *OCRModule) Startup(ctx context.Context, app *bootstrap.Application) error {
	app.Logger.Info("Starting OCR module...")

	// === Phase 1: Storage (jobs + cache) ===
	jobStore := ocr.NewJobStore(app.PilotPgxPool)
	cache := ocr.NewCache(app.PilotPgxPool, 365) // 365-day TTL per proposal §9bis.1

	// === Phase 2: Provider ===
	// Self-hosted HTTP provider reads OCR_SIDECAR_URL from the environment.
	// Dev default: http://maagi-ocr-dev:8000. Prod: http://maagi-ocr:8000.
	// Timeout is tight (30s) because the sidecar should serve typed receipts
	// in 1–3 seconds; anything slower indicates model-load or queue pressure.
	provider := ocrProviders.NewSelfHostedHTTPProvider(30)

	// === Phase 3: Service ===
	// Config defaults fit the 4vCPU / 8GB production VPS envelope:
	//   MaxConcurrentRequests = 2 (queue anything beyond)
	//   DefaultLanguage        = "fr" (MAAGI primary market)
	//   TimeoutSeconds         = 30
	//   CacheTTLDays           = 365
	m.service = ocr.NewService(jobStore, cache, provider, app.Logger, ocr.Config{
		DefaultLanguage:       "fr",
		MaxConcurrentRequests: 2,
		CacheTTLDays:          365,
		TimeoutSeconds:        30,
	})

	// === Phase 4: Handler ===
	// Read ocr_enabled from the shared feature flags so the flag is honoured per-request.
	flags := config.GetGlobalFlags()
	ocrEnabled := flags.IsOCREnabled()
	m.handler = ocrHTTP.NewHandler(m.service, app.Logger, ocrEnabled)

	// === Phase 5: Wire file downloader (if file service is available) ===
	// The file service may not be registered yet at Startup time (documents module
	// starts later). Use WireFileDownloader() from main.go after all modules are up.
	app.Logger.Info("  - OCR service initialized (provider: selfhosted_http, concurrency: 2, ocr_enabled: " + boolStr(ocrEnabled) + ")")
	return nil
}

// WireFileDownloader connects the file download service to the OCR service.
// Call this after the documents/files module has been initialized.
func (m *OCRModule) WireFileDownloader(fd ocr.FileDownloader) {
	if m.service != nil && fd != nil {
		m.service.WithFileDownloader(fd)
	}
}

// RegisterRoutes wires the OCR endpoints into the /api/v1 group.
func (m *OCRModule) RegisterRoutes(app *bootstrap.Application) error {
	if m.handler == nil {
		app.Logger.Warn("OCR module: handler not initialized, skipping route registration")
		return nil
	}
	ocrRoutes.RegisterOCRRoutes(app.Router.Group("/api/v1"), m.handler)
	app.Logger.Info("  - OCR routes registered under /api/v1/ocr")
	return nil
}

// Shutdown is a no-op for OCR — the HTTP provider has no persistent connections
// to clean up and the background job goroutines exit with the main process.
func (m *OCRModule) Shutdown(ctx context.Context, app *bootstrap.Application) error {
	return nil
}

func boolStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}
