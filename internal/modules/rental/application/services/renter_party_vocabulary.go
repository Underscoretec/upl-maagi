package services

import (
	"strings"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
)

// renter_party_vocabulary.go — how a renter's category, legal form and tax number are read and checked
// against the agency's country vocabulary (owner and renter onboarding redesign §3, §4).

// WithPartyVocabulary wires the country vocabulary used to parse and check renter categories and legal forms.
func (s *RenterProfileService) WithPartyVocabulary(r customizations.PartyVocabularyResolver) *RenterProfileService {
	s.vocabulary = r
	return s
}

// renterCategory maps a renter type input to a renter category the agency's country accepts (empty stays
// empty: individual by default); current (the stored category) is always kept.
func renterCategory(v customizations.PartyVocabulary, raw string, current rentalDomain.RenterType) (rentalDomain.RenterType, error) {
	if current != "" && strings.TrimSpace(raw) == string(current) {
		return current, nil
	}
	code, ok := v.RenterCategory(raw)
	if !ok {
		return "", domain.NewDomainError(domain.ErrCodeInvalidPartyCategory, "the renter type is not a category of the agency's country")
	}
	return rentalDomain.RenterType(code), nil
}

// renterPostalAddress checks a postal address against the agency's country (nil for none).
func renterPostalAddress(v customizations.PartyVocabulary, in *domain.PostalAddress) (*domain.PostalAddress, error) {
	a, ok := v.PostalAddress(in)
	if !ok {
		return nil, domain.NewDomainError(domain.ErrCodeInvalidPostalAddress, "the postal address does not match the agency's country")
	}
	return a, nil
}

// renterTaxNumber checks a tax number against the country's format: nil for a private individual or an
// empty input.
func renterTaxNumber(v customizations.PartyVocabulary, renterType rentalDomain.RenterType, raw string) (*string, error) {
	if renterType == rentalDomain.RenterTypeIndividual {
		return nil, nil
	}
	n, ok := v.TaxNumber(raw)
	if !ok {
		return nil, domain.NewDomainError(customizations.ErrCodeInvalidTaxNumber, "the tax number does not match the country's format")
	}
	if n == "" {
		return nil, nil
	}
	return &n, nil
}

// renterLegalForm maps a legal form input to one the agency's country offers: nil for a natural person or
// an empty input; current is always kept.
func renterLegalForm(v customizations.PartyVocabulary, renterType rentalDomain.RenterType, raw string, current *string) (*string, error) {
	if !renterType.IsCompanyType() {
		return nil, nil
	}
	if current != nil && *current != "" && strings.TrimSpace(raw) == *current {
		return current, nil
	}
	code, ok := v.LegalForm(raw)
	if !ok {
		return nil, domain.NewDomainError(domain.ErrCodeInvalidLegalForm, "the legal form is not one of the agency's country")
	}
	if code == "" {
		return nil, nil
	}
	return &code, nil
}
