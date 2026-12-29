package rendering

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/aymerick/raymond"
	"golang.org/x/text/language"
	"golang.org/x/text/message"

	"maagi/internal/modules/documents/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// HandlebarsEngine provides Handlebars template rendering with custom helpers
type HandlebarsEngine struct {
	logger sharedDomain.Logger
}

var registerOnce sync.Once

// NewHandlebarsEngine creates a new Handlebars rendering engine
func NewHandlebarsEngine(logger sharedDomain.Logger) *HandlebarsEngine {
	engine := &HandlebarsEngine{
		logger: logger,
	}

	// Register all custom helpers
	registerOnce.Do(func() { engine.registerHelpers() })

	return engine
}

// ExtractVariablePaths extracts raw variable paths referenced in a Handlebars template.
// Example outputs: ["data.InvoiceNumber", "branding.logo_url", "language"]
func (e *HandlebarsEngine) ExtractVariablePaths(template string) []string {
	if template == "" {
		return []string{}
	}

	// Simple, safe parser based on mustache tags. This avoids depending on raymond's internal AST.
	// It collects identifiers inside {{ ... }} and filters out helpers and control blocks.
	// Note: This is best-effort and may not capture variables set via complex helper pipelines.
	var paths []string

	// Find all occurrences of {{ ... }} (including triple-stache). Keep it conservative.
	// We avoid catastrophic backtracking by scanning manually.
	runes := []rune(template)
	for i := 0; i < len(runes)-1; i++ {
		if runes[i] == '{' && i+1 < len(runes) && runes[i+1] == '{' {
			// Start of tag
			j := i + 2
			// Skip additional '{' for triple-stache
			for j < len(runes) && runes[j] == '{' {
				j++
			}
			// Collect until closing '}}'
			k := j
			for k < len(runes)-1 {
				if runes[k] == '}' && runes[k+1] == '}' {
					break
				}
				k++
			}
			if k >= len(runes)-1 {
				break
			}
			content := strings.TrimSpace(string(runes[j:k]))
			i = k + 1 // advance cursor

			if content == "" {
				continue
			}

			// Ignore control blocks and inverse
			if strings.HasPrefix(content, "#") || strings.HasPrefix(content, "/") || content == "else" {
				// Special case: capture arrays from `#each data.Items` as a data field
				if strings.HasPrefix(content, "#each ") {
					term := strings.TrimSpace(strings.TrimPrefix(content, "#each "))
					if term != "" {
						paths = append(paths, term)
					}
				}
				continue
			}

			// Tokenize by whitespace and take the first token (variable or helper name)
			parts := strings.Fields(content)
			if len(parts) == 0 {
				continue
			}
			head := parts[0]

			// Filter out known helpers
			if e.isHelper(head) {
				// Still attempt to capture the first non-helper argument that looks like a path
				if len(parts) > 1 {
					for _, p := range parts[1:] {
						if looksLikePath(p) {
							paths = append(paths, p)
							break
						}
					}
				}
				continue
			}

			// Capture variable path
			if looksLikePath(head) {
				paths = append(paths, head)
			}
		}
	}

	// Deduplicate
	uniq := map[string]struct{}{}
	out := make([]string, 0, len(paths))
	for _, p := range paths {
		if _, ok := uniq[p]; !ok {
			uniq[p] = struct{}{}
			out = append(out, p)
		}
	}
	return out
}

// ExtractArrayItemProps scans the template to find properties used within `#each data.<Array>` blocks (e.g., `this.Description`)
func (e *HandlebarsEngine) ExtractArrayItemProps(template string) map[string][]string {
	result := map[string][]string{}
	runes := []rune(template)
	for i := 0; i < len(runes)-1; i++ {
		if runes[i] == '{' && i+1 < len(runes) && runes[i+1] == '{' {
			// identify start
			j := i + 2
			for j < len(runes) && runes[j] == '{' {
				j++
			}
			k := j
			for k < len(runes)-1 {
				if runes[k] == '}' && runes[k+1] == '}' {
					break
				}
				k++
			}
			if k >= len(runes)-1 {
				break
			}
			content := strings.TrimSpace(string(runes[j:k]))
			i = k + 1

			if strings.HasPrefix(content, "#each ") {
				arrayTerm := strings.TrimSpace(strings.TrimPrefix(content, "#each "))
				// Find the end of this block and scan for `this.<prop>` occurrences
				// Naive scan ahead until matching `{{/each}}`
				blockStart := i + 1
				blockEnd := blockStart
				depth := 1
				for blockEnd < len(runes)-1 {
					if runes[blockEnd] == '{' && blockEnd+1 < len(runes) && runes[blockEnd+1] == '{' {
						// Read tag content
						x := blockEnd + 2
						for x < len(runes) && runes[x] == '{' {
							x++
						}
						y := x
						for y < len(runes)-1 {
							if runes[y] == '}' && runes[y+1] == '}' {
								break
							}
							y++
						}
						if y >= len(runes)-1 {
							break
						}
						tag := strings.TrimSpace(string(runes[x:y]))
						if strings.HasPrefix(tag, "#each ") {
							depth++
						} else if tag == "/each" {
							depth--
							if depth == 0 {
								blockEnd = y + 2
								break
							}
						}
						blockEnd = y + 2
						continue
					}
					blockEnd++
				}
				if blockEnd <= blockStart {
					continue
				}
				block := string(runes[blockStart:blockEnd])
				// Collect this.<prop>
				props := map[string]struct{}{}
				// Simple search for patterns like {{this.Property}} and {{ this.Property }}
				for _, variant := range []string{"{{this.", "{{ this."} {
					idx := 0
					for {
						pos := strings.Index(block[idx:], variant)
						if pos < 0 {
							break
						}
						start := idx + pos + len(variant)
						// read until non-identifier char or closing }
						end := start
						for end < len(block) {
							ch := block[end]
							if !(ch == '_' || ch == '-' || (ch >= '0' && ch <= '9') || (ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z')) {
								break
							}
							end++
						}
						name := block[start:end]
						if name != "" {
							props[name] = struct{}{}
						}
						idx = end
					}
				}
				// Map term like data.Items -> Items
				arrayName := strings.TrimPrefix(arrayTerm, "data.")
				if arrayName == "" {
					arrayName = arrayTerm
				}
				// Write results
				list := result[arrayName]
				for p := range props {
					list = append(list, p)
				}
				result[arrayName] = list
			}
		}
	}
	return result
}

// isHelper determines if a token is a known helper name
func (e *HandlebarsEngine) isHelper(name string) bool {
	switch name {
	case "formatDate", "formatCurrency", "formatNumber", "t",
		"eq", "ne", "gt", "gte", "lt", "lte",
		"uppercase", "lowercase", "capitalize":
		return true
	default:
		return false
	}
}

// looksLikePath returns true if a token resembles a variable path (e.g., data.x, branding.y)
func looksLikePath(token string) bool {
	if token == "this" || token == "." || token == ".." {
		return false
	}
	// Disallow quoted literals
	if strings.HasPrefix(token, "\"") || strings.HasPrefix(token, "'") {
		return false
	}
	// Allow dotted or plain identifiers
	return strings.Index(token, " ") == -1
}

// RenderContext contains all data needed for rendering
type RenderContext struct {
	Data     map[string]interface{} // Business data (invoice, lease, etc.)
	Branding *domain.BrandSettings  // Branding configuration
	Language string                 // 'en' or 'fr'
	Metadata map[string]interface{} // Additional metadata
	// Agency is the `agency` object: legal details and collection accounts.
	// When the business data already has an agency object (the lease
	// contract), its keys win and these are added alongside.
	Agency map[string]interface{}
}

// defragmentMustacheBlocks merges Handlebars blocks that are split by HTML/SVG tags
// (e.g. {{#each</tspan><tspan>data.items}}) so the parser sees contiguous {{...}}.
// It finds {{ then the matching }} (counting nested {{/}} and skipping tag content),
// strips any tags between them, and outputs a single {{ mergedContent }}.
func defragmentMustacheBlocks(template string) string {
	const open = "{{"
	const close = "}}"
	var out strings.Builder
	out.Grow(len(template))
	i := 0
	for i < len(template) {
		if i+len(open) <= len(template) && template[i:i+len(open)] == open {
			contentStart := i + len(open)
			contentEnd, found := findMatchingMustacheClose(template, contentStart)
			if !found {
				out.WriteString(template[i:])
				return out.String()
			}
			merged := mergeMustacheContent(template[contentStart:contentEnd])
			out.WriteString(open)
			out.WriteString(merged)
			out.WriteString(close)
			i = contentEnd + len(close)
			continue
		}
		out.WriteByte(template[i])
		i++
	}
	return out.String()
}

// findMatchingMustacheClose finds the position of }} that matches the {{ at contentStart-2.
// It counts nested {{/}} and skips content inside <...> tags. Returns (position, true) or (0, false).
func findMatchingMustacheClose(template string, contentStart int) (int, bool) {
	depth := 1
	p := contentStart
	for p <= len(template)-len("}}") {
		if template[p] == '<' {
			// Skip until '>'
			for p < len(template) && template[p] != '>' {
				p++
			}
			if p < len(template) {
				p++
			}
			continue
		}
		if p+len("{{") <= len(template) && template[p:p+len("{{")] == "{{" {
			depth++
			p += len("{{")
			continue
		}
		if template[p:p+len("}}")] == "}}" {
			depth--
			if depth == 0 {
				return p, true
			}
			p += len("}}")
			continue
		}
		p++
	}
	return 0, false
}

// mergeMustacheContent strips HTML/SVG tags from content, leaving one space between segments.
func mergeMustacheContent(content string) string {
	var out strings.Builder
	out.Grow(len(content))
	i := 0
	needSpace := false
	for i < len(content) {
		if content[i] == '<' {
			start := i
			for i < len(content) && content[i] != '>' {
				i++
			}
			if i < len(content) {
				i++
			}
			needSpace = (start > 0 || i < len(content))
			continue
		}
		if needSpace && out.Len() > 0 {
			out.WriteByte(' ')
		}
		needSpace = false
		out.WriteByte(content[i])
		i++
	}
	return strings.TrimSpace(out.String())
}

// mustacheBlockName returns the block name from mustache content, or "" if not a block.
// E.g. "#if x" -> "if", "#each items" -> "each", "/if" -> "if".
func mustacheBlockName(content string) string {
	content = strings.TrimSpace(content)
	if content == "" {
		return ""
	}
	if content[0] == '#' {
		// Open block: "#if x" or "#each items"
		rest := strings.TrimSpace(content[1:])
		if rest == "" {
			return ""
		}
		firstWord := rest
		if idx := strings.IndexAny(rest, " \t\n"); idx >= 0 {
			firstWord = rest[:idx]
		}
		return firstWord
	}
	if content[0] == '/' {
		// Close block: "/if" or "/each"
		rest := strings.TrimSpace(content[1:])
		if idx := strings.IndexAny(rest, " \t\n"); idx >= 0 {
			rest = rest[:idx]
		}
		return rest
	}
	return ""
}

// escapeMustacheBlocksWithAngleBrackets prevents the Handlebars lexer from seeing
// '<' inside an expression and avoids stray "{{/}}" (OpenEndBlock) errors.
// When we escape an open block (content contains '<'), we also escape its
// matching "{{/name}}". Any other "{{/name}}" (stray, e.g. literal in SVG) is
// escaped so the parser never sees an unpaired OpenEndBlock.
func escapeMustacheBlocksWithAngleBrackets(template string) string {
	const open = "{{"
	const close = "}}"
	const literalOpen = `{{"{{"}}`
	escapedOpens := make(map[string]int) // block names whose open we escaped (content had '<')
	var blockStack []string               // names of real (non-escaped) open blocks, for matching closes
	var out strings.Builder
	out.Grow(len(template) * 2)
	i := 0
	for i < len(template) {
		if i+len(open) <= len(template) && template[i:i+len(open)] == open {
			start := i
			i += len(open)
			contentStart := i
			foundClose := false
			for i <= len(template)-len(close) {
				if template[i:i+len(close)] == close {
					foundClose = true
					content := template[contentStart:i]
					i += len(close)
					name := mustacheBlockName(content)
					contentTrim := strings.TrimSpace(content)
					isCloseBlock := contentTrim != "" && contentTrim[0] == '/'

					if strings.Contains(content, "<") {
						out.WriteString(literalOpen)
						out.WriteString(content)
						out.WriteString(close)
						if name != "" {
							escapedOpens[name] = escapedOpens[name] + 1
						}
					} else if isCloseBlock && name != "" {
						// Emit literal {{/name}} as two expressions so inner "}}" is not parsed
						literalClose := `{{"{{/` + name + `}"}}{{` + `"}}"}}`
						if escapedOpens[name] > 0 {
							out.WriteString(literalClose)
							escapedOpens[name] = escapedOpens[name] - 1
							if escapedOpens[name] == 0 {
								delete(escapedOpens, name)
							}
						} else if len(blockStack) > 0 && blockStack[len(blockStack)-1] == name {
							blockStack = blockStack[:len(blockStack)-1]
							out.WriteString(template[start:i])
						} else {
							// Stray close (e.g. literal "{{/g}}" in SVG) — escape so no OpenEndBlock
							out.WriteString(literalClose)
						}
					} else {
						if name != "" && contentTrim != "" && contentTrim[0] == '#' {
							blockStack = append(blockStack, name)
						}
						out.WriteString(template[start:i])
					}
					break
				}
				i++
			}
			if !foundClose {
				out.WriteString(literalOpen)
				out.WriteString(template[contentStart:])
				return out.String()
			}
			continue
		}
		out.WriteByte(template[i])
		i++
	}
	return out.String()
}

// normalizeFormatDateCalls adds the default format string "DD MMM YYYY" to any
// {{formatDate expr}} call that is missing the second argument. This is a
// template pre-processor — it rewrites the template text before raymond parses
// it, avoiding the "wrong number of arguments" error from the raymond library
// which does not support optional positional args. (Bug #92)
//
// Matches:  {{formatDate data.leaseStartDate}}     → {{formatDate data.leaseStartDate "DD MMM YYYY"}}
// Skips:    {{formatDate data.dueDate "DD/MM/YYYY"}} → unchanged (already has format)
var formatDateOneArgRe = regexp.MustCompile(`\{\{formatDate\s+([^}"]+?)\s*\}\}`)

func normalizeFormatDateCalls(template string) string {
	return formatDateOneArgRe.ReplaceAllString(template, `{{formatDate $1 "DD MMM YYYY"}}`)
}

// normalizeFormatCurrencyCalls passes the document's currency to formatCurrency
// calls that give only the amount. The helper needs both, and the Handlebars
// library has no optional arguments, so such a call failed the whole render
// (the platform receipt, contract, proposal & invoice, work order and owner
// statement templates, and any agency copy of them). The currency comes from
// the document data's "currency", available at the root inside loops too.
//
// Matches:  {{formatCurrency data.amountPaid}}          → {{formatCurrency data.amountPaid @root.currency}}
// Skips:    {{formatCurrency data.total data.currency}} → unchanged (already has a currency)
var formatCurrencyOneArgRe = regexp.MustCompile(`\{\{formatCurrency\s+([^}"\s]+)\s*\}\}`)

func normalizeFormatCurrencyCalls(template string) string {
	return formatCurrencyOneArgRe.ReplaceAllString(template, `{{formatCurrency $1 @root.currency}}`)
}

// normalizeDefaultFilters rewrites the filter form {{value|default:"fallback"}},
// which Handlebars cannot parse, into {{#if value}}{{value}}{{else}}fallback{{/if}}.
// Some platform templates use it in their css_content (brand colours); without
// the rewrite, applying that CSS fails the render.
var defaultFilterRe = regexp.MustCompile(`\{\{\s*([\w.@/]+)\s*\|\s*default:\s*"([^"]*)"\s*\}\}`)

func normalizeDefaultFilters(template string) string {
	return defaultFilterRe.ReplaceAllString(template, `{{#if $1}}{{$1}}{{else}}$2{{/if}}`)
}

// Render renders a Handlebars template with the provided context
func (e *HandlebarsEngine) Render(template string, context *RenderContext) (string, error) {
	if template == "" {
		return "", fmt.Errorf("template is required")
	}

	if context == nil {
		return "", fmt.Errorf("render context is required")
	}

	// Merge Handlebars blocks fragmented by HTML/SVG tags (e.g. canvas <tspan> splits)
	template = defragmentMustacheBlocks(template)
	// Preprocess so mustache blocks that contain '<' (e.g. SVG/HTML) are output as literal
	template = escapeMustacheBlocksWithAngleBrackets(template)
	// Add default format to formatDate calls missing the format argument (bug #92)
	template = normalizeFormatDateCalls(template)
	// Pass the document's currency to formatCurrency calls that give only the amount
	template = normalizeFormatCurrencyCalls(template)
	// Rewrite {{value|default:"x"}} (not Handlebars) into an #if/else
	template = normalizeDefaultFilters(template)

	// Build template data
	data := e.buildTemplateData(context)

	// Render the template
	result, err := raymond.Render(template, data)
	if err != nil {
		e.logger.Error("Failed to render template",
			sharedDomain.Field{Key: "error", Value: err.Error()},
		)
		return "", fmt.Errorf("failed to render template: %w", err)
	}

	return result, nil
}

// ValidateSyntax validates Handlebars template syntax
func (e *HandlebarsEngine) ValidateSyntax(template string) error {
	_, err := raymond.Parse(template)
	if err != nil {
		return fmt.Errorf("invalid template syntax: %w", err)
	}
	return nil
}

// buildTemplateData constructs the data structure for template rendering
func (e *HandlebarsEngine) buildTemplateData(context *RenderContext) map[string]interface{} {
	data := make(map[string]interface{})

	// Add business data
	for key, value := range context.Data {
		data[key] = value
	}

	// Provide a nested alias so templates can reference values as `data.someKey`
	// in addition to top-level `someKey`. This improves compatibility with
	// templates written against a `data` root.
	if context.Data != nil {
		data["data"] = context.Data
	}

	// Add branding data with both snake_case (canonical) and camelCase (template compat) aliases
	if context.Branding != nil {
		data["branding"] = map[string]interface{}{
			// snake_case (canonical)
			"company_name":      context.Branding.CompanyName,
			"company_tagline":   context.Branding.CompanyTagline,
			"company_email":     context.Branding.CompanyEmail,
			"company_phone":     context.Branding.CompanyPhone,
			"company_website":   context.Branding.CompanyWebsite,
			"company_address":   context.Branding.CompanyAddress,
			"tax_id":            context.Branding.TaxID,
			"logo_url":          context.Branding.LogoURL,
			"logo_width":        context.Branding.LogoWidth,
			"logo_height":       context.Branding.LogoHeight,
			"stamp_url":         context.Branding.StampURL,
			"stamp_width":       context.Branding.StampWidth,
			"stamp_height":      context.Branding.StampHeight,
			"primary_color":     context.Branding.PrimaryColor,
			"secondary_color":   context.Branding.SecondaryColor,
			"accent_color":      context.Branding.AccentColor,
			"text_color":        context.Branding.TextColor,
			"background_color":  context.Branding.BackgroundColor,
			"primary_font":      context.Branding.PrimaryFont,
			"secondary_font":    context.Branding.SecondaryFont,
			"font_size":         context.Branding.FontSize,
			"page_size":         context.Branding.PageSize,
			"page_orientation":  context.Branding.PageOrientation,
			"watermark_enabled": context.Branding.WatermarkEnabled,
			"watermark_text":    context.Branding.WatermarkText,
			"watermark_opacity": context.Branding.WatermarkOpacity,
			"footer_text":       context.Branding.FooterText,
			"footer_font_size":  context.Branding.FooterFontSize,
			"css":               e.generateBrandingCSS(context.Branding),

			// camelCase aliases for template compatibility
			"companyName":     context.Branding.CompanyName,
			"companyTagline":  context.Branding.CompanyTagline,
			"companyEmail":    context.Branding.CompanyEmail,
			"companyPhone":    context.Branding.CompanyPhone,
			"companyWebsite":  context.Branding.CompanyWebsite,
			"companyAddress":  context.Branding.CompanyAddress,
			"taxId":           context.Branding.TaxID,
			"logoUrl":         context.Branding.LogoURL,
			"logoWidth":       context.Branding.LogoWidth,
			"logoHeight":      context.Branding.LogoHeight,
			"stampUrl":        context.Branding.StampURL,
			"stampWidth":      context.Branding.StampWidth,
			"stampHeight":     context.Branding.StampHeight,
			"primaryColor":    context.Branding.PrimaryColor,
			"secondaryColor":  context.Branding.SecondaryColor,
			"accentColor":     context.Branding.AccentColor,
			"textColor":       context.Branding.TextColor,
			"backgroundColor": context.Branding.BackgroundColor,
			"primaryFont":     context.Branding.PrimaryFont,
			"secondaryFont":   context.Branding.SecondaryFont,
			"fontSize":        context.Branding.FontSize,
			"pageSize":        context.Branding.PageSize,
			"pageOrientation": context.Branding.PageOrientation,
			"watermarkEnabled": context.Branding.WatermarkEnabled,
			"watermarkText":    context.Branding.WatermarkText,
			"watermarkOpacity": context.Branding.WatermarkOpacity,
			"footerText":       context.Branding.FooterText,
			"footerFontSize":   context.Branding.FooterFontSize,

			// Short aliases used by templates (e.g., branding.phone, branding.email)
			"address": context.Branding.CompanyAddress,
			"phone":   context.Branding.CompanyPhone,
			"email":   context.Branding.CompanyEmail,
			"website": context.Branding.CompanyWebsite,
		}
	}

	if context.Agency != nil {
		agency := make(map[string]interface{}, len(context.Agency))
		for k, v := range context.Agency {
			agency[k] = v
		}
		if own, ok := context.Data["agency"].(map[string]interface{}); ok {
			for k, v := range own {
				agency[k] = v
			}
			// data.agency.* must see the same object.
			dataCopy := make(map[string]interface{}, len(context.Data))
			for k, v := range context.Data {
				dataCopy[k] = v
			}
			dataCopy["agency"] = agency
			data["data"] = dataCopy
		}
		data["agency"] = agency
	}

	// Some templates (e.g. the termination notice) read branding as `brand.*`.
	if b, ok := data["branding"]; ok {
		if _, taken := data["brand"]; !taken {
			data["brand"] = b
		}
	}

	// Add language
	data["language"] = context.Language

	// Add metadata
	if context.Metadata != nil {
		for key, value := range context.Metadata {
			data[key] = value
		}
	}

	return data
}

// generateBrandingCSS generates CSS from branding settings
func (e *HandlebarsEngine) generateBrandingCSS(branding *domain.BrandSettings) string {
	if branding == nil {
		return ""
	}

	css := fmt.Sprintf(`
		body {
			font-family: %s, sans-serif;
			color: %s;
			font-size: %dpt;
			background-color: %s;
		}
		.primary-color { color: %s; }
		.secondary-color { color: %s; }
		.accent-color { color: %s; }
		.bg-primary { background-color: %s; }
		.bg-secondary { background-color: %s; }
		.font-secondary { font-family: %s, sans-serif; }
	`,
		branding.PrimaryFont,
		branding.TextColor,
		branding.FontSize,
		branding.BackgroundColor,
		branding.PrimaryColor,
		branding.SecondaryColor,
		branding.AccentColor,
		branding.PrimaryColor,
		branding.SecondaryColor,
		branding.SecondaryFont,
	)

	return css
}

// registerHelpers registers all custom Handlebars helpers
func (e *HandlebarsEngine) registerHelpers() {
	// Date formatting helper — always requires 2 arguments: date and format string.
	// Usage: {{formatDate date "DD MMM YYYY"}}
	// Note: All templates must pass the format string explicitly. Templates missing
	// the format string should be fixed via Goose migration (see bug #92).
	raymond.RegisterHelper("formatDate", func(date interface{}, format string) string {
		if format == "" {
			format = "DD MMM YYYY"
		}
		return formatDateHelper(date, format)
	})
	// format_date: the snake_case name some templates use (e.g. the termination
	// notice); without it those dates rendered empty.
	raymond.RegisterHelper("format_date", func(date interface{}, format string) string {
		if format == "" {
			format = "DD MMM YYYY"
		}
		return formatDateHelper(date, format)
	})

	// Currency formatting helper
	// Locale is derived from currency: XOF/CFA → French, otherwise from locale= hash param
	raymond.RegisterHelper("formatCurrency", func(amount interface{}, currency string, options *raymond.Options) string {
		locale := localeForCurrency(currency)
		if options != nil && options.HashProp("locale") != nil {
			locale = options.HashStr("locale")
		}
		return formatCurrencyHelper(amount, currency, locale)
	})

	// Number formatting helper
	raymond.RegisterHelper("formatNumber", func(number interface{}, decimals int, options *raymond.Options) string {
		locale := "en"
		if options != nil && options.HashProp("locale") != nil {
			locale = options.HashStr("locale")
		}
		return formatNumberHelper(number, decimals, locale)
	})

	// Translation helper (i18n)
	raymond.RegisterHelper("t", func(key string, options *raymond.Options) string {
		locale := "en"
		if options != nil && options.HashProp("locale") != nil {
			locale = options.HashStr("locale")
		}
		return translateHelper(key, locale)
	})

	// Comparison helpers return a boolean, for use as a subexpression:
	// {{#if (eq language "fr")}}…{{/if}}. They used to render options.Fn(), which
	// inside a subexpression is the enclosing #if block's content, never empty,
	// so every such condition was true (English documents showed their French
	// text, every status badge showed). No template uses them as blocks
	// ({{#eq a b}}…{{/eq}}).
	booleanHelper := func(predicate func(a, b interface{}) bool) func(a, b interface{}) bool {
		return predicate
	}

	raymond.RegisterHelper("eq", booleanHelper(func(a, b interface{}) bool {
		return fmt.Sprintf("%v", a) == fmt.Sprintf("%v", b)
	}))

	raymond.RegisterHelper("ne", booleanHelper(func(a, b interface{}) bool {
		return fmt.Sprintf("%v", a) != fmt.Sprintf("%v", b)
	}))

	raymond.RegisterHelper("gt", booleanHelper(func(a, b interface{}) bool {
		return compareNumbers(a, b) > 0
	}))

	raymond.RegisterHelper("gte", booleanHelper(func(a, b interface{}) bool {
		return compareNumbers(a, b) >= 0
	}))

	raymond.RegisterHelper("lt", booleanHelper(func(a, b interface{}) bool {
		return compareNumbers(a, b) < 0
	}))

	raymond.RegisterHelper("lte", booleanHelper(func(a, b interface{}) bool {
		return compareNumbers(a, b) <= 0
	}))

	// String helpers
	raymond.RegisterHelper("uppercase", func(s string) string {
		return strings.ToUpper(s)
	})

	// upperCase: the spelling some platform templates use (receipt, inspection,
	// work order); without it their render fails.
	raymond.RegisterHelper("upperCase", func(s string) string {
		return strings.ToUpper(s)
	})

	raymond.RegisterHelper("lowercase", func(s string) string {
		return strings.ToLower(s)
	})

	raymond.RegisterHelper("capitalize", func(s string) string {
		if s == "" {
			return ""
		}
		return strings.ToUpper(s[:1]) + strings.ToLower(s[1:])
	})

	raymond.RegisterHelper("trim", func(s string) string {
		return strings.TrimSpace(s)
	})

	// Array/Collection helpers
	raymond.RegisterHelper("length", func(arr interface{}) int {
		switch v := arr.(type) {
		case []interface{}:
			return len(v)
		case []string:
			return len(v)
		case []int:
			return len(v)
		case map[string]interface{}:
			return len(v)
		default:
			// Typed slices and maps (the assemblers hand over []map[string]interface{}).
			if rv := reflect.ValueOf(arr); rv.IsValid() && (rv.Kind() == reflect.Slice || rv.Kind() == reflect.Map) {
				return rv.Len()
			}
			return 0
		}
	})

	raymond.RegisterHelper("join", func(arr interface{}, separator string) string {
		switch v := arr.(type) {
		case []interface{}:
			strs := make([]string, len(v))
			for i, item := range v {
				strs[i] = fmt.Sprintf("%v", item)
			}
			return strings.Join(strs, separator)
		case []string:
			return strings.Join(v, separator)
		default:
			return ""
		}
	})

	// Math helpers
	raymond.RegisterHelper("add", func(a, b interface{}) float64 {
		return toFloat64(a) + toFloat64(b)
	})

	raymond.RegisterHelper("subtract", func(a, b interface{}) float64 {
		return toFloat64(a) - toFloat64(b)
	})

	raymond.RegisterHelper("multiply", func(a, b interface{}) float64 {
		return toFloat64(a) * toFloat64(b)
	})

	raymond.RegisterHelper("divide", func(a, b interface{}) float64 {
		bVal := toFloat64(b)
		if bVal == 0 {
			return 0
		}
		return toFloat64(a) / bVal
	})
}

// Helper functions

func formatDateHelper(date interface{}, format string) string {
	var t time.Time

	switch v := date.(type) {
	case time.Time:
		t = v
	case string:
		// Try to parse string date
		parsed, err := time.Parse(time.RFC3339, v)
		if err != nil {
			// Try other common formats
			formats := []string{
				"2006-01-02",
				"2006-01-02 15:04:05",
				"02/01/2006",
				"01/02/2006",
			}
			for _, f := range formats {
				if parsed, err := time.Parse(f, v); err == nil {
					t = parsed
					break
				}
			}
		} else {
			t = parsed
		}
	default:
		return fmt.Sprintf("%v", date)
	}

	// Format conversion
	switch format {
	case "DD/MM/YYYY":
		return t.Format("02/01/2006")
	case "DD/MM/YYYY HH:mm":
		return t.Format("02/01/2006 15:04")
	case "MM/DD/YYYY":
		return t.Format("01/02/2006")
	case "YYYY-MM-DD":
		return t.Format("2006-01-02")
	case "DD MMM YYYY":
		return t.Format("02 Jan 2006")
	case "DD MMMM YYYY":
		return t.Format("02 January 2006")
	case "full":
		return t.Format("Monday, January 2, 2006")
	default:
		return t.Format(format)
	}
}

// localeForCurrency returns the default locale for a currency code.
// Francophone African currencies (XOF, XAF) default to French formatting.
func localeForCurrency(currency string) string {
	switch currency {
	case "XOF", "XAF", "CFA":
		return "fr"
	default:
		return "en"
	}
}

func formatCurrencyHelper(amount interface{}, currency string, locale string) string {
	value := toFloat64(amount)

	var decimals int
	switch currency {
	case "XOF", "CFA":
		decimals = 0 // West African CFA franc has no decimal
	default:
		decimals = 2
	}

	formatted := formatNumberHelper(value, decimals, locale)

	switch currency {
	case "XOF", "CFA":
		return fmt.Sprintf("%s FCFA", formatted)
	case "EUR":
		return fmt.Sprintf("€%s", formatted)
	case "USD":
		return fmt.Sprintf("$%s", formatted)
	case "GBP":
		return fmt.Sprintf("£%s", formatted)
	case "":
		return formatted // no currency known: the number alone
	default:
		return fmt.Sprintf("%s %s", formatted, currency)
	}
}

func formatNumberHelper(number interface{}, decimals int, locale string) string {
	value := toFloat64(number)

	// Get printer for locale
	var p *message.Printer
	switch locale {
	case "fr":
		p = message.NewPrinter(language.French)
	default:
		p = message.NewPrinter(language.English)
	}

	format := fmt.Sprintf("%%.%df", decimals)
	return p.Sprintf(format, value)
}

func translateHelper(key string, locale string) string {
	// Simple translation map - in production, integrate with existing i18n system
	translations := map[string]map[string]string{
		"en": {
			"invoice":       "Invoice",
			"date":          "Date",
			"due_date":      "Due Date",
			"bill_to":       "Bill To",
			"description":   "Description",
			"quantity":      "Quantity",
			"unit_price":    "Unit Price",
			"total":         "Total",
			"subtotal":      "Subtotal",
			"tax":           "Tax",
			"discount":      "Discount",
			"phone":         "Phone",
			"email":         "Email",
			"notes":         "Notes",
			"payment_terms": "Payment Terms",
		},
		"fr": {
			"invoice":       "Facture",
			"date":          "Date",
			"due_date":      "Date d'échéance",
			"bill_to":       "Facturer à",
			"description":   "Description",
			"quantity":      "Quantité",
			"unit_price":    "Prix unitaire",
			"total":         "Total",
			"subtotal":      "Sous-total",
			"tax":           "Taxe",
			"discount":      "Remise",
			"phone":         "Téléphone",
			"email":         "E-mail",
			"notes":         "Notes",
			"payment_terms": "Conditions de paiement",
		},
	}

	if localeMap, ok := translations[locale]; ok {
		if translation, ok := localeMap[key]; ok {
			return translation
		}
	}

	// Fallback to key if no translation found
	return key
}

func compareNumbers(a, b interface{}) int {
	aVal := toFloat64(a)
	bVal := toFloat64(b)

	if aVal > bVal {
		return 1
	} else if aVal < bVal {
		return -1
	}
	return 0
}

func toFloat64(v interface{}) float64 {
	switch val := v.(type) {
	case float64:
		return val
	case float32:
		return float64(val)
	case int:
		return float64(val)
	case int32:
		return float64(val)
	case int64:
		return float64(val)
	case string:
		// Try to parse string as float
		var f float64
		fmt.Sscanf(val, "%f", &f)
		return f
	default:
		return 0
	}
}
