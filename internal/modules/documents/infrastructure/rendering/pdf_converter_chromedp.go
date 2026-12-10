package rendering

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"

	"maagi/internal/shared/domain"
)

// ChromeDPPDFConverter converts HTML to PDF using ChromeDP
type ChromeDPPDFConverter struct {
	logger domain.Logger
	gate   *RenderGate
}

// NewChromeDPPDFConverter creates a new ChromeDP-based PDF converter. Every
// render goes through the process-wide render gate (PDF_RENDER_CONCURRENCY).
func NewChromeDPPDFConverter(logger domain.Logger) (*ChromeDPPDFConverter, error) {
	return &ChromeDPPDFConverter{
		logger: logger,
		gate:   ProcessRenderGate(),
	}, nil
}

// GeneratePDF converts HTML to PDF using Chrome/Chromium, once a render slot is
// free (see RenderGate).
func (c *ChromeDPPDFConverter) GeneratePDF(ctx context.Context, html string, options PDFGenerationOptions) ([]byte, error) {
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

	startTime := time.Now()
	pdfBytes, err := c.render(ctx, html, options)
	pdfRenderDurationSeconds.WithLabelValues(mode).Observe(time.Since(startTime).Seconds())
	if err != nil {
		pdfRenderFailuresTotal.WithLabelValues(mode, "error").Inc()
	}
	return pdfBytes, err
}

// render starts a Chromium, prints the HTML to PDF and stops it.
func (c *ChromeDPPDFConverter) render(ctx context.Context, html string, options PDFGenerationOptions) ([]byte, error) {
	startTime := time.Now()

	// Create Chrome context with timeout
	execCtx, cancel := context.WithTimeout(ctx, options.Timeout)
	defer cancel()

	// Create a new browser context
	allocCtx, allocCancel := chromedp.NewExecAllocator(execCtx,
		append(chromedp.DefaultExecAllocatorOptions[:],
			chromedp.Flag("headless", true),
			chromedp.Flag("disable-gpu", true),
			chromedp.Flag("no-sandbox", true),
			chromedp.Flag("disable-dev-shm-usage", true),
		)...,
	)
	defer allocCancel()

	chromeCtx, chromeCancel := chromedp.NewContext(allocCtx)
	defer chromeCancel()

	// Convert options to Chrome PDF parameters
	pdfParams := c.buildPDFParams(options)

	var pdfBytes []byte

	// Navigate to base64 data URL with HTML content and generate PDF
	err := chromedp.Run(chromeCtx,
		chromedp.Navigate("data:text/html;charset=utf-8;base64,"+base64.StdEncoding.EncodeToString([]byte(html))),
		chromedp.ActionFunc(func(ctx context.Context) error {
			buf, _, err := pdfParams.Do(ctx)
			if err != nil {
				return err
			}
			pdfBytes = buf
			return nil
		}),
	)

	if err != nil {
		return nil, fmt.Errorf("failed to generate PDF with ChromeDP: %w", err)
	}

	c.logger.Info("PDF generated successfully",
		domain.Field{Key: "duration_ms", Value: time.Since(startTime).Milliseconds()},
		domain.Field{Key: "size_bytes", Value: len(pdfBytes)},
	)

	return pdfBytes, nil
}

// buildPDFParams builds Chrome PDF parameters from options
func (c *ChromeDPPDFConverter) buildPDFParams(options PDFGenerationOptions) *page.PrintToPDFParams {
	params := page.PrintToPDF()

	// Set page size
	switch options.PageSize {
	case "A4":
		params = params.WithPaperWidth(8.27).WithPaperHeight(11.69) // A4: 210×297mm
	case "A5":
		params = params.WithPaperWidth(5.83).WithPaperHeight(8.27) // A5: 148×210mm
	case "Letter":
		params = params.WithPaperWidth(8.5).WithPaperHeight(11) // Letter in inches
	case "Legal":
		params = params.WithPaperWidth(8.5).WithPaperHeight(14) // Legal in inches
	default:
		params = params.WithPaperWidth(8.27).WithPaperHeight(11.69) // Default to A4
	}

	// Set orientation
	landscape := options.Orientation == "landscape"
	params = params.WithLandscape(landscape)

	// Set margins (convert from mm to inches: 1mm = 0.0393701 inches)
	topMargin := c.parseMargin(options.MarginTop)
	rightMargin := c.parseMargin(options.MarginRight)
	bottomMargin := c.parseMargin(options.MarginBottom)
	leftMargin := c.parseMargin(options.MarginLeft)

	params = params.
		WithMarginTop(topMargin).
		WithMarginRight(rightMargin).
		WithMarginBottom(bottomMargin).
		WithMarginLeft(leftMargin)

	// Enable background graphics
	params = params.WithPrintBackground(true)

	// Set display header/footer to false for cleaner output
	params = params.WithDisplayHeaderFooter(false)

	return params
}

// parseMargin parses margin string (e.g., "10mm", "0.5in") to inches
func (c *ChromeDPPDFConverter) parseMargin(margin string) float64 {
	if margin == "" {
		return 0.39 // Default 10mm in inches
	}

	// Simple parsing - convert mm to inches
	// For production, you might want more robust parsing
	var value float64
	var unit string
	fmt.Sscanf(margin, "%f%s", &value, &unit)

	switch unit {
	case "mm":
		return value * 0.0393701
	case "in":
		return value
	case "cm":
		return value * 0.393701
	default:
		return 0.39 // Default 10mm
	}
}

// ValidatePDF validates the generated PDF
func (c *ChromeDPPDFConverter) ValidatePDF(pdfBytes []byte) error {
	if len(pdfBytes) == 0 {
		return fmt.Errorf("PDF is empty")
	}

	// Check PDF magic number (%PDF)
	if len(pdfBytes) < 4 || string(pdfBytes[:4]) != "%PDF" {
		return fmt.Errorf("invalid PDF format: missing magic number")
	}

	// Check minimum size (should be at least a few KB for a valid PDF)
	if len(pdfBytes) < 1024 {
		return fmt.Errorf("PDF is too small (probably corrupted)")
	}

	return nil
}

// Cleanup performs any necessary cleanup
func (c *ChromeDPPDFConverter) Cleanup() error {
	// ChromeDP handles cleanup automatically
	return nil
}
