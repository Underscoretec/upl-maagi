package domain

import "strings"

// party_category.go — the category of an owner, renter or prospect (owner and renter onboarding redesign
// §3.1). One vocabulary for every role: the code is stable, its label comes from the country pack (UI
// schemas owner_category and renter_category) and the translations. Whether a category is a natural
// person or an organisation is fixed here, not by the pack, because naming and tax depend on it.

// Party categories offered to new owners and renters.
const (
	PartyCategoryIndividual           = "individual"
	PartyCategoryIndividualEnterprise = "individual_enterprise"
	PartyCategoryCompany              = "company"
	PartyCategoryNonprofit            = "nonprofit"
	PartyCategoryPublicBody           = "public_body"
	PartyCategoryOtherOrganization    = "other_organization"
)

// PartyCategorySuccession is an estate (succession, ayants droit): a collective owner account named by
// its label ("Ayants droit de feu ...") that acts through a representative (owner and renter onboarding
// redesign §3.5). Owners only. Not a natural person, but taxed as one unless its tax profile says
// otherwise (D5).
const PartyCategorySuccession = "succession"

// Owner categories kept so that no stored record breaks; not offered in Côte d'Ivoire. Indivision records
// are reviewed into successions.
const (
	PartyCategoryTrust        = "trust"
	PartyCategoryPartnership  = "partnership"
	PartyCategoryJointTenancy = "joint_tenancy"
)

// Renter categories replaced by nonprofit and public_body (same meaning); still read on input.
const (
	legacyRenterAssociation = "association"
	legacyRenterGovernment  = "government"
)

// ErrCodeInvalidPartyCategory is the API error code for an unknown category; the frontend localizes it.
const ErrCodeInvalidPartyCategory = "invalid_party_category"

// PartyCategories lists the categories offered to new owners and renters, in display order.
var PartyCategories = []string{
	PartyCategoryIndividual, PartyCategoryIndividualEnterprise, PartyCategoryCompany,
	PartyCategoryNonprofit, PartyCategoryPublicBody, PartyCategoryOtherOrganization,
}

// OwnerCategories lists every category an owner may store: the offered ones and the kept ones.
var OwnerCategories = append(append([]string{}, PartyCategories...),
	PartyCategorySuccession, PartyCategoryTrust, PartyCategoryPartnership, PartyCategoryJointTenancy)

// RenterCategories lists every category a renter may store.
var RenterCategories = PartyCategories

// IsNaturalPersonCategory reports whether a category is a natural person (a private individual or a sole
// proprietor). Every other known category is an organisation.
func IsNaturalPersonCategory(category string) bool {
	switch category {
	case PartyCategoryIndividual, PartyCategoryIndividualEnterprise:
		return true
	}
	return false
}

// IsOrganizationCategory reports whether a known category is an organisation (it is named by its company
// name and acts through a representative).
func IsOrganizationCategory(category string) bool {
	return IsOwnerCategory(category) && !IsNaturalPersonCategory(category)
}

// IsOwnerCategory reports whether an owner may store the category.
func IsOwnerCategory(category string) bool { return containsCategory(OwnerCategories, category) }

// IsRenterCategory reports whether a renter may store the category.
func IsRenterCategory(category string) bool { return containsCategory(RenterCategories, category) }

func containsCategory(list []string, category string) bool {
	for _, c := range list {
		if c == category {
			return true
		}
	}
	return false
}

// oldCategoryCodes are codes the platform used before the shared categories and still reads.
var oldCategoryCodes = map[string]string{
	legacyRenterAssociation: PartyCategoryNonprofit,
	legacyRenterGovernment:  PartyCategoryPublicBody,
	"corporate":             PartyCategoryCompany,
}

// ParsePartyCategory maps a category code or an old code (association, government, corporate) to a
// category; case and surrounding spaces are ignored. Labels and spellings ("Particulier", "EI") are country
// vocabulary: they live in the country pack (customizations.PartyVocabulary). An empty input yields
// ("", true); anything else yields ("", false). Whether the role may store the result is for the caller
// to check (IsOwnerCategory, IsRenterCategory).
func ParsePartyCategory(raw string) (string, bool) {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		return "", true
	}
	if code, ok := oldCategoryCodes[s]; ok {
		return code, true
	}
	if IsOwnerCategory(s) {
		return s, true
	}
	return "", false
}
