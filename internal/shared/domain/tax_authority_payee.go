package domain

import "strings"

// tax_authority_payee.go — the stable payee identity of the tax authority (property tax redesign P0.4a).
//
// The tax authority has no record of its own: a Payment Center payment to it names a synthetic payee. The
// authority pays out its receipts per accounting post (country pack tax.authority.accounting_posts), so the
// payee is one accounting post of one agency, and every payment to that post shares one payee id: payments
// group per post and the post's bank account is saved once. The id is derived, never stored: the tax module
// serves it with the authority's posts and the financial module derives the same id when a payment names a
// post. An empty post code is the authority itself, for a payment that names no post.

// TaxAuthorityPayeeID returns the payee id of an accounting post of the tax authority for an agency.
func TaxAuthorityPayeeID(tenantID ID, postCode string) ID {
	return IDFromName("tax_authority_payee:" + tenantID.String() + ":" + strings.ToUpper(strings.TrimSpace(postCode)))
}
