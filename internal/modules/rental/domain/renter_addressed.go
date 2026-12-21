package domain

import (
	"strings"

	sharedDomain "maagi/internal/shared/domain"
)

// How a renter is named in documents and messages, in a language ("fr" prints
// French titles, anything else English). One rule, as on screen: a person with
// their title; a company by its name, its title being its contact person's.
// titles is the agency's choice (localization.party_titles): false names
// everyone without a title.

// TitledName is the renter's name as written in a document: "Mme Affoué Kouamé",
// or for a company "SCI X, représentée par M. Kouassi" (the company alone when it
// has no contact person).
func (rp *Renter) TitledName(lang string, titles bool) string {
	return sharedDomain.PartyDisplayName(rp.DisplayName(), rp.salutationCode(titles), rp.contactPerson(), lang, rp.RenterType.IsCompanyType())
}

// AddressedAs is who a message is addressed to: the titled person, or a
// company's contact person ("M. Kouassi"); a company without one by its name.
func (rp *Renter) AddressedAs(lang string, titles bool) string {
	if rp.RenterType.IsCompanyType() {
		if contact := rp.contactPerson(); contact != "" {
			return sharedDomain.PartyDisplayName(contact, rp.salutationCode(titles), "", lang, false)
		}
		return strings.TrimSpace(rp.DisplayName())
	}
	return sharedDomain.PartyDisplayName(rp.DisplayName(), rp.salutationCode(titles), "", lang, false)
}

// Civility is the renter's own title in the language ("Mme"); none for a company.
func (rp *Renter) Civility(lang string, titles bool) string {
	if rp.RenterType.IsCompanyType() {
		return ""
	}
	return sharedDomain.SalutationLabel(rp.salutationCode(titles), lang)
}

func (rp *Renter) salutationCode(titles bool) string {
	if !titles || rp.Salutation == nil {
		return ""
	}
	return *rp.Salutation
}

func (rp *Renter) contactPerson() string {
	if rp.ContactPersonName == nil {
		return ""
	}
	return strings.TrimSpace(*rp.ContactPersonName)
}
