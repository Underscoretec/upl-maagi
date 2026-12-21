package domain

// PersonSalutation is the owner's title code when the owner is an individual;
// empty for a company, trust or any other non-individual (and when none is set).
func (o *Owner) PersonSalutation() string {
	if o == nil {
		return ""
	}
	if o.OwnerType != "" && o.OwnerType != string(OwnerTypeIndividual) {
		return ""
	}
	return o.Salutation
}
