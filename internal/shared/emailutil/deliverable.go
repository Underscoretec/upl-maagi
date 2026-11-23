// Package emailutil holds small, dependency-free helpers for reasoning about
// email addresses across modules.
package emailutil

import "strings"

// placeholderDomains are the synthetic e-mail domains MAAGI assigns to imported
// renters who have no real address on file (e.g. a renter created from a lease
// import that carried only a phone number). Mail sent to these never leaves the
// building, so we treat them as non-deliverable: the renter can still read their
// avis in the portal, but the agency's "Send" action must be gated off.
//
// Sources: import processors generate `<digits>@imported.local`; older/legacy
// imports and the current KCRA data use `<phone>@no-email.com`.
var placeholderDomains = map[string]struct{}{
	"imported.local":  {},
	"no-email.com":    {},
	"no-email.local":  {},
	"noemail.com":     {},
	"placeholder.com": {},
	"example.com":     {},
	"example.local":   {},
	"localhost":       {},
}

// IsDeliverable reports whether an email address is a real, sendable address —
// i.e. non-empty, syntactically plausible (one "@", a non-empty local part and a
// dotted domain), and NOT one of MAAGI's synthetic placeholder domains.
//
// This is intentionally conservative rather than RFC-complete: its only job is to
// decide whether it is worth attempting delivery, so a false negative (skip a
// weird-but-valid address) is safer than a false positive (bounce, or worse,
// silently mail a placeholder inbox).
func IsDeliverable(email string) bool {
	e := strings.TrimSpace(strings.ToLower(email))
	if e == "" {
		return false
	}
	at := strings.LastIndex(e, "@")
	if at <= 0 || at == len(e)-1 {
		return false // no "@", empty local part, or empty domain
	}
	domain := e[at+1:]
	if !strings.Contains(domain, ".") {
		return false // domains we can actually deliver to are dotted
	}
	if _, isPlaceholder := placeholderDomains[domain]; isPlaceholder {
		return false
	}
	return true
}
