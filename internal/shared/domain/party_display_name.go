package domain

import "strings"

// PartyDisplayName formats a party's name with its salutation for a document or
// statement language ("fr" prints French forms, anything else English).
//
//   - A person: "Mme Affoué Kouamé".
//   - A company: "SCI Kncig, représentée par M. Kouassi" (EN "SCI Kncig,
//     represented by Mr Kouassi"). The salutation belongs to the representative.
//     Without a representative name the company name stands alone.
//
// An empty or unknown salutation prints no title and no stray space.
func PartyDisplayName(name, salutation, representative, lang string, isCompany bool) string {
	label := SalutationLabel(salutation, lang)
	name = strings.TrimSpace(name)
	representative = strings.TrimSpace(representative)
	if !isCompany {
		return joinTitle(label, name)
	}
	if representative == "" {
		return name
	}
	by := ", represented by "
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(lang)), "fr") {
		by = ", représentée par "
	}
	return name + by + joinTitle(label, representative)
}

func joinTitle(label, name string) string {
	if label == "" {
		return name
	}
	if name == "" {
		return ""
	}
	return label + " " + name
}
