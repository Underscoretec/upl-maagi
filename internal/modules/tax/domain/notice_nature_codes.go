package domain

import (
	"encoding/json"
	"regexp"
	"strings"
)

// notice_nature_codes.go — the tax authority's own coding of notice lines is pack data (property tax
// redesign P0.2d, "Managing the year's tax status" point 2). A notice is entered as printed: one line per
// nature code (code, nature, base, rate, amount). The catalog entry `notice.dgi_codes` maps the codes the
// country knows to its tax components. A code the pack does not map, or maps to no component, is kept with
// the authority's label and flagged for the agency; it is never forced into a component.

// RuleKeyNatureCodes is the catalog rule key of the authority's notice line nature codes.
const RuleKeyNatureCodes = "notice.dgi_codes"

// natureCodeShape is the shape of a nature code as printed (Côte d'Ivoire: three digits).
var natureCodeShape = regexp.MustCompile(`^[0-9A-Za-z]{1,10}$`)

// NatureCode is one nature code of the authority, with the label it prints, its name per language and the
// tax component it stands for (empty when no component of the pack fits: the line stays unmapped).
type NatureCode struct {
	Code string `json:"code"`
	// Label is the nature as the authority prints it on the notice.
	Label string `json:"label"`
	// Labels names the nature per language, for the screens.
	Labels map[string]string `json:"labels,omitempty"`
	// Component is the rule set component (tax category or penalties) the code maps to; empty when none
	// fits.
	Component string `json:"component,omitempty"`
	Source    string `json:"source,omitempty"`
}

// NatureCodes is the list of a year's nature codes.
type NatureCodes []NatureCode

type natureCodesValue struct {
	Codes NatureCodes `json:"codes"`
}

func parseNatureCodes(raw json.RawMessage) (NatureCodes, error) {
	var v natureCodesValue
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, err
	}
	return v.Codes, nil
}

// NormalizeNatureCode trims a nature code as entered.
func NormalizeNatureCode(code string) string { return strings.TrimSpace(code) }

// ValidNatureCode reports whether a nature code has the accepted shape.
func ValidNatureCode(code string) bool { return natureCodeShape.MatchString(code) }

// validate checks the list on its own: codes with the accepted shape, unique, each with a label.
func (n NatureCodes) validate() error {
	seen := map[string]bool{}
	for _, c := range n {
		if !ValidNatureCode(c.Code) || seen[c.Code] {
			return NewFiscalError(ErrCodeInvalidCatalog, "nature code "+c.Code+" is invalid or repeated")
		}
		seen[c.Code] = true
		if strings.TrimSpace(c.Label) == "" {
			return NewFiscalError(ErrCodeInvalidCatalog, "nature code "+c.Code+" needs the label the authority prints")
		}
		if c.Component != "" && !componentCode.MatchString(c.Component) {
			return NewFiscalError(ErrCodeInvalidCatalog, "nature code "+c.Code+" maps to an invalid component")
		}
	}
	return nil
}

// Lookup returns a nature code of the list.
func (n NatureCodes) Lookup(code string) (NatureCode, bool) {
	code = NormalizeNatureCode(code)
	for _, c := range n {
		if c.Code == code {
			return c, true
		}
	}
	return NatureCode{}, false
}

// NatureCodeLookup returns a nature code of the rule set's year (false when the pack does not know it).
func (rs *RuleSet) NatureCodeLookup(code string) (NatureCode, bool) {
	if rs == nil {
		return NatureCode{}, false
	}
	return rs.NatureCodes.Lookup(code)
}
