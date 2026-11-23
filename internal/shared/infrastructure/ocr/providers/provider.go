// Package providers defines the OCRProvider interface and the concrete implementations
// that wrap external extraction backends (self-hosted PaddleOCR sidecar, Tesseract stub,
// and optional paid cloud providers behind feature flags).
//
// Business logic never imports a concrete provider — it depends only on OCRService.
// Swapping backends is a config change, never a code change.
package providers

import "context"

// OCRProvider is the low-level extraction interface. Each backend (PaddleOCR sidecar,
// Tesseract, Google Vision, etc.) implements this interface.
type OCRProvider interface {
	// Name returns a short, stable identifier used in job logs and metrics.
	// Examples: "selfhosted_paddleocr", "tesseract", "google_vision".
	Name() string

	// Extract sends the file to the backend and returns raw extraction output.
	// The caller is responsible for applying document-type-specific post-processing
	// (see extractors/) to convert the generic Fields map into a typed result struct.
	Extract(ctx context.Context, req ExtractRequest) (*ExtractResponse, error)

	// HealthCheck verifies the provider is reachable. Called on startup and by
	// the /health endpoint to gate request routing.
	HealthCheck(ctx context.Context) error
}

// ExtractRequest carries everything the provider needs to process one document.
type ExtractRequest struct {
	TenantID     string // for audit and per-provider logging
	FileContent  []byte // raw bytes of the document (image or PDF)
	DocumentType string // matches DocumentType enum values in the parent package
	Language     string // "fr" | "en" — hints to the provider for multilingual accuracy
}

// ExtractResponse is the normalised output from any provider.
// Fields is a map of field name → raw extracted value; confidence is not always
// available from every provider and defaults to 1.0 when absent.
type ExtractResponse struct {
	Fields    map[string]interface{} `json:"fields"`
	RawText   string                 `json:"raw_text"`
	Provider  string                 `json:"provider"`
	Pages     int                    `json:"pages"`
	Language  string                 `json:"language"`
	LatencyMS int                    `json:"latency_ms"`
}
