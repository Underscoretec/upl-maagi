package domain

// PersonSalutation is the owner's title code when the owner is a natural person;
// empty for an organisation (and when none is set).
func (o *Owner) PersonSalutation() string {
	if o == nil {
		return ""
	}
	if !o.IsPerson() {
		return ""
	}
	return o.Salutation
}
