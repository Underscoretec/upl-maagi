package processors

import (
	"context"
	"fmt"
	"strings"

	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
)

// party_category_import.go — owner and renter types and legal forms in import files (owner and renter
// onboarding redesign §6). A file may give a code, an old code (association, government, corporate) or a
// label or alias of the agency's country ("Particulier", "EI", "S.C.I" in Côte d'Ivoire); the country's
// labels come from its pack (customizations.PartyVocabulary), carried in the row's context. Case and accents
// are ignored. An empty type is an individual.

// partyVocabularyAware gives a processor the agency's country vocabulary: ProcessRecord resolves it once per
// row and carries it in the context the parsing helpers read.
type partyVocabularyAware struct {
	vocabulary customizations.PartyVocabularyResolver
}

// SetPartyVocabulary wires the country vocabulary resolver.
func (a *partyVocabularyAware) SetPartyVocabulary(r customizations.PartyVocabularyResolver) {
	a.vocabulary = r
}

// vocabularyContext returns ctx carrying the tenant's country vocabulary.
func (a *partyVocabularyAware) vocabularyContext(ctx context.Context, tenantID sharedDomain.ID) (context.Context, error) {
	v, err := customizations.ResolvePartyVocabulary(ctx, a.vocabulary, tenantID)
	if err != nil {
		return ctx, fmt.Errorf("resolve the country vocabulary: %w", err)
	}
	return customizations.WithPartyVocabulary(ctx, v), nil
}

// invalidRenterTypeMessage and invalidOwnerTypeMessage are the row errors for an unknown type.
const (
	invalidRenterTypeMessage = "invalid renter_type (must be a renter category of the agency's country: a code or its label)"
	invalidOwnerTypeMessage  = "invalid owner_type (must be an owner category of the agency's country: a code or its label)"
)

// importRenterCategory maps a file's renter type to a renter category. ok is false for a value that is not
// one; the trimmed value is then returned for the error message.
func importRenterCategory(ctx context.Context, raw string) (string, bool) {
	return importCategory(raw, customizations.PartyVocabularyFrom(ctx).RenterCategory)
}

// importOwnerCategory maps a file's owner type to an owner category (indivision is kept as joint_tenancy
// and reviewed into a succession later).
func importOwnerCategory(ctx context.Context, raw string) (string, bool) {
	return importCategory(raw, customizations.PartyVocabularyFrom(ctx).OwnerCategory)
}

func importCategory(raw string, parse func(string) (string, bool)) (string, bool) {
	code, ok := parse(raw)
	if !ok {
		return strings.TrimSpace(raw), false
	}
	if code == "" {
		return sharedDomain.PartyCategoryIndividual, true
	}
	return code, true
}

// isOrganizationCategory reports whether a category is an organisation (company name required) rather
// than a natural person (first and last name required).
func isOrganizationCategory(category string) bool {
	return sharedDomain.IsOrganizationCategory(category)
}

// warnCapacityUnknown flags a representative capacity the country does not have; the row is kept without it.
const warnCapacityUnknown = "warning_capacity_unknown"

// importRepresentativeCapacity reads a capacity column (in which capacity the representative named in
// nameColumn acts: manager, director, heir...) and returns the country's capacity code it names. Without a
// representative it is ignored; a value the country does not have is left empty with a row warning.
func importRepresentativeCapacity(ctx context.Context, record map[string]string, result *importDomain.ProcessResult, column, nameColumn string) string {
	raw := strings.TrimSpace(record[column])
	if raw == "" || strings.TrimSpace(record[nameColumn]) == "" {
		return ""
	}
	code, ok := customizations.PartyVocabularyFrom(ctx).RepresentativeCapacity(raw)
	if !ok || code == "" {
		setImportWarning(result, warnCapacityUnknown,
			fmt.Sprintf("%s %q is not a representative capacity; it is left empty", column, raw),
			map[string]string{"column": column, "value": raw})
		return ""
	}
	return code
}

// warnTaxNumberInvalid flags a tax number that does not match the country's format; the row is kept without it.
const warnTaxNumberInvalid = "warning_tax_number_invalid"

// importRenterTaxNumber reads an organisation renter's tax number (Côte d'Ivoire: the NCC) in the country's
// format; one that does not match is left empty with a row warning.
func importRenterTaxNumber(ctx context.Context, record map[string]string, result *importDomain.ProcessResult, column string) string {
	raw := strings.TrimSpace(record[column])
	if raw == "" {
		return ""
	}
	n, ok := customizations.PartyVocabularyFrom(ctx).TaxNumber(raw)
	if !ok {
		setImportWarning(result, warnTaxNumberInvalid,
			fmt.Sprintf("%s %q does not match the country's tax number format; it is left empty", column, raw),
			map[string]string{"column": column, "value": raw})
		return ""
	}
	return n
}

// warnLegalFormUnknown flags a legal form the country does not have; the row is kept without it.
const warnLegalFormUnknown = "warning_legal_form_unknown"

// importLegalForm reads a legal form column (the first of columns that has a value) for an organisation
// and returns the code of the country's legal form it names. A natural person gets none; a value the
// country does not have is left empty with a row warning.
func importLegalForm(ctx context.Context, record map[string]string, category string, result *importDomain.ProcessResult, columns ...string) string {
	raw := firstNonEmpty(record, columns...)
	if raw == "" || !isOrganizationCategory(category) {
		return ""
	}
	code, ok := customizations.PartyVocabularyFrom(ctx).LegalForm(raw)
	if !ok {
		setImportWarning(result, warnLegalFormUnknown,
			fmt.Sprintf("%s %q is not a legal form; it is left empty", columns[0], raw),
			map[string]string{"column": columns[0], "value": raw})
		return ""
	}
	return code
}
