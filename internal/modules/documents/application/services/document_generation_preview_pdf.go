package services

import (
	"context"
	"fmt"
	"html"
	"strings"

	"maagi/internal/modules/documents/infrastructure/rendering"
)

// PreviewDocumentPDF renders a document to PDF for preview only: like
// PreviewDocumentHTML it persists no Document, assigns no number, stores no
// file and emits no event. When mark is set (e.g. "PREVIEW") it is printed
// across every page, so a preview PDF that is printed or sent cannot pass for
// the numbered document.
func (s *DocumentGenerationService) PreviewDocumentPDF(ctx context.Context, req GenerateDocumentRequest, mark string) ([]byte, error) {
	htmlContent, err := s.PreviewDocumentHTML(ctx, req)
	if err != nil {
		return nil, err
	}
	if mark != "" {
		htmlContent = withPreviewMark(htmlContent, mark)
	}

	options := rendering.DefaultPDFOptions()
	if branding, berr := s.getBrandingSettings(ctx, req); berr == nil && branding != nil {
		if branding.PageSize != "" {
			options.PageSize = branding.PageSize
		}
		if branding.PageOrientation != "" {
			options.Orientation = branding.PageOrientation
		}
	}
	pdf, err := s.renderingService.RenderHTMLToPDF(ctx, htmlContent, options)
	if err != nil {
		return nil, fmt.Errorf("failed to render preview PDF: %w", err)
	}
	return pdf, nil
}

// PreviewDocumentHTMLWithMark is PreviewDocumentHTML with mark (e.g.
// "PREVIEW") across the page, for an on-screen preview of a document that
// does not exist yet.
func (s *DocumentGenerationService) PreviewDocumentHTMLWithMark(ctx context.Context, req GenerateDocumentRequest, mark string) (string, error) {
	htmlContent, err := s.PreviewDocumentHTML(ctx, req)
	if err != nil || mark == "" {
		return htmlContent, err
	}
	return withPreviewMark(htmlContent, mark), nil
}

// withPreviewMark adds a diagonal mark across the page. A fixed-position
// element repeats on every printed page.
func withPreviewMark(doc, mark string) string {
	el := `<div aria-hidden="true" style="position:fixed;top:42%;left:0;right:0;text-align:center;` +
		`transform:rotate(-30deg);font:700 96px/1 sans-serif;letter-spacing:12px;` +
		`color:rgba(202,138,4,0.22);pointer-events:none;z-index:2147483647">` +
		html.EscapeString(mark) + `</div>`
	if i := strings.LastIndex(strings.ToLower(doc), "</body>"); i >= 0 {
		return doc[:i] + el + doc[i:]
	}
	return doc + el
}
