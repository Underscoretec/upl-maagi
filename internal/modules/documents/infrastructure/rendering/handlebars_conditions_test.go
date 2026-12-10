package rendering

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"maagi/internal/modules/documents/domain"
	sharedLogger "maagi/internal/shared/infrastructure/logger"
)

func renderForTest(t *testing.T, tpl string, rc *RenderContext) string {
	t.Helper()
	out, err := NewHandlebarsEngine(sharedLogger.NewDefaultDomainLogger()).Render(tpl, rc)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	return out
}

// Comparison helpers inside #if decide the branch. They used to return the
// enclosing block's content, which made every condition true.
func TestComparisonHelpers_AsSubexpressions(t *testing.T) {
	tpl := `{{#if (eq language "fr")}}FR{{else}}EN{{/if}}|{{#if (gt amount 0)}}due{{else}}none{{/if}}|{{#if (ne status "paid")}}open{{else}}paid{{/if}}`
	cases := []struct {
		lang   string
		amount int
		status string
		want   string
	}{
		{"fr", 1000, "pending", "FR|due|open"},
		{"en", 0, "paid", "EN|none|paid"},
	}
	for _, c := range cases {
		got := renderForTest(t, tpl, &RenderContext{Language: c.lang, Data: map[string]interface{}{"amount": c.amount, "status": c.status}})
		if got != c.want {
			t.Errorf("lang=%s amount=%d status=%s: got %q, want %q", c.lang, c.amount, c.status, got, c.want)
		}
	}
}

func TestFormatDateSnakeCaseAlias(t *testing.T) {
	got := renderForTest(t, `{{format_date when "DD/MM/YYYY"}} {{format_date when "DD/MM/YYYY HH:mm"}}`,
		&RenderContext{Data: map[string]interface{}{"when": "2026-12-31T14:05:00Z"}})
	if got != "31/12/2026 31/12/2026 14:05" {
		t.Errorf("got %q", got)
	}
}

func platformTemplate(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile("../../../../../configs/reference/document_templates.json")
	if err != nil {
		t.Fatalf("read templates: %v", err)
	}
	var templates []struct {
		Name string `json:"name"`
		HTML string `json:"html_template"`
	}
	if err := json.Unmarshal(raw, &templates); err != nil {
		t.Fatalf("parse templates: %v", err)
	}
	for _, tpl := range templates {
		if tpl.Name == name {
			return tpl.HTML
		}
	}
	t.Fatalf("template %q not found", name)
	return ""
}

// The lease letters the rental document routes produce render in the agency's
// language, with their data and the agency's branding.
func TestLeaseLetterTemplates(t *testing.T) {
	brand := &domain.BrandSettings{CompanyName: "Agence Test"}
	meta := map[string]interface{}{"generated_at": "2026-11-29T10:00:00Z"}

	termination := platformTemplate(t, "Termination Notice - Default")
	for lang, want := range map[string]string{"fr": "AVIS DE RÉSILIATION", "en": "NOTICE"} {
		out := renderForTest(t, termination, &RenderContext{Language: lang, Branding: brand, Metadata: meta, Data: map[string]interface{}{
			"tenantName": "Awa Koné", "terminationDate": "2026-12-31T00:00:00Z", "noticeDays": 30,
		}})
		for _, s := range []string{strings.ToUpper(want), "Awa Koné", "31/12/2026", "Agence Test"} {
			if !strings.Contains(strings.ToUpper(out), strings.ToUpper(s)) {
				t.Errorf("termination notice (%s) is missing %q", lang, s)
			}
		}
	}

	renewal := platformTemplate(t, "Lease Renewal Offer - Default")
	for lang, want := range map[string]string{"fr": "Objet :", "en": "Subject:"} {
		out := renderForTest(t, renewal, &RenderContext{Language: lang, Branding: brand, Data: map[string]interface{}{
			"letterDate": "2026-11-29T00:00:00Z", "subject": "S", "body": "<p>BODY</p>",
			"recipient": map[string]interface{}{"name": "Awa Koné"},
		}})
		for _, s := range []string{want, "Awa Koné", "<p>BODY</p>", "29/11/2026", "Agence Test"} {
			if !strings.Contains(out, s) {
				t.Errorf("renewal offer (%s) is missing %q", lang, s)
			}
		}
	}
}

func TestFormatCurrency_OneArgumentGetsTheDocumentCurrency(t *testing.T) {
	tpl := `{{formatCurrency data.amountPaid}}|{{#each data.items}}{{formatCurrency this.amount}};{{/each}}|{{formatCurrency data.amountPaid "EUR"}}`
	got := renderForTest(t, tpl, &RenderContext{Data: map[string]interface{}{
		"currency": "XOF", "amountPaid": 150000,
		"items": []interface{}{map[string]interface{}{"amount": 1000}},
	}})
	if !strings.HasPrefix(got, "150") || !strings.Contains(got, "FCFA|1") || !strings.Contains(got, "FCFA;|€") {
		t.Errorf("got %q", got)
	}

	noCurrency := renderForTest(t, `[{{formatCurrency amount}}]`, &RenderContext{Data: map[string]interface{}{"amount": 12}})
	if strings.Contains(noCurrency, " ]") || noCurrency == "[]" {
		t.Errorf("without a currency the number prints alone, got %q", noCurrency)
	}
}

func TestUpperCaseAlias(t *testing.T) {
	if got := renderForTest(t, `{{upperCase m}}`, &RenderContext{Data: map[string]interface{}{"m": "cash"}}); got != "CASH" {
		t.Errorf("got %q", got)
	}
}

// Every platform template version renders (no helper arity or missing-helper
// error) in both languages, with the CSS it keeps in css_content.
func TestPlatformTemplates_AllVersionsRender(t *testing.T) {
	raw, err := os.ReadFile("../../../../../configs/reference/document_templates.json")
	if err != nil {
		t.Fatalf("read templates: %v", err)
	}
	var templates []struct {
		Name     string `json:"name"`
		Versions []struct {
			VersionNumber int    `json:"version_number"`
			HTML          string `json:"html_template"`
			CSS           string `json:"css_content"`
		} `json:"versions"`
	}
	if err := json.Unmarshal(raw, &templates); err != nil {
		t.Fatalf("parse templates: %v", err)
	}
	brand := &domain.BrandSettings{CompanyName: "Agence Test"}
	for _, tpl := range templates {
		for _, v := range tpl.Versions {
			version := &domain.TemplateVersion{HTMLTemplate: v.HTML, CSSContent: v.CSS}
			for _, lang := range []string{"en", "fr"} {
				out, err := NewHandlebarsEngine(sharedLogger.NewDefaultDomainLogger()).Render(version.RenderableHTML(), &RenderContext{
					Language: lang, Branding: brand,
					Data: map[string]interface{}{"currency": "XOF", "amountPaid": 150000, "paymentMethod": "cash"},
				})
				if err != nil {
					t.Errorf("%s v%d (%s): %v", tpl.Name, v.VersionNumber, lang, err)
					continue
				}
				if v.CSS != "" && !strings.Contains(out, "<style>") {
					t.Errorf("%s v%d: css_content not applied", tpl.Name, v.VersionNumber)
				}
			}
		}
	}
}

func TestDefaultFilter_RewrittenToIfElse(t *testing.T) {
	tpl := `a{color:{{brand.primary_color|default:"#1e40af"}};}`
	withColour := renderForTest(t, tpl, &RenderContext{Branding: &domain.BrandSettings{PrimaryColor: "#ff0000"}})
	if withColour != "a{color:#ff0000;}" {
		t.Errorf("with a colour: got %q", withColour)
	}
	fallback := renderForTest(t, tpl, &RenderContext{Branding: &domain.BrandSettings{}})
	if fallback != "a{color:#1e40af;}" {
		t.Errorf("fallback: got %q", fallback)
	}
}
