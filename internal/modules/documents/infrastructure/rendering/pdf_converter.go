package rendering

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"maagi/internal/shared/domain"
)

// PDFGenerationOptions contains options for PDF generation
type PDFGenerationOptions struct {
	PageSize         string // "A4", "Letter", "Legal"
	Orientation      string // "portrait", "landscape"
	MarginTop        string // "10mm", "0.5in"
	MarginRight      string
	MarginBottom     string
	MarginLeft       string
	EnableJavaScript bool
	EnableImages     bool
	Quality          int // 1-100
	DPI              int // Default 300
	Timeout          time.Duration
}

// DefaultPDFOptions returns default PDF generation options
func DefaultPDFOptions() PDFGenerationOptions {
	return PDFGenerationOptions{
		PageSize:         "A4",
		Orientation:      "portrait",
		MarginTop:        "10mm",
		MarginRight:      "10mm",
		MarginBottom:     "10mm",
		MarginLeft:       "10mm",
		EnableJavaScript: false,
		EnableImages:     true,
		Quality:          90,
		DPI:              300,
		Timeout:          30 * time.Second,
	}
}

// PDFConverter converts HTML to PDF
type PDFConverter struct {
	wkhtmltopdfPath string
	tempDir         string
	logger          domain.Logger
}

// NewPDFConverter creates a new PDF converter
func NewPDFConverter(logger domain.Logger) (*PDFConverter, error) {
	// Find wkhtmltopdf executable
	wkhtmltopdfPath, err := exec.LookPath("wkhtmltopdf")
	if err != nil {
		return nil, fmt.Errorf("wkhtmltopdf not found in PATH. Please install wkhtmltopdf: %w", err)
	}

	// Create temp directory for intermediate files
	tempDir := filepath.Join(os.TempDir(), "maagi-pdf-generation")
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create temp directory: %w", err)
	}

	return &PDFConverter{
		wkhtmltopdfPath: wkhtmltopdfPath,
		tempDir:         tempDir,
		logger:          logger,
	}, nil
}

// GeneratePDF converts HTML to PDF
func (c *PDFConverter) GeneratePDF(ctx context.Context, html string, options PDFGenerationOptions) ([]byte, error) {
	startTime := time.Now()

	// Create temporary HTML file
	htmlFile, err := c.createTempFile("input-*.html", html)
	if err != nil {
		return nil, fmt.Errorf("failed to create temp HTML file: %w", err)
	}
	defer os.Remove(htmlFile)

	// Create temporary PDF file
	pdfFile := filepath.Join(c.tempDir, fmt.Sprintf("output-%d.pdf", time.Now().UnixNano()))
	defer os.Remove(pdfFile)

	// Build wkhtmltopdf command
	args := c.buildWkhtmltopdfArgs(htmlFile, pdfFile, options)

	// Execute wkhtmltopdf with timeout
	execCtx, cancel := context.WithTimeout(ctx, options.Timeout)
	defer cancel()

	cmd := exec.CommandContext(execCtx, c.wkhtmltopdfPath, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	c.logger.Info("Generating PDF",
		domain.Field{Key: "html_size", Value: len(html)},
		domain.Field{Key: "page_size", Value: options.PageSize},
		domain.Field{Key: "orientation", Value: options.Orientation},
	)

	if err := cmd.Run(); err != nil {
		c.logger.Error("PDF generation failed",
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "stderr", Value: stderr.String()},
		)
		return nil, fmt.Errorf("wkhtmltopdf execution failed: %w (stderr: %s)", err, stderr.String())
	}

	// Read generated PDF
	pdfBytes, err := os.ReadFile(pdfFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read generated PDF: %w", err)
	}

	duration := time.Since(startTime)
	c.logger.Info("PDF generated successfully",
		domain.Field{Key: "pdf_size", Value: len(pdfBytes)},
		domain.Field{Key: "duration_ms", Value: duration.Milliseconds()},
	)

	return pdfBytes, nil
}

// GeneratePDFToFile converts HTML to PDF and saves to file
func (c *PDFConverter) GeneratePDFToFile(ctx context.Context, html string, outputPath string, options PDFGenerationOptions) error {
	// Create temporary HTML file
	htmlFile, err := c.createTempFile("input-*.html", html)
	if err != nil {
		return fmt.Errorf("failed to create temp HTML file: %w", err)
	}
	defer os.Remove(htmlFile)

	// Build wkhtmltopdf command
	args := c.buildWkhtmltopdfArgs(htmlFile, outputPath, options)

	// Execute wkhtmltopdf with timeout
	execCtx, cancel := context.WithTimeout(ctx, options.Timeout)
	defer cancel()

	cmd := exec.CommandContext(execCtx, c.wkhtmltopdfPath, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		c.logger.Error("PDF generation to file failed",
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "output_path", Value: outputPath},
			domain.Field{Key: "stderr", Value: stderr.String()},
		)
		return fmt.Errorf("wkhtmltopdf execution failed: %w", err)
	}

	return nil
}

// buildWkhtmltopdfArgs builds command line arguments for wkhtmltopdf
func (c *PDFConverter) buildWkhtmltopdfArgs(inputFile, outputFile string, options PDFGenerationOptions) []string {
	args := []string{
		// Page options
		"--page-size", options.PageSize,
		"--orientation", options.Orientation,

		// Margins
		"--margin-top", options.MarginTop,
		"--margin-right", options.MarginRight,
		"--margin-bottom", options.MarginBottom,
		"--margin-left", options.MarginLeft,

		// Quality
		"--dpi", fmt.Sprintf("%d", options.DPI),
		"--image-quality", fmt.Sprintf("%d", options.Quality),

		// Disable smart shrinking (preserve exact sizing)
		"--disable-smart-shrinking",

		// Encoding
		"--encoding", "UTF-8",

		// Print media type (use print CSS)
		"--print-media-type",
	}

	// JavaScript
	if options.EnableJavaScript {
		args = append(args, "--enable-javascript")
	} else {
		args = append(args, "--disable-javascript")
	}

	// Images
	if options.EnableImages {
		args = append(args, "--enable-local-file-access")
		args = append(args, "--images")
	} else {
		args = append(args, "--no-images")
	}

	// Quiet mode (suppress warnings)
	args = append(args, "--quiet")

	// Input and output files
	args = append(args, inputFile, outputFile)

	return args
}

// createTempFile creates a temporary file with content
func (c *PDFConverter) createTempFile(pattern string, content string) (string, error) {
	file, err := os.CreateTemp(c.tempDir, pattern)
	if err != nil {
		return "", err
	}
	defer file.Close()

	if _, err := file.WriteString(content); err != nil {
		os.Remove(file.Name())
		return "", err
	}

	return file.Name(), nil
}

// Cleanup removes temporary files
func (c *PDFConverter) Cleanup() error {
	return os.RemoveAll(c.tempDir)
}

// ValidatePDF validates if the generated PDF is valid
func (c *PDFConverter) ValidatePDF(pdfBytes []byte) error {
	// Check minimum PDF size
	if len(pdfBytes) < 100 {
		return fmt.Errorf("PDF too small, likely corrupted")
	}

	// Check PDF header
	if len(pdfBytes) < 5 || string(pdfBytes[:5]) != "%PDF-" {
		return fmt.Errorf("invalid PDF header")
	}

	// Check PDF trailer
	trailer := string(pdfBytes[len(pdfBytes)-10:])
	if !bytes.Contains([]byte(trailer), []byte("%%EOF")) {
		return fmt.Errorf("invalid PDF trailer")
	}

	return nil
}

// ChromeDPConverter provides an alternative PDF converter using Chrome/Chromium
// This is more resource-intensive but handles modern CSS better
type ChromeDPConverter struct {
	chromePath string
	tempDir    string
	logger     domain.Logger
}

// NewChromeDPConverter creates a new Chrome-based PDF converter
func NewChromeDPConverter(logger domain.Logger) (*ChromeDPConverter, error) {
	// Find Chrome/Chromium executable
	chromePaths := []string{
		"google-chrome",
		"chromium",
		"chromium-browser",
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
		"/usr/bin/google-chrome",
		"/usr/bin/chromium",
	}

	var chromePath string
	for _, path := range chromePaths {
		if _, err := exec.LookPath(path); err == nil {
			chromePath = path
			break
		}
		if _, err := os.Stat(path); err == nil {
			chromePath = path
			break
		}
	}

	if chromePath == "" {
		return nil, fmt.Errorf("Chrome/Chromium not found. Please install Chrome or Chromium")
	}

	// Create temp directory
	tempDir := filepath.Join(os.TempDir(), "maagi-chromedp-pdf")
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create temp directory: %w", err)
	}

	return &ChromeDPConverter{
		chromePath: chromePath,
		tempDir:    tempDir,
		logger:     logger,
	}, nil
}

// GeneratePDF converts HTML to PDF using Chrome headless
func (c *ChromeDPConverter) GeneratePDF(ctx context.Context, html string, options PDFGenerationOptions) ([]byte, error) {
	// Create temporary HTML file
	htmlFile := filepath.Join(c.tempDir, fmt.Sprintf("input-%d.html", time.Now().UnixNano()))
	if err := os.WriteFile(htmlFile, []byte(html), 0644); err != nil {
		return nil, fmt.Errorf("failed to write HTML file: %w", err)
	}
	defer os.Remove(htmlFile)

	// Create temporary PDF file
	pdfFile := filepath.Join(c.tempDir, fmt.Sprintf("output-%d.pdf", time.Now().UnixNano()))
	defer os.Remove(pdfFile)

	// Build Chrome headless command
	args := []string{
		"--headless",
		"--disable-gpu",
		"--no-sandbox",
		"--print-to-pdf=" + pdfFile,
		"--print-to-pdf-no-header",
		fmt.Sprintf("--virtual-time-budget=%d", int(options.Timeout.Milliseconds())),
		"file://" + htmlFile,
	}

	// Execute Chrome with timeout
	execCtx, cancel := context.WithTimeout(ctx, options.Timeout)
	defer cancel()

	cmd := exec.CommandContext(execCtx, c.chromePath, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		c.logger.Error("Chrome PDF generation failed",
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "stderr", Value: stderr.String()},
		)
		return nil, fmt.Errorf("Chrome execution failed: %w", err)
	}

	// Read generated PDF
	pdfBytes, err := os.ReadFile(pdfFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read generated PDF: %w", err)
	}

	c.logger.Info("PDF generated with Chrome",
		domain.Field{Key: "pdf_size", Value: len(pdfBytes)},
	)

	return pdfBytes, nil
}

// Cleanup removes temporary files
func (c *ChromeDPConverter) Cleanup() error {
	return os.RemoveAll(c.tempDir)
}
