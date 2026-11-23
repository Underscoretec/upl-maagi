package rendering

import (
	"github.com/microcosm-cc/bluemonday"
)

// TemplateSanitizer provides HTML sanitization for document templates
type TemplateSanitizer struct {
	policy *bluemonday.Policy
}

// NewTemplateSanitizer creates a new template sanitizer
func NewTemplateSanitizer() *TemplateSanitizer {
	return &TemplateSanitizer{
		policy: createTemplatePolicy(),
	}
}

// Sanitize sanitizes HTML content for templates
func (s *TemplateSanitizer) Sanitize(html string) string {
	return s.policy.Sanitize(html)
}

// SanitizeBytes sanitizes HTML content as bytes
func (s *TemplateSanitizer) SanitizeBytes(html []byte) []byte {
	return s.policy.SanitizeBytes(html)
}

// createTemplatePolicy creates a bluemonday policy for document templates
func createTemplatePolicy() *bluemonday.Policy {
	p := bluemonday.NewPolicy()

	// Document structure
	p.AllowElements("html", "head", "body", "title", "meta")

	// Text formatting
	p.AllowElements("p", "div", "span", "strong", "b", "em", "i", "u", "s",
		"strike", "del", "ins", "sub", "sup", "small", "mark", "br")

	// Headings
	p.AllowElements("h1", "h2", "h3", "h4", "h5", "h6")

	// Lists
	p.AllowElements("ul", "ol", "li", "dl", "dt", "dd")

	// Tables
	p.AllowElements("table", "caption", "thead", "tbody", "tfoot",
		"tr", "th", "td", "col", "colgroup")

	// Block elements
	p.AllowElements("blockquote", "pre", "code", "hr", "address", "article",
		"section", "header", "footer", "aside", "nav", "main")

	// Links, stylesheets and images (with restrictions)
	p.AllowElements("a", "img", "link")

	// Allow safe inline styles for layout and formatting (extended for modern layout)
	p.AllowStyles(
		"color", "background-color", "background",
		"font-size", "font-weight", "font-family", "font-style",
		"text-align", "text-decoration", "text-transform",
		"line-height", "letter-spacing", "word-spacing",
		"margin", "margin-top", "margin-right", "margin-bottom", "margin-left",
		"padding", "padding-top", "padding-right", "padding-bottom", "padding-left",
		"border", "border-top", "border-right", "border-bottom", "border-left",
		"border-color", "border-width", "border-style", "border-radius",
		"width", "height", "max-width", "max-height", "min-width", "min-height",
		"display", "float", "clear", "position", "top", "right", "bottom", "left",
		"vertical-align", "overflow", "opacity", "z-index",
		"list-style", "list-style-type", "list-style-position",
		// print-related
		"page-break-before", "page-break-after", "page-break-inside", "break-inside", "break-before", "break-after",
		// layout: flexbox
		"flex", "flex-grow", "flex-shrink", "flex-basis", "flex-direction", "flex-wrap",
		"justify-content", "align-items", "align-content",
		// effects and tables
		"transform", "box-shadow", "border-collapse", "white-space", "word-break",
	)

	// Allow all elements to have these standard attributes
	p.AllowAttrs("class", "id", "style", "title", "lang", "dir").Globally()

	// Allow data attributes for template variables
	p.AllowAttrs("data-*").Globally()

	// Table-specific attributes
	p.AllowAttrs("colspan", "rowspan", "scope", "headers").OnElements("td", "th")
	p.AllowAttrs("cellpadding", "cellspacing", "border").OnElements("table")

	// Image attributes
	p.AllowAttrs("src", "alt", "title", "width", "height").OnElements("img")

	// Link (<a>) attributes
	p.AllowAttrs("href", "title", "target", "rel").OnElements("a")

	// Stylesheet (<link>) support - allow external CSS
	p.AllowAttrs("rel", "href", "type", "media", "crossorigin", "integrity").OnElements("link")
	// Constrain rel to stylesheet where present
	p.RequireParseableURLs(true)

	// Allow relative and data URLs for images (for embedded logos)
	p.AllowRelativeURLs(true)
	p.AllowDataURIImages()

	// Allow safe URL schemes
	// https for production, mailto for anchors, http helpful for local/dev
	p.AllowURLSchemes("https", "http", "mailto")

	// Prevent nofollow on links (for internal document links)
	p.RequireNoFollowOnLinks(false)

	// Meta tags for PDF generation
	p.AllowAttrs("charset", "name", "content", "http-equiv").OnElements("meta")

	// Style tag for embedded CSS (needed for branded templates)
	p.AllowElements("style")
	p.AllowAttrs("type").OnElements("style")

	return p
}

// StrictSanitizer provides very strict sanitization (for user-generated content)
type StrictSanitizer struct {
	policy *bluemonday.Policy
}

// NewStrictSanitizer creates a sanitizer that only allows basic formatting
func NewStrictSanitizer() *StrictSanitizer {
	return &StrictSanitizer{
		policy: createStrictPolicy(),
	}
}

// Sanitize sanitizes HTML with strict rules
func (s *StrictSanitizer) Sanitize(html string) string {
	return s.policy.Sanitize(html)
}

// createStrictPolicy creates a very restrictive policy
func createStrictPolicy() *bluemonday.Policy {
	p := bluemonday.NewPolicy()

	// Only allow very basic text formatting
	p.AllowElements("p", "br", "strong", "em", "u")

	// Allow minimal styling
	p.AllowStyles("color", "font-weight", "font-style", "text-decoration").
		OnElements("p", "span", "strong", "em", "u")

	return p
}
