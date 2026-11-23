// Package customizations — renter_document_culture.go
//
// RenterDocumentCulture is the shared wire type for the renter
// document-culture knob: whether a tenant's renter-facing, per-period
// document is presented as notice-first ("avis d'échéance" is the
// customer-facing artifact, the invoice stays an internal AR record) or
// invoice-first (the invoice itself is presented to the renter).
//
// This makes the system's current DE-FACTO behaviour (notice-first for
// every tenant, francophone/OHADA conventions) an EXPLICIT, resolvable
// setting instead of an unstated assumption baked into the renter-
// statement/avis code paths. See
// docs/proposals/agency/renter-statements-and-document-culture.md §2.
//
// Resolution ladder (L0 → L1 → L2), mirrored by
// tenant/application/resolvers.RenterDocumentCultureResolver:
//
//	L0 — Code default: notice_first (DefaultRenterDocumentCulture).
//	L1 — Country pack: config.defaults.renter_document_culture.
//	L2 — Tenant override: tenant.organizations.settings.renter_document_culture.
//
// Deliberately a single scalar enum, NOT a catalog — this is the
// customizations-framework "config + resolver + read" pattern, not a new
// DB table. This increment does NOT wire any behavioral gating of document
// rendering/sending off this value; it only makes the setting explicit and
// readable. Consumer wiring (actually branching avis vs. invoice
// presentation on this value) is a separate, future increment.
package customizations

// RenterDocumentCulture is a closed string enum. Values are snake_case to
// match the API/JSONB convention used by every other customizations wire
// type in this package (see PaymentMethodDef, etc.).
type RenterDocumentCulture string

const (
	// RenterDocumentCultureNoticeFirst: the periodic notice/statement
	// ("avis") is the customer-facing, authoritative per-period document;
	// the invoice is an internal AR record. Default for FR/OHADA/FCFA
	// tenants — matches today's de-facto behaviour.
	RenterDocumentCultureNoticeFirst RenterDocumentCulture = "notice_first"
	// RenterDocumentCultureInvoiceFirst: the invoice itself is the
	// customer-facing document presented to the renter.
	RenterDocumentCultureInvoiceFirst RenterDocumentCulture = "invoice_first"
)

// DefaultRenterDocumentCulture is the L0 platform floor. Load-bearing
// constant — matches the system's current de-facto notice-first behaviour,
// so introducing this knob changes no tenant's observed behaviour (there is
// no consumer wiring yet; see package doc).
const DefaultRenterDocumentCulture = RenterDocumentCultureNoticeFirst

// IsValid reports whether the value is one of the declared enum members.
// The zero value ("") is NOT valid — callers resolving a stored value must
// treat "" as "not set" (fall through to the next layer), not as a valid
// choice.
func (c RenterDocumentCulture) IsValid() bool {
	switch c {
	case RenterDocumentCultureNoticeFirst, RenterDocumentCultureInvoiceFirst:
		return true
	default:
		return false
	}
}
