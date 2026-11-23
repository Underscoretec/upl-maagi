package rendering

import (
	"strings"
	"testing"

	"maagi/internal/modules/documents/domain"
	sharedDomain "maagi/internal/shared/domain"
	sharedLogger "maagi/internal/shared/infrastructure/logger"
)

func TestExtractVariablePaths_Basic(t *testing.T) {
	logger := sharedLogger.NewDefaultDomainLogger()
	eng := NewHandlebarsEngine(logger)

	tpl := `
        <div>{{data.InvoiceNumber}}</div>
        {{#each data.Items}}
          <span>{{this.Description}} - {{this.Quantity}}</span>
        {{/each}}
        <p>{{formatCurrency data.TotalAmount "USD"}}</p>
        <p>{{branding.logo_url}}</p>
    `

	paths := eng.ExtractVariablePaths(tpl)
	if len(paths) == 0 {
		t.Fatalf("expected some paths, got 0")
	}

	// Must contain key references
	expected := map[string]bool{
		"data.InvoiceNumber": true,
		"data.Items":         true,
		"data.TotalAmount":   true,
		"branding.logo_url":  true,
	}
	for k := range expected {
		found := false
		for _, p := range paths {
			if p == k {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("expected path %s to be present; got %v", k, paths)
		}
	}
}

// TestEscapeMustacheBlocksWithAngleBrackets verifies that templates containing
// SVG/HTML with '<' (e.g. canvas-exported templates) no longer cause
// "Unexpected character in expression: '<'" when rendered.
func TestEscapeMustacheBlocksWithAngleBrackets(t *testing.T) {
	tests := []struct {
		name     string
		template string
		wantSub  string // substring that should appear in output after escape
	}{
		{
			name:     "valid merge field unchanged",
			template: `Hello {{data.invoiceNumber}} world`,
			wantSub:  "{{data.invoiceNumber}}",
		},
		{
			name:     "block with < is escaped",
			template: `{{#if 1<2}}yes{{/if}}`,
			wantSub:  `{{"{{"}}`,
		},
		{
			name:     "unclosed {{ then SVG",
			template: "Line1\n{{data.x\n<svg xmlns=\"http://www.w3.org/2000/svg\">",
			wantSub:  `{{"{{"}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := escapeMustacheBlocksWithAngleBrackets(tt.template)
			if tt.wantSub != "" && !strings.Contains(got, tt.wantSub) {
				t.Errorf("escapeMustacheBlocksWithAngleBrackets() missing substring %q in %q", tt.wantSub, got)
			}
		})
	}
}

// TestRender_CanvasExportedTemplate ensures that a template that looks like
// canvas export (HTML with SVG containing "<") renders without lexer error.
func TestRender_CanvasExportedTemplate(t *testing.T) {
	logger := sharedLogger.NewDefaultDomainLogger()
	eng := NewHandlebarsEngine(logger)

	// Simulates canvas export: merge field then SVG with "<" on "line 38"
	template := `<div class="page">
<text>{{data.invoiceNumber}}</text>
<g transform="translate(0,0)">
<image xlink:href="data:image/png;base64,iVBORw0K" />
</g>
</div>`
	ctx := &RenderContext{
		Data: map[string]interface{}{
			"invoiceNumber": "INV-2026-783288",
		},
		Branding: domain.NewBrandSettings(sharedDomain.MustParseID("550e8400-e29b-41d4-a716-446655440001")),
		Language: "en",
	}
	got, err := eng.Render(template, ctx)
	if err != nil {
		t.Fatalf("Render() err = %v (canvas-style template must not trigger lexer error)", err)
	}
	if !strings.Contains(got, "INV-2026-783288") {
		t.Errorf("Render() should substitute merge field; got %q", got)
	}
	if !strings.Contains(got, "<image") {
		t.Errorf("Render() should preserve SVG; got %q", got)
	}
}

// TestRender_StrayCloseBlock ensures that literal "{{/...}}" in template (e.g. in SVG)
// does not cause "OpenEndBlock" parse error — we escape stray closes so Render succeeds.
func TestRender_StrayCloseBlock(t *testing.T) {
	logger := sharedLogger.NewDefaultDomainLogger()
	eng := NewHandlebarsEngine(logger)

	template := `<svg><g>{{data.num}}</g>{{/g}}</svg>`
	ctx := &RenderContext{
		Data: map[string]interface{}{"num": "42"},
		Language: "en",
	}
	got, err := eng.Render(template, ctx)
	if err != nil {
		t.Fatalf("Render() err = %v (stray {{/g}} must not cause OpenEndBlock)", err)
	}
	if !strings.Contains(got, "42") {
		t.Errorf("Render() should substitute merge field; got %q", got)
	}
}

// TestDefragmentMustacheBlocks verifies that Handlebars split by HTML/SVG tags
// (e.g. canvas-exported <tspan>s) are merged so {{#each}} loops render correctly.
func TestDefragmentMustacheBlocks(t *testing.T) {
	tests := []struct {
		name     string
		template string
		wantSub  string
	}{
		{
			name:     "unchanged when contiguous",
			template: `{{#each data.items}}{{name}}{{/each}}`,
			wantSub:  "{{#each data.items}}",
		},
		{
			name:     "fragmented #each merged",
			template: `{{#each</tspan><tspan>data.items}}</tspan><tspan>{{name}}</tspan>`,
			wantSub:  "{{#each data.items}}",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := defragmentMustacheBlocks(tt.template)
			if tt.wantSub != "" && !strings.Contains(got, tt.wantSub) {
				t.Errorf("defragmentMustacheBlocks() missing %q in %q", tt.wantSub, got)
			}
		})
	}
}

// TestRender_FragmentedEach ensures that {{#each}} split across <tspan> elements
// (canvas export) is defragmented and the loop renders.
func TestRender_FragmentedEach(t *testing.T) {
	logger := sharedLogger.NewDefaultDomainLogger()
	eng := NewHandlebarsEngine(logger)

	// Simulates canvas export: #each block split by tspans
	template := `<text><tspan>{{#each</tspan><tspan>data.items}}</tspan><tspan>{{name}}</tspan><tspan> </tspan><tspan>{{quantity}}</tspan><tspan>{{/each}}</tspan></text>`
	ctx := &RenderContext{
		Data: map[string]interface{}{
			"items": []map[string]interface{}{
				{"name": "Rent", "quantity": "1"},
				{"name": "Fee", "quantity": "2"},
			},
		},
		Branding: nil,
		Language: "en",
	}
	got, err := eng.Render(template, ctx)
	if err != nil {
		t.Fatalf("Render() err = %v (fragmented #each should render)", err)
	}
	if !strings.Contains(got, "Rent") || !strings.Contains(got, "Fee") {
		t.Errorf("Render() should expand #each; got %q", got)
	}
	if !strings.Contains(got, "1") || !strings.Contains(got, "2") {
		t.Errorf("Render() should output quantity; got %q", got)
	}
}

// ============================================================================
// Bug #92: formatDate helper requires 2 arguments but lease template passes 1
// ============================================================================

func TestRender_FormatDate_Bug92_OneArg(t *testing.T) {
	logger := sharedLogger.NewDefaultDomainLogger()
	eng := NewHandlebarsEngine(logger)

	// This is the pattern used in the lease template — 1 argument, no format string
	template := `<p>Start: {{formatDate data.leaseStartDate}}</p>`
	ctx := &RenderContext{
		Data: map[string]interface{}{
			"leaseStartDate": "2026-06-01",
		},
		Branding: nil,
		Language: "en",
	}

	got, err := eng.Render(template, ctx)
	if err != nil {
		t.Fatalf("Bug #92: formatDate with 1 arg should not fail; got err = %v", err)
	}
	// Should contain the formatted date (default format)
	if !strings.Contains(got, "2026") {
		t.Errorf("Bug #92: expected rendered date to contain year; got %q", got)
	}
}

func TestRender_FormatDate_TwoArgs_NoRegression(t *testing.T) {
	logger := sharedLogger.NewDefaultDomainLogger()
	eng := NewHandlebarsEngine(logger)

	// This is the pattern used in invoice/receipt templates — 2 arguments
	template := `<p>Due: {{formatDate data.dueDate "DD/MM/YYYY"}}</p>`
	ctx := &RenderContext{
		Data: map[string]interface{}{
			"dueDate": "2026-06-15",
		},
		Branding: nil,
		Language: "en",
	}

	got, err := eng.Render(template, ctx)
	if err != nil {
		t.Fatalf("formatDate with 2 args should still work; got err = %v", err)
	}
	// DD/MM/YYYY format → "15/06/2026"
	if !strings.Contains(got, "15/06/2026") {
		t.Errorf("expected '15/06/2026' in output; got %q", got)
	}
}

func TestRender_FormatDate_RFC3339Input(t *testing.T) {
	logger := sharedLogger.NewDefaultDomainLogger()
	eng := NewHandlebarsEngine(logger)

	template := `<p>{{formatDate data.created "DD MMM YYYY"}}</p>`
	ctx := &RenderContext{
		Data: map[string]interface{}{
			"created": "2026-04-07T09:00:00Z",
		},
		Branding: nil,
		Language: "en",
	}

	got, err := eng.Render(template, ctx)
	if err != nil {
		t.Fatalf("formatDate with RFC3339 input should work; got err = %v", err)
	}
	if !strings.Contains(got, "07 Apr 2026") {
		t.Errorf("expected '07 Apr 2026'; got %q", got)
	}
}

// Test all format patterns used across production templates
func TestRender_FormatDate_AllProductionPatterns(t *testing.T) {
	logger := sharedLogger.NewDefaultDomainLogger()
	eng := NewHandlebarsEngine(logger)

	tests := []struct {
		name     string
		template string
		data     map[string]interface{}
		expected string
		source   string
	}{
		{
			name:     "lease — 1 arg leaseStartDate",
			template: `{{formatDate data.leaseStartDate}}`,
			data:     map[string]interface{}{"leaseStartDate": "2026-06-01"},
			expected: "01 Jun 2026",
			source:   "Default Lease Agreement Template",
		},
		{
			name:     "lease — 1 arg leaseEndDate",
			template: `{{formatDate data.leaseEndDate}}`,
			data:     map[string]interface{}{"leaseEndDate": "2027-05-31"},
			expected: "31 May 2027",
			source:   "Default Lease Agreement Template",
		},
		{
			name:     "owner statement — 1 arg dueDate",
			template: `{{formatDate data.dueDate}}`,
			data:     map[string]interface{}{"dueDate": "2026-03-15"},
			expected: "15 Mar 2026",
			source:   "Default Owner Statement Template",
		},
		{
			name:     "owner statement — 1 arg this.date in each",
			template: `{{#each data.items}}{{formatDate this.date}}{{/each}}`,
			data:     map[string]interface{}{"items": []map[string]interface{}{{"date": "2026-01-10"}}},
			expected: "10 Jan 2026",
			source:   "Default Owner Statement Template",
		},
		{
			name:     "invoice — 2 arg DD/MM/YYYY",
			template: `{{formatDate data.invoiceDate "DD/MM/YYYY"}}`,
			data:     map[string]interface{}{"invoiceDate": "2026-06-15"},
			expected: "15/06/2026",
			source:   "rental_invoice",
		},
		{
			name:     "invoice — 2 arg DD MMM YYYY",
			template: `{{formatDate data.invoiceDate "DD MMM YYYY"}}`,
			data:     map[string]interface{}{"invoiceDate": "2026-06-15"},
			expected: "15 Jun 2026",
			source:   "Default Invoice Template",
		},
		{
			name:     "receipt — 2 arg",
			template: `{{formatDate data.receiptDate "DD MMM YYYY"}}`,
			data:     map[string]interface{}{"receiptDate": "2026-04-20"},
			expected: "20 Apr 2026",
			source:   "Default Receipt Template",
		},
		{
			name:     "work order — RFC3339 input",
			template: `{{formatDate data.scheduledDate "DD MMM YYYY"}}`,
			data:     map[string]interface{}{"scheduledDate": "2026-05-01T14:00:00Z"},
			expected: "01 May 2026",
			source:   "Default Work Order Template",
		},
		{
			name:     "contract — 2 arg",
			template: `{{formatDate data.effectiveDate "DD MMM YYYY"}}`,
			data:     map[string]interface{}{"effectiveDate": "2026-01-01"},
			expected: "01 Jan 2026",
			source:   "Default Contract Template",
		},
		{
			name:     "notice — 2 arg",
			template: `{{formatDate data.deadline "DD MMM YYYY"}}`,
			data:     map[string]interface{}{"deadline": "2026-12-31"},
			expected: "31 Dec 2026",
			source:   "Default Notice Template",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := &RenderContext{Data: tt.data, Language: "en"}
			got, err := eng.Render(tt.template, ctx)
			if err != nil {
				t.Fatalf("[%s] render failed: %v", tt.source, err)
			}
			if !strings.Contains(got, tt.expected) {
				t.Errorf("[%s] expected %q in output; got %q", tt.source, tt.expected, got)
			}
		})
	}
}

func TestNormalizeFormatDateCalls(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "1-arg gets default format",
			input:    `{{formatDate data.leaseStartDate}}`,
			expected: `{{formatDate data.leaseStartDate "DD MMM YYYY"}}`,
		},
		{
			name:     "2-arg unchanged",
			input:    `{{formatDate data.dueDate "DD/MM/YYYY"}}`,
			expected: `{{formatDate data.dueDate "DD/MM/YYYY"}}`,
		},
		{
			name:     "this.date 1-arg",
			input:    `{{formatDate this.date}}`,
			expected: `{{formatDate this.date "DD MMM YYYY"}}`,
		},
		{
			name:     "mixed 1-arg and 2-arg in same template",
			input:    `<p>{{formatDate data.start}}</p><p>{{formatDate data.end "DD/MM/YYYY"}}</p>`,
			expected: `<p>{{formatDate data.start "DD MMM YYYY"}}</p><p>{{formatDate data.end "DD/MM/YYYY"}}</p>`,
		},
		{
			name:     "no formatDate unchanged",
			input:    `<p>{{data.name}}</p>`,
			expected: `<p>{{data.name}}</p>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := normalizeFormatDateCalls(tt.input)
			if got != tt.expected {
				t.Errorf("expected:\n  %s\ngot:\n  %s", tt.expected, got)
			}
		})
	}
}
