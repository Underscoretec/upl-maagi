package rendering

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"maagi/internal/modules/documents/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// RenderingService orchestrates template rendering and PDF generation
type RenderingService struct {
	handlebarsEngine  *HandlebarsEngine
	sanitizer         *TemplateSanitizer
	strictSanitizer   *StrictSanitizer
	securityValidator *SecurityValidator
	pdfConverter      PDFEngine
	logger            sharedDomain.Logger
}

// NewRenderingService creates a rendering service with the PDF engine set by
// the environment (PDF_RENDERER, default Chromium). A misconfigured engine is
// an error.
func NewRenderingService(logger sharedDomain.Logger) (*RenderingService, error) {
	engine, err := NewPDFEngine(PDFRendererConfigFromEnv(), logger)
	if err != nil {
		return nil, err
	}
	return NewRenderingServiceWithEngine(engine, logger), nil
}

// NewRenderingServiceWithEngine creates a rendering service with the given PDF
// engine (nil: rendering to HTML only).
func NewRenderingServiceWithEngine(pdfConverter PDFEngine, logger sharedDomain.Logger) *RenderingService {
	return &RenderingService{
		handlebarsEngine:  NewHandlebarsEngine(logger),
		sanitizer:         NewTemplateSanitizer(),
		strictSanitizer:   NewStrictSanitizer(),
		securityValidator: NewSecurityValidator(logger),
		pdfConverter:      pdfConverter,
		logger:            logger,
	}
}

// RenderTemplateToHTML renders a template to HTML
func (s *RenderingService) RenderTemplateToHTML(
	ctx context.Context,
	template string,
	context RenderContext,
) (string, error) {
	// 1. Validate template syntax
	syntaxErrors := s.securityValidator.ValidateSyntax(template)
	if len(syntaxErrors) > 0 {
		detail := syntaxErrors[0].Message
		if len(syntaxErrors) > 1 {
			detail = fmt.Sprintf("%s (+%d more)", detail, len(syntaxErrors)-1)
		}
		return "", fmt.Errorf("template syntax validation failed: %s", detail)
	}

	// 2. Check for security issues
	securityIssues := s.securityValidator.ValidateTemplate(template)
	if len(securityIssues) > 0 {
		// Log all security issues
		for _, issue := range securityIssues {
			s.logger.Warn("Security issue detected in template",
				sharedDomain.Field{Key: "severity", Value: issue.Severity},
				sharedDomain.Field{Key: "message", Value: issue.Message},
				sharedDomain.Field{Key: "line", Value: issue.Line},
			)
		}

		// Block critical issues
		for _, issue := range securityIssues {
			if issue.Severity == "critical" {
				return "", fmt.Errorf("template contains critical security issues")
			}
		}
	}

	// 3. Render template with Handlebars
	html, err := s.handlebarsEngine.Render(template, &context)
	if err != nil {
		return "", fmt.Errorf("template rendering failed: %w", err)
	}

	// 4. Sanitize rendered HTML unless explicitly trusted
	// shouldSanitize := true
	// if context.Metadata != nil {
	// 	if v, ok := context.Metadata["skip_sanitize"].(bool); ok && v {
	// 		shouldSanitize = false
	// 	}
	// 	if v, ok := context.Metadata["trusted"].(bool); ok && v {
	// 		shouldSanitize = false
	// 	}
	// }

	// if shouldSanitize {
	// 	return s.sanitizer.Sanitize(html), nil
	// }
	return html, nil
}

// RenderTemplateToPDF renders a template directly to PDF
func (s *RenderingService) RenderTemplateToPDF(
	ctx context.Context,
	template string,
	context RenderContext,
	options PDFGenerationOptions,
) ([]byte, error) {
	if s.pdfConverter == nil {
		return nil, fmt.Errorf("PDF converter not available")
	}

	// 1. Render to HTML first
	html, err := s.RenderTemplateToHTML(ctx, template, context)
	if err != nil {
		return nil, fmt.Errorf("HTML rendering failed: %w", err)
	}

	// 2. Extract @page size from rendered HTML as override (template takes precedence)
	options = overrideFromPageCSS(html, options)

	// 3. Convert HTML to PDF
	pdfBytes, err := s.pdfConverter.GeneratePDF(ctx, html, options)
	if err != nil {
		return nil, fmt.Errorf("PDF generation failed: %w", err)
	}

	// 3. Validate generated PDF
	if err := s.pdfConverter.ValidatePDF(pdfBytes); err != nil {
		s.logger.Error("Generated PDF validation failed",
			sharedDomain.Field{Key: "error", Value: err.Error()},
		)
		return nil, fmt.Errorf("PDF validation failed: %w", err)
	}

	return pdfBytes, nil
}

// RenderHTMLToPDF converts already-rendered HTML to a PDF (for a caller that
// adjusts the HTML first, such as a preview that adds a mark). A page size the
// HTML sets with @page takes precedence over options.
func (s *RenderingService) RenderHTMLToPDF(ctx context.Context, html string, options PDFGenerationOptions) ([]byte, error) {
	if s.pdfConverter == nil {
		return nil, fmt.Errorf("PDF converter not available")
	}
	options = overrideFromPageCSS(html, options)
	pdfBytes, err := s.pdfConverter.GeneratePDF(ctx, html, options)
	if err != nil {
		return nil, fmt.Errorf("PDF generation failed: %w", err)
	}
	if err := s.pdfConverter.ValidatePDF(pdfBytes); err != nil {
		return nil, fmt.Errorf("PDF validation failed: %w", err)
	}
	return pdfBytes, nil
}

// ValidateTemplateSecurity validates a template for security issues
func (s *RenderingService) ValidateTemplateSecurity(template string) ([]domain.SecurityIssue, error) {
	// Validate Handlebars syntax
	if err := s.handlebarsEngine.ValidateSyntax(template); err != nil {
		return nil, fmt.Errorf("template syntax invalid: %w", err)
	}

	// Check security issues
	issues := s.securityValidator.ValidateTemplate(template)
	return issues, nil
}

// ValidateTemplateSyntax validates template syntax
func (s *RenderingService) ValidateTemplateSyntax(template string) ([]domain.ValidationError, error) {
	// Validate with Handlebars engine
	if err := s.handlebarsEngine.ValidateSyntax(template); err != nil {
		// Convert to domain validation errors
		return []domain.ValidationError{
			{
				Line:    0,
				Column:  0,
				Message: err.Error(),
			},
		}, nil
	}

	// Additional syntax validation
	syntaxErrors := s.securityValidator.ValidateSyntax(template)
	return syntaxErrors, nil
}

// SanitizeHTML sanitizes HTML content (for user-generated content)
func (s *RenderingService) SanitizeHTML(html string, strict bool) string {
	if strict {
		return s.strictSanitizer.Sanitize(html)
	}
	return s.sanitizer.Sanitize(html)
}

// PreviewTemplate renders a template preview without PDF generation
func (s *RenderingService) PreviewTemplate(
	ctx context.Context,
	template string,
	sampleData map[string]interface{},
	branding *domain.BrandSettings,
	language string,
) (string, error) {
	context := RenderContext{
		Data:     sampleData,
		Branding: branding,
		Language: language,
		Metadata: map[string]interface{}{
			"preview": true,
		},
	}

	return s.RenderTemplateToHTML(ctx, template, context)
}

// GeneratePDFWithOptions generates PDF with custom options
func (s *RenderingService) GeneratePDFWithOptions(
	ctx context.Context,
	html string,
	pageSize string,
	orientation string,
) ([]byte, error) {
	if s.pdfConverter == nil {
		return nil, fmt.Errorf("PDF converter not available")
	}

	options := DefaultPDFOptions()
	options.PageSize = pageSize
	options.Orientation = orientation

	pdfBytes, err := s.pdfConverter.GeneratePDF(ctx, html, options)
	if err != nil {
		return nil, err
	}

	return pdfBytes, nil
}

// Cleanup cleans up temporary resources
func (s *RenderingService) Cleanup() error {
	if s.pdfConverter != nil {
		return s.pdfConverter.Cleanup()
	}
	return nil
}

// ExtractDataFieldNames returns the set of data field names referenced by the template (derived from paths like "data.Field")
func (s *RenderingService) ExtractDataFieldNames(template string) []string {
	paths := s.handlebarsEngine.ExtractVariablePaths(template)
	// Reduce to data.* names and special arrays from #each
	names := make([]string, 0, len(paths))
	for _, p := range paths {
		// Normalize whitespace
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		// data.Field or Field (top-level)
		if strings.HasPrefix(p, "data.") {
			seg := strings.TrimPrefix(p, "data.")
			// For nested paths like data.Items[...], take the first segment
			dot := strings.Index(seg, ".")
			if dot >= 0 {
				seg = seg[:dot]
			}
			names = append(names, seg)
			continue
		}
		// Capture arrays referenced with #each data.Items (we passed the term through ExtractVariablePaths)
		if strings.HasPrefix(p, "data") {
			// handled above
			continue
		}
		// Exclude branding and language from form fields
		if strings.HasPrefix(p, "branding.") || p == "language" {
			continue
		}
		// Plain top-level field reference
		dot := strings.Index(p, ".")
		if dot >= 0 {
			// We don't know the root, but skip non-data roots
			root := p[:dot]
			if root == "data" {
				seg := p[dot+1:]
				if idx := strings.Index(seg, "."); idx >= 0 {
					seg = seg[:idx]
				}
				names = append(names, seg)
			}
			continue
		}
		names = append(names, p)
	}

	// Deduplicate
	uniq := map[string]struct{}{}
	out := make([]string, 0, len(names))
	for _, n := range names {
		if n == "" {
			continue
		}
		if _, ok := uniq[n]; !ok {
			uniq[n] = struct{}{}
			out = append(out, n)
		}
	}
	return out
}

// ExtractFieldKinds analyzes variable paths to infer field kinds: "array", "object", or default "string".
// Heuristics:
// - Any term used in a `#each` block (e.g., `#each data.Items`) is an array.
// - Any dotted path like `data.Client.Name` marks `Client` as an object.
// - Numeric-looking field names are left to higher-level inference; this function focuses on structural kinds.
func (s *RenderingService) ExtractFieldKinds(template string) map[string]string {
	paths := s.handlebarsEngine.ExtractVariablePaths(template)
	kinds := map[string]string{}

	// Helper to set kind with priority: array > object > string
	setKind := func(name, kind string) {
		prev, ok := kinds[name]
		if !ok || (prev != "array" && kind == "array") || (prev == "string" && kind == "object") {
			kinds[name] = kind
		}
	}

	for _, p := range paths {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		// Detect arrays from #each: ExtractVariablePaths includes the loop term (e.g., "data.Items")
		// If path starts with data., mark first segment as array
		if strings.HasPrefix(p, "data.") {
			seg := strings.TrimPrefix(p, "data.")
			// First segment before next dot
			root := seg
			if idx := strings.Index(seg, "."); idx >= 0 {
				root = seg[:idx]
				// Nested path indicates object usage
				setKind(root, "object")
			} else {
				// No dot after data. -> likely from #each data.<root>
				setKind(root, "array")
			}
			continue
		}
		// If dotted (e.g., Client.Name) treat first token as object
		if idx := strings.Index(p, "."); idx >= 0 {
			root := p[:idx]
			if root != "branding" && root != "language" && root != "data" && root != "agency" {
				setKind(root, "object")
			}
			continue
		}
		// Otherwise unknown; leave to default string outside this function
		if p != "branding" && p != "language" && p != "data" && p != "agency" {
			if _, ok := kinds[p]; !ok {
				kinds[p] = "string"
			}
		}
	}

	return kinds
}

// ExtractStructuredFields builds a structured schema with nested properties for arrays and objects.
// Returns map[name] = { kind: "array"|"object"|"string", props/itemProps: []string }
func (s *RenderingService) ExtractStructuredFields(template string) map[string]map[string]interface{} {
	kinds := s.ExtractFieldKinds(template)
	arraysProps := s.handlebarsEngine.ExtractArrayItemProps(template)

	// Collect object properties from dotted paths like data.Client.Name
	paths := s.handlebarsEngine.ExtractVariablePaths(template)
	objectProps := map[string]map[string]struct{}{}
	for _, p := range paths {
		if strings.HasPrefix(p, "data.") {
			seg := strings.TrimPrefix(p, "data.")
			if idx := strings.Index(seg, "."); idx >= 0 {
				root := seg[:idx]
				prop := seg[idx+1:]
				// only first-level prop name before next dot
				if j := strings.Index(prop, "."); j >= 0 {
					prop = prop[:j]
				}
				if _, ok := objectProps[root]; !ok {
					objectProps[root] = map[string]struct{}{}
				}
				objectProps[root][prop] = struct{}{}
			}
		}
	}

	result := map[string]map[string]interface{}{}
	// Merge arrays
	for name, kind := range kinds {
		entry := map[string]interface{}{
			"kind": kind,
		}
		if kind == "array" {
			if props, ok := arraysProps[name]; ok {
				entry["itemProps"] = uniqueStrings(props)
			}
		} else if kind == "object" {
			if propsSet, ok := objectProps[name]; ok {
				props := make([]string, 0, len(propsSet))
				for p := range propsSet {
					props = append(props, p)
				}
				entry["props"] = uniqueStrings(props)
			}
		}
		result[name] = entry
	}
	return result
}

func uniqueStrings(in []string) []string {
	m := map[string]struct{}{}
	out := make([]string, 0, len(in))
	for _, s := range in {
		if _, ok := m[s]; !ok {
			m[s] = struct{}{}
			out = append(out, s)
		}
	}
	return out
}

// rePageSize matches @page { size: A5 landscape; } or @page { size: A4; } etc.
var rePageSize = regexp.MustCompile(`(?i)@page\s*\{[^}]*size\s*:\s*([A-Za-z0-9]+)(?:\s+(landscape|portrait))?\s*;`)

// rePageMargin matches @page { margin: 0; } or @page { margin: 5mm; } etc.
var rePageMargin = regexp.MustCompile(`(?i)@page\s*\{[^}]*margin\s*:\s*(\d+(?:mm|px|in|cm)?)\s*;`)

// overrideFromPageCSS extracts @page { size: ... } from rendered HTML
// and overrides the PDF generation options. The template's CSS takes precedence
// over branding defaults, ensuring the template author controls the output format.
func overrideFromPageCSS(html string, options PDFGenerationOptions) PDFGenerationOptions {
	m := rePageSize.FindStringSubmatch(html)
	if len(m) < 2 {
		return options
	}
	size := strings.ToUpper(m[1])
	if size == "A4" || size == "A5" || size == "LETTER" || size == "LEGAL" {
		options.PageSize = size
		// Map back to the case expected by the chromedp switch
		switch size {
		case "A4":
			options.PageSize = "A4"
		case "A5":
			options.PageSize = "A5"
		case "LETTER":
			options.PageSize = "Letter"
		case "LEGAL":
			options.PageSize = "Legal"
		}
	}
	if len(m) >= 3 && m[2] != "" {
		options.Orientation = strings.ToLower(m[2])
	}

	// Also parse @page { margin: 0; } — chromedp ignores CSS margins
	if mm := rePageMargin.FindStringSubmatch(html); len(mm) >= 2 {
		marginVal := mm[1]
		if marginVal == "0" {
			marginVal = "0mm"
		}
		options.MarginTop = marginVal
		options.MarginRight = marginVal
		options.MarginBottom = marginVal
		options.MarginLeft = marginVal
	}

	return options
}

// RendererName names the HTML-to-PDF engine in use (a PDF_RENDERER value),
// recorded on each document revision.
func (s *RenderingService) RendererName() string {
	switch s.pdfConverter.(type) {
	case *ChromeDPPDFConverter:
		return PDFRendererChromium
	case *WeasyPrintPDFConverter:
		return PDFRendererWeasyPrint
	}
	return ""
}
