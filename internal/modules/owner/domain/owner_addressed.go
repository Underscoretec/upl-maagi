package domain

import (
	"strings"

	sharedDomain "maagi/internal/shared/domain"
)

// How an owner is named in documents and messages, in a language ("fr" prints
// French titles, anything else English). One rule, as on screen: a person with
// their title; a company, trust or co-ownership by its name, its title being
// its manager's. titles is the agency's choice (localization.party_titles):
// false names everyone without a title.

func (o *Owner) isPerson() bool {
	return o.OwnerType == "" || o.OwnerType == string(OwnerTypeIndividual)
}

// TitledName is the owner's name as written in a document: "Mme Néné Balde",
// or "SCI X, représentée par M. Kouassi" (the company alone without a manager).
func (o *Owner) TitledName(lang string, titles bool) string {
	if o.isPerson() {
		return sharedDomain.PartyDisplayName(o.GetFullName(), titleCode(o.Salutation, titles), "", lang, false)
	}
	return sharedDomain.PartyDisplayName(o.GetFullName(), titleCode(o.ManagerSalutation, titles), o.ManagerName, lang, true)
}

// AddressedAs is who a message is addressed to: the titled person, or a
// company's manager ("M. Kouassi"); a company without one by its name.
func (o *Owner) AddressedAs(lang string, titles bool) string {
	if o.isPerson() {
		return sharedDomain.PartyDisplayName(o.GetFullName(), titleCode(o.Salutation, titles), "", lang, false)
	}
	if manager := strings.TrimSpace(o.ManagerName); manager != "" {
		return sharedDomain.PartyDisplayName(manager, titleCode(o.ManagerSalutation, titles), "", lang, false)
	}
	return strings.TrimSpace(o.GetFullName())
}

// Civility is the owner's own title in the language ("Mme"); none for a company.
func (o *Owner) Civility(lang string, titles bool) string {
	if !titles || !o.isPerson() {
		return ""
	}
	return sharedDomain.SalutationLabel(o.Salutation, lang)
}

// titleCode is the code when titles are shown, else "".
func titleCode(code string, titles bool) string {
	if !titles {
		return ""
	}
	return code
}
