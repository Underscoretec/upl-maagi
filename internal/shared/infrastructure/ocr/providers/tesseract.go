package providers

import (
	"context"
	"fmt"
)

// TesseractProvider is a fallback stub that returns an error indicating Tesseract
// is unavailable without the sidecar. It satisfies the OCRProvider interface so
// the service can compile and the caller receives a clear, actionable error rather
// than a panic.
//
// Phase 10 scope: Tesseract is listed in §9bis.10 as an always-on last-resort
// fallback. A full gosseract CGo binding is deferred to a follow-up because it
// requires libTesseract headers to be present at build time, which adds build
// complexity and is not needed while the self-hosted sidecar is the primary path.
//
// To enable: replace this stub with a gosseract-based implementation and wire it
// into the provider chain in the bootstrap module as a secondary fallback.
type TesseractProvider struct{}

// NewTesseractProvider creates the stub provider.
func NewTesseractProvider() *TesseractProvider { return &TesseractProvider{} }

// Name returns the stable identifier for logs and metrics.
func (p *TesseractProvider) Name() string { return "tesseract" }

// Extract always returns an error; the service treats this as "provider unavailable".
// The OCR service will surface a graceful degradation message to the caller — the
// UI remains fully functional in manual-entry mode.
func (p *TesseractProvider) Extract(_ context.Context, _ ExtractRequest) (*ExtractResponse, error) {
	return nil, fmt.Errorf(
		"tesseract: OCR unavailable — the self-hosted sidecar (maagi-ocr) is not running. " +
			"Start it with `make ocr-up` and retry. Falling back to manual entry.",
	)
}

// HealthCheck always fails — Tesseract requires the CGo binding not present in Phase 10.
func (p *TesseractProvider) HealthCheck(_ context.Context) error {
	return fmt.Errorf("tesseract: stub provider — sidecar required for OCR operations")
}

// compile-time interface check.
var _ OCRProvider = (*TesseractProvider)(nil)
