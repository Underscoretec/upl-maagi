package domain

import (
	"regexp"
	"strings"
)

// legal_form.go — how an organisation owner or renter is organised (owner and renter onboarding redesign
// §3.2): a code of the country pack's legal forms (UI schema business_registration, field legal_form), such
// as sarl, sas, gie, sci or other. The pack lists the forms offered per country, with their labels and
// aliases; the platform only folds an input into the code's shape. Natural persons have none.

// ErrCodeInvalidLegalForm is the API error code for a legal form that is not a code, or one given to a
// natural person; the frontend localizes it.
const ErrCodeInvalidLegalForm = "invalid_legal_form"

var legalFormCode = regexp.MustCompile(`^[a-z][a-z0-9_]{0,39}$`)

// IsValidLegalFormCode reports whether code has the shape of a legal form code; empty is valid (none).
func IsValidLegalFormCode(code string) bool { return code == "" || legalFormCode.MatchString(code) }

// ParseLegalForm folds an input into the shape of a legal form code ("SARL" -> sarl, "S.A.S" -> sas): lower
// case, no accents or dots, spaces and dashes as underscores. Country labels and aliases ("Société civile
// immobilière", "Autre") live in the country pack (customizations.PartyVocabulary). An empty input yields
// ("", true); an input that cannot be a code yields ("", false).
func ParseLegalForm(raw string) (string, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", true
	}
	s = salutationAccents.Replace(strings.ToLower(s))
	s = strings.ReplaceAll(s, ".", "")
	s = strings.Join(strings.FieldsFunc(s, func(r rune) bool { return r == ' ' || r == '-' || r == '_' }), "_")
	if !legalFormCode.MatchString(s) {
		return "", false
	}
	return s, true
}
