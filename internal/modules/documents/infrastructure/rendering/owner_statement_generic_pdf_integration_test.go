//go:build integration

package rendering

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"maagi/internal/modules/documents/domain"
)

// Renders the generic owner statement through a running PDF renderer so its layout can be looked at. Set
// OWNER_STATEMENT_PDF_DIR to the folder for the PDFs, plus PDF_RENDERER_URL and PDF_RENDERER_TOKEN (see
// pdf_renderer_integration_test.go).
func TestIntegration_GenericOwnerStatementPDF(t *testing.T) {
	dir := os.Getenv("OWNER_STATEMENT_PDF_DIR")
	if dir == "" {
		t.Skip("OWNER_STATEMENT_PDF_DIR not set")
	}
	cfg := rendererOrSkip(t)
	engine, err := NewPDFEngine(cfg, nil)
	require.NoError(t, err)
	svc := NewRenderingServiceWithEngine(engine, nil)
	tpl := genericOwnerStatementTemplate(t)

	logo := "data:image/svg+xml;utf8,<svg xmlns='http://www.w3.org/2000/svg' width='120' height='40'><rect width='120' height='40' rx='6' fill='%230f766e'/><text x='60' y='26' font-size='16' text-anchor='middle' fill='white' font-family='Arial'>AGENCY</text></svg>"
	cases := []struct {
		file, lang string
		tenants    int
		brand      *domain.BrandSettings
		flags      bool
	}{
		{"owner-statement-generic-en.pdf", "en", 16, &domain.BrandSettings{CompanyName: "Sample Property Agency", CompanyTagline: "Property management", PrimaryColor: "#0f766e", LogoURL: logo,
			CompanyAddress: "1 Main Street, Springfield", CompanyPhone: "+1 555 0100", CompanyWebsite: "www.example.com", CompanyEmail: "hello@example.com", FooterText: "Thank you for your trust."}, false},
		{"owner-statement-generic-fr.pdf", "fr", 5, &domain.BrandSettings{CompanyName: "Agence Exemple"}, true},
	}
	for _, c := range cases {
		data := genericStatementData(c.lang, "XOF", c.tenants, true)
		if c.flags {
			data["hasSecurityDeposits"], data["hasCharges"] = true, true
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		pdf, err := svc.RenderTemplateToPDF(ctx, tpl, RenderContext{Language: c.lang, Branding: c.brand, Data: data}, DefaultPDFOptions())
		cancel()
		require.NoError(t, err, c.file)
		require.NoError(t, os.WriteFile(filepath.Join(dir, c.file), pdf, 0o644))
	}
}
