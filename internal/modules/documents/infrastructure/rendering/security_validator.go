package rendering

import (
	"fmt"
	"regexp"
	"strings"

	"maagi/internal/modules/documents/domain"
	sharedDomain "maagi/internal/shared/domain"

	"github.com/microcosm-cc/bluemonday"
)

// SecurityValidator validates templates for security issues
type SecurityValidator struct {
	maxTemplateSize    int
	maxNestingDepth    int
	blacklistedTags    []string
	blacklistedHelpers []string
	logger             sharedDomain.Logger
}

// NewSecurityValidator creates a new security validator
func NewSecurityValidator(logger sharedDomain.Logger) *SecurityValidator {
	return &SecurityValidator{
		maxTemplateSize: 512000, // 500KB
		maxNestingDepth: 10,
		blacklistedTags: []string{
			"<script",
			"<iframe",
			"<embed",
			"<object",
			"<applet",
			// Note: <meta>, <link>, and <base> are allowed for PDF document templates
			// "<meta",
			// "<link",
			// "<base",
			"javascript:",
			"onerror=",
			"onload=",
			"onclick=",
			"onmouseover=",
			"onfocus=",
		},
		blacklistedHelpers: []string{
			"exec",
			"eval",
			"system",
			"readFile",
			"writeFile",
			"require",
			"import",
		},
		logger: logger,
	}
}

// ValidateTemplate validates a template for security issues
func (v *SecurityValidator) ValidateTemplate(htmlTemplate string) []domain.SecurityIssue {
	issues := []domain.SecurityIssue{}

	// 1. Check template size
	if len(htmlTemplate) > v.maxTemplateSize {
		issues = append(issues, domain.SecurityIssue{
			Severity: "high",
			Message:  fmt.Sprintf("Template exceeds maximum size of %d bytes", v.maxTemplateSize),
			Line:     0,
		})
	}

	// 2. Check for blacklisted HTML tags
	lowerTemplate := strings.ToLower(htmlTemplate)
	for _, tag := range v.blacklistedTags {
		if strings.Contains(lowerTemplate, tag) {
			issues = append(issues, domain.SecurityIssue{
				Severity: "critical",
				Message:  fmt.Sprintf("Blacklisted tag/attribute detected: %s", tag),
				Line:     v.findLineNumber(htmlTemplate, tag),
			})
		}
	}

	// 3. Check for dangerous Handlebars helpers
	for _, helper := range v.blacklistedHelpers {
		pattern := fmt.Sprintf(`\{\{%s`, helper)
		if matched, _ := regexp.MatchString(pattern, htmlTemplate); matched {
			issues = append(issues, domain.SecurityIssue{
				Severity: "critical",
				Message:  fmt.Sprintf("Blacklisted helper detected: %s", helper),
				Line:     v.findLineNumber(htmlTemplate, helper),
			})
		}
	}

	// 4. Check nesting depth
	depth := v.calculateNestingDepth(htmlTemplate)
	if depth > v.maxNestingDepth {
		issues = append(issues, domain.SecurityIssue{
			Severity: "medium",
			Message:  fmt.Sprintf("Template nesting depth (%d) exceeds limit (%d)", depth, v.maxNestingDepth),
			Line:     0,
		})
	}

	// 5. Check for file system access attempts
	fileAccessPatterns := []string{
		`\.\./`,
		`/etc/`,
		`/proc/`,
		`C:\\`,
		`file://`,
	}
	for _, pattern := range fileAccessPatterns {
		if strings.Contains(htmlTemplate, pattern) {
			issues = append(issues, domain.SecurityIssue{
				Severity: "critical",
				Message:  fmt.Sprintf("File system access pattern detected: %s", pattern),
				Line:     v.findLineNumber(htmlTemplate, pattern),
			})
		}
	}

	// 6. Check for data exfiltration attempts
	exfiltrationPatterns := []string{
		`fetch\(`,
		`XMLHttpRequest`,
		`<form`,
		`action=`,
	}
	for _, pattern := range exfiltrationPatterns {
		if matched, _ := regexp.MatchString(pattern, lowerTemplate); matched {
			issues = append(issues, domain.SecurityIssue{
				Severity: "high",
				Message:  fmt.Sprintf("Potential data exfiltration pattern detected: %s", pattern),
				Line:     v.findLineNumber(htmlTemplate, pattern),
			})
		}
	}

	if len(issues) > 0 {
		v.logger.Warn("Security issues detected in template",
			sharedDomain.Field{Key: "issue_count", Value: len(issues)},
		)
	}

	return issues
}

// SanitizeHTML sanitizes HTML content
func (v *SecurityValidator) SanitizeHTML(html string) string {
	// Create a strict policy for document templates
	p := bluemonday.NewPolicy()

	// Allow safe formatting tags
	p.AllowElements("p", "div", "span", "strong", "em", "u", "br",
		"h1", "h2", "h3", "h4", "h5", "h6",
		"table", "thead", "tbody", "tfoot", "tr", "th", "td",
		"ul", "ol", "li", "dl", "dt", "dd",
		"hr", "blockquote", "pre", "code",
		"a", "img")

	// Allow safe inline styles
	p.AllowStyles("color", "font-size", "font-weight", "font-family", "text-align",
		"background-color", "margin", "padding", "border", "width", "height",
		"display", "float", "clear")

	// Allow specific attributes
	p.AllowAttrs("src", "alt", "title").OnElements("img")
	p.AllowAttrs("href", "title", "target").OnElements("a")
	p.AllowAttrs("colspan", "rowspan").OnElements("td", "th")
	p.AllowAttrs("style", "class", "id").OnElements("div", "span", "p", "table", "tr", "td", "th")

	// Require URLs to be safe
	p.RequireNoFollowOnLinks(false)
	p.AllowRelativeURLs(true)

	return p.Sanitize(html)
}

// ValidateSyntax validates Handlebars syntax
func (v *SecurityValidator) ValidateSyntax(template string) []domain.ValidationError {
	errors := []domain.ValidationError{}

	// Check for unclosed Handlebars tags
	openCount := strings.Count(template, "{{")
	closeCount := strings.Count(template, "}}")
	if openCount != closeCount {
		errors = append(errors, domain.ValidationError{
			Line:    0,
			Column:  0,
			Message: fmt.Sprintf("Mismatched Handlebars tags: %d open, %d close", openCount, closeCount),
		})
	}

	// Check for unclosed HTML tags (basic check)
	htmlTagPattern := regexp.MustCompile(`<([a-zA-Z][a-zA-Z0-9]*)[^>]*>`)
	closeTagPattern := regexp.MustCompile(`</([a-zA-Z][a-zA-Z0-9]*)>`)

	openTags := htmlTagPattern.FindAllStringSubmatch(template, -1)
	closeTags := closeTagPattern.FindAllStringSubmatch(template, -1)

	// Build tag counts
	tagCounts := make(map[string]int)
	// HTML and SVG/XML elements that are self-closing (no </tag> pair).
	// Canvas-exported templates (Fabric.js toSVG) produce SVG with self-closing elements.
	selfClosingTags := map[string]bool{
		"br": true, "hr": true, "img": true, "input": true, "meta": true, "link": true,
		"path": true, "circle": true, "ellipse": true, "line": true, "rect": true,
		"polyline": true, "polygon": true, "use": true, "image": true, "stop": true,
	}

	for _, match := range openTags {
		if len(match) > 1 {
			tag := strings.ToLower(match[1])
			if !selfClosingTags[tag] {
				tagCounts[tag]++
			}
		}
	}

	for _, match := range closeTags {
		if len(match) > 1 {
			tag := strings.ToLower(match[1])
			if selfClosingTags[tag] {
				// Self-closing elements don't have matching </tag>; ignore stray closing tags (e.g. SVG export).
				continue
			}
			tagCounts[tag]--
		}
	}

	// Check for unclosed tags
	for tag, count := range tagCounts {
		if count != 0 {
			errors = append(errors, domain.ValidationError{
				Line:    0,
				Column:  0,
				Message: fmt.Sprintf("Unclosed HTML tag: <%s> (balance: %d)", tag, count),
			})
		}
	}

	return errors
}

// calculateNestingDepth calculates the maximum nesting depth of Handlebars blocks
func (v *SecurityValidator) calculateNestingDepth(template string) int {
	maxDepth := 0
	currentDepth := 0

	// Simple depth calculation based on {{#if}}, {{#each}}, etc.
	blockOpenPattern := regexp.MustCompile(`\{\{#[a-zA-Z]+`)
	blockClosePattern := regexp.MustCompile(`\{\{/[a-zA-Z]+`)

	lines := strings.Split(template, "\n")
	for _, line := range lines {
		opens := len(blockOpenPattern.FindAllString(line, -1))
		closes := len(blockClosePattern.FindAllString(line, -1))

		currentDepth += opens
		if currentDepth > maxDepth {
			maxDepth = currentDepth
		}
		currentDepth -= closes
	}

	return maxDepth
}

// findLineNumber finds the line number where a pattern appears
func (v *SecurityValidator) findLineNumber(template string, pattern string) int {
	lines := strings.Split(template, "\n")
	for i, line := range lines {
		if strings.Contains(strings.ToLower(line), strings.ToLower(pattern)) {
			return i + 1
		}
	}
	return 0
}
