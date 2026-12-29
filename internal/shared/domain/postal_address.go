package domain

import "strings"

// postal_address.go — a postal address (owner and renter onboarding redesign §3.7): where mail is sent,
// which in some countries is a post office box rather than a street ("08 BP 2422 Abidjan 08"). Its parts
// are named by the country pack (UI schema postal_address); the platform knows none of them.

// ErrCodeInvalidPostalAddress is the API error code for a postal address the agency's country refuses.
const ErrCodeInvalidPostalAddress = "invalid_postal_address"

// PostalAddress is a postal address: its parts keyed by the country pack's field keys and the printed
// line (rebuilt from the pack's format; kept as typed when the country has no format).
type PostalAddress struct {
	Fields map[string]string `json:"fields,omitempty"`
	Line   string            `json:"line,omitempty"`
}

// IsEmpty reports whether the address has neither parts nor a line.
func (a *PostalAddress) IsEmpty() bool {
	if a == nil {
		return true
	}
	if strings.TrimSpace(a.Line) != "" {
		return false
	}
	for _, v := range a.Fields {
		if strings.TrimSpace(v) != "" {
			return false
		}
	}
	return true
}
