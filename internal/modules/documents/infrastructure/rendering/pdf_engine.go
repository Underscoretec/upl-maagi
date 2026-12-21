package rendering

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"maagi/internal/shared/domain"
)

// PDFEngine turns rendered HTML into a PDF. Two implementations: Chromium in
// the API process (ChromeDPPDFConverter, the default until the switch) and
// WeasyPrint in the maagi-pdf-renderer container (WeasyPrintPDFConverter).
type PDFEngine interface {
	GeneratePDF(ctx context.Context, html string, options PDFGenerationOptions) ([]byte, error)
	ValidatePDF(pdfBytes []byte) error
	Cleanup() error
}

var (
	_ PDFEngine = (*ChromeDPPDFConverter)(nil)
	_ PDFEngine = (*WeasyPrintPDFConverter)(nil)
)

// PDF_RENDERER values.
const (
	PDFRendererChromium   = "chromedp"
	PDFRendererWeasyPrint = "weasyprint"
)

// PDFRendererConfig is the HTML-to-PDF engine choice and the renderer
// container's address (env PDF_RENDERER, PDF_RENDERER_URL, PDF_RENDERER_TOKEN,
// PDF_RENDERER_TIMEOUT).
type PDFRendererConfig struct {
	Engine  string
	URL     string
	Token   string
	Timeout time.Duration
}

// PDFRendererConfigFromEnv reads the configuration; the engine defaults to
// Chromium.
func PDFRendererConfigFromEnv() PDFRendererConfig {
	cfg := PDFRendererConfig{
		Engine: strings.ToLower(strings.TrimSpace(os.Getenv("PDF_RENDERER"))),
		URL:    strings.TrimSpace(os.Getenv("PDF_RENDERER_URL")),
		Token:  strings.TrimSpace(os.Getenv("PDF_RENDERER_TOKEN")),
	}
	if cfg.Engine == "" {
		cfg.Engine = PDFRendererChromium
	}
	if d, err := time.ParseDuration(os.Getenv("PDF_RENDERER_TIMEOUT")); err == nil && d > 0 {
		cfg.Timeout = d
	}
	return cfg
}

// NewPDFEngine creates the configured engine. An unknown engine, or WeasyPrint
// without the renderer's address and token, is an error: the API must not
// start believing it can produce documents it can't.
func NewPDFEngine(cfg PDFRendererConfig, logger domain.Logger) (PDFEngine, error) {
	switch cfg.Engine {
	case PDFRendererChromium:
		return NewChromeDPPDFConverter(logger)
	case PDFRendererWeasyPrint:
		client, err := NewPDFRendererClient(PDFRendererClientConfig{BaseURL: cfg.URL, Token: cfg.Token, Timeout: cfg.Timeout})
		if err != nil {
			return nil, err
		}
		return NewWeasyPrintPDFConverter(client, logger), nil
	default:
		return nil, fmt.Errorf("PDF_RENDERER=%q: expected %q or %q", cfg.Engine, PDFRendererChromium, PDFRendererWeasyPrint)
	}
}

// WeasyPrintPDFConverter renders HTML in the maagi-pdf-renderer container.
type WeasyPrintPDFConverter struct {
	client *PDFRendererClient
	logger domain.Logger
	gate   *RenderGate
}

// NewWeasyPrintPDFConverter creates the converter. Renders go through the
// process-wide render gate (PDF_RENDER_CONCURRENCY), sized like the renderer's
// worker pool, so excess work waits in the job queue rather than at the
// renderer.
func NewWeasyPrintPDFConverter(client *PDFRendererClient, logger domain.Logger) *WeasyPrintPDFConverter {
	return &WeasyPrintPDFConverter{client: client, logger: logger, gate: ProcessRenderGate()}
}

// GeneratePDF renders the HTML with WeasyPrint.
func (c *WeasyPrintPDFConverter) GeneratePDF(ctx context.Context, html string, options PDFGenerationOptions) ([]byte, error) {
	mode := renderMode(IsBulkRender(ctx))
	waitStart := time.Now()
	release, err := c.gate.Acquire(ctx)
	pdfRenderWaitSeconds.WithLabelValues(mode).Observe(time.Since(waitStart).Seconds())
	if err != nil {
		reason := "timeout"
		if errors.Is(err, ErrRenderBusy) {
			reason = "busy"
		}
		pdfRenderFailuresTotal.WithLabelValues(mode, reason).Inc()
		return nil, err
	}
	defer release()

	start := time.Now()
	pdf, err := c.client.RenderHTML(ctx, html, HTMLRenderOptions{
		PageSize:     options.PageSize,
		Orientation:  options.Orientation,
		MarginTop:    options.MarginTop,
		MarginRight:  options.MarginRight,
		MarginBottom: options.MarginBottom,
		MarginLeft:   options.MarginLeft,
	}, nil)
	pdfRenderDurationSeconds.WithLabelValues(mode).Observe(time.Since(start).Seconds())
	if err != nil {
		reason := "error"
		var rerr *RendererError
		if errors.As(err, &rerr) && !rerr.Retryable {
			reason = "refused"
		}
		pdfRenderFailuresTotal.WithLabelValues(mode, reason).Inc()
		return nil, err
	}
	return pdf, nil
}

// ValidatePDF checks the bytes are a PDF.
func (c *WeasyPrintPDFConverter) ValidatePDF(pdfBytes []byte) error {
	if !bytes.HasPrefix(pdfBytes, []byte("%PDF-")) {
		return errors.New("not a PDF")
	}
	return nil
}

// Cleanup has nothing to release.
func (c *WeasyPrintPDFConverter) Cleanup() error { return nil }
