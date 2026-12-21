package documentgen

import (
	ownerDomain "maagi/internal/modules/owner/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// Party civility for documents. A party's salutation code is printed in the
// document language ("M.", "Mme" in French; "Mr", "Mrs" in English). `civility`
// is the title of the person named; `representative_civility` is the title of
// the representative the party is addressed through (a company renter's contact
// person, an owner's manager). Empty when there is none.

// renterCivility returns (civility, representative_civility) for a renter. A
// company renter's salutation belongs to its contact person, so it is the
// representative's civility and the company itself has none. An agency that
// does not name people with their title (localization.party_titles) gets none.
func renterCivility(renter *rentalDomain.Renter, lang string, titles bool) (civility, representativeCivility string) {
	if renter == nil || renter.Salutation == nil || !titles {
		return "", ""
	}
	label := sharedDomain.SalutationLabel(*renter.Salutation, lang)
	if renter.RenterType.IsCompanyType() {
		return "", label
	}
	return label, ""
}

// ownerCivility returns (civility, representative_civility) for an owner: the
// owner's own title, and its manager's (none when the agency shows no titles).
func ownerCivility(owner *ownerDomain.Owner, lang string, titles bool) (civility, representativeCivility string) {
	if owner == nil || !titles {
		return "", ""
	}
	return sharedDomain.SalutationLabel(owner.Salutation, lang),
		sharedDomain.SalutationLabel(owner.ManagerSalutation, lang)
}

// documentLanguage returns options["language"], defaulting to French (the
// agencies' document language).
func documentLanguage(options map[string]interface{}) string {
	if l, ok := options["language"].(string); ok && l != "" {
		return l
	}
	return "fr"
}
