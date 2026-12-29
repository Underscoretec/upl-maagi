package customizations

import (
	"context"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"

	"maagi/internal/shared/domain"
)

// party_vocabulary.go — the country vocabulary of owners and renters (owner and renter onboarding redesign
// §4): which categories and legal forms an agency's country offers, and how agencies spell them. It comes
// from the country pack's UI schemas owner_category, renter_category and business_registration (field
// legal_form), so no country's labels or rules leak into another country. The platform only knows the
// codes (shared domain PartyCategory*, legal form code shape) and the old codes it still reads.

// Schema names and field keys of the vocabulary in the pack.
const (
	SchemaOwnerCategory        = "owner_category"
	SchemaRenterCategory       = "renter_category"
	SchemaBusinessRegistration = "business_registration"
	SchemaPartyTaxIdentity     = "party_tax_identity"
	SchemaPostalAddress        = "postal_address"
	SchemaRepresentativeCap    = "representative_capacity"
	fieldCapacity              = "capacity"
	fieldCategory              = "category"
	fieldLegalForm             = "legal_form"
	fieldTaxNumber             = "tax_number"
)

// ErrCodeInvalidTaxNumber is the API error code for a tax number that does not match the country's format.
const ErrCodeInvalidTaxNumber = "invalid_tax_number"

// PartyVocabulary is one country's vocabulary. A nil list means the country's pack does not declare it:
// every platform code is accepted (categories) or every well-formed code (legal forms), with no labels.
type PartyVocabulary struct {
	OwnerCategories  []UISchemaFieldOption
	RenterCategories []UISchemaFieldOption
	LegalForms       []UISchemaFieldOption
	// RepresentativeCapacities lists the capacities a representative acts in (Côte d'Ivoire: gérant,
	// président, directeur général...); nil when the country does not declare them.
	RepresentativeCapacities []UISchemaFieldOption
	// TaxNumberField describes the tax number of owners and renters (Côte d'Ivoire: the NCC, its label
	// and format); nil when the country does not declare it (any number up to 40 characters).
	TaxNumberField *UISchemaField
	// PostalAddressSchema describes the postal address of owners and renters (its parts, print format,
	// one-line reading and who is asked for it); nil when the country asks for none.
	PostalAddressSchema *UISchema
}

// PartyVocabularyFromSchemas reads a vocabulary from a country's UI schemas (nil when the country has none).
func PartyVocabularyFromSchemas(schemas UISchemaSet) PartyVocabulary {
	field := func(schema, key string) []UISchemaFieldOption {
		s, ok := schemas[schema]
		if !ok {
			return nil
		}
		for _, f := range s.Fields {
			if f.Key == key && len(f.Options) > 0 {
				return f.Options
			}
		}
		return nil
	}
	v := PartyVocabulary{
		OwnerCategories:          field(SchemaOwnerCategory, fieldCategory),
		RenterCategories:         field(SchemaRenterCategory, fieldCategory),
		LegalForms:               field(SchemaBusinessRegistration, fieldLegalForm),
		RepresentativeCapacities: field(SchemaRepresentativeCap, fieldCapacity),
	}
	if s, ok := schemas[SchemaPostalAddress]; ok && len(s.Fields) > 0 {
		pa := s
		v.PostalAddressSchema = &pa
	}
	if s, ok := schemas[SchemaPartyTaxIdentity]; ok {
		for i := range s.Fields {
			if s.Fields[i].Key == fieldTaxNumber {
				f := s.Fields[i]
				v.TaxNumberField = &f
			}
		}
	}
	return v
}

// TaxNumber normalizes a tax number (surrounding spaces trimmed, inner runs of spaces as one, upper case)
// and checks it against the country's format. An empty input yields ("", true).
func (v PartyVocabulary) TaxNumber(raw string) (string, bool) {
	s := strings.ToUpper(strings.Join(strings.Fields(raw), " "))
	if s == "" {
		return "", true
	}
	if len(s) > 40 {
		return "", false
	}
	f := v.TaxNumberField
	if f == nil || f.Validation == nil || f.Validation.Pattern == "" {
		return s, true
	}
	re, err := regexp.Compile(f.Validation.Pattern)
	if err != nil {
		return "", false
	}
	return s, re.MatchString(s)
}

// OwnerCategory maps an input (a code, an old code, or a label or alias of the country) to an owner
// category the country accepts. An empty input yields ("", true).
func (v PartyVocabulary) OwnerCategory(raw string) (string, bool) {
	return parseCategory(raw, v.OwnerCategories, domain.IsOwnerCategory)
}

// RenterCategory maps an input to a renter category the country accepts. An empty input yields ("", true).
func (v PartyVocabulary) RenterCategory(raw string) (string, bool) {
	return parseCategory(raw, v.RenterCategories, domain.IsRenterCategory)
}

// LegalForm maps an input (a code, or a label or alias of the country: "S.C.I", "SARL") to a legal form the
// country offers; without a country list, any well-formed code. An empty input yields ("", true).
func (v PartyVocabulary) LegalForm(raw string) (string, bool) {
	if strings.TrimSpace(raw) == "" {
		return "", true
	}
	if code, ok := matchOption(raw, v.LegalForms); ok {
		return code, true
	}
	code, ok := domain.ParseLegalForm(raw)
	if !ok || code == "" {
		return "", false
	}
	if v.LegalForms == nil {
		return code, true
	}
	return code, hasOption(v.LegalForms, code)
}

var capacityCode = regexp.MustCompile(`^[a-z][a-z0-9_]{0,39}$`)

// RepresentativeCapacity maps an input (a code, its label or an alias) to a capacity the country offers.
// An empty input yields ("", true); a country without the list accepts any well-formed code.
func (v PartyVocabulary) RepresentativeCapacity(raw string) (string, bool) {
	if strings.TrimSpace(raw) == "" {
		return "", true
	}
	if code, ok := matchOption(raw, v.RepresentativeCapacities); ok {
		return code, true
	}
	if v.RepresentativeCapacities != nil {
		return "", false
	}
	code := strings.ToLower(strings.TrimSpace(raw))
	return code, capacityCode.MatchString(code)
}

func parseCategory(raw string, options []UISchemaFieldOption, platform func(string) bool) (string, bool) {
	if strings.TrimSpace(raw) == "" {
		return "", true
	}
	if code, ok := domain.ParsePartyCategory(raw); ok && code != "" {
		if options == nil {
			return code, platform(code)
		}
		return code, platform(code) && hasOption(options, code)
	}
	if code, ok := matchOption(raw, options); ok && platform(code) {
		return code, true
	}
	return "", false
}

func hasOption(options []UISchemaFieldOption, code string) bool {
	for _, o := range options {
		if o.Value == code {
			return true
		}
	}
	return false
}

// matchOption finds the option whose code, translation or alias matches the input once both are folded
// (lower case, no accents or dots, single spaces).
func matchOption(raw string, options []UISchemaFieldOption) (string, bool) {
	key := FoldLabel(raw)
	for _, o := range options {
		if FoldLabel(o.Value) == key {
			return o.Value, true
		}
		for _, t := range o.Translations {
			if FoldLabel(t) == key {
				return o.Value, true
			}
		}
		for _, a := range o.Aliases {
			if FoldLabel(a) == key {
				return o.Value, true
			}
		}
	}
	return "", false
}

var foldAccents = transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)

// FoldLabel folds a label for matching: lower case, no accents or dots, underscores, dashes and runs of
// spaces as one space.
func FoldLabel(s string) string {
	out, _, err := transform.String(foldAccents, strings.ToLower(strings.TrimSpace(s)))
	if err != nil {
		out = strings.ToLower(strings.TrimSpace(s))
	}
	out = strings.ReplaceAll(out, ".", "")
	return strings.Join(strings.FieldsFunc(out, func(r rune) bool { return r == ' ' || r == '_' || r == '-' }), " ")
}

// PartyVocabularyResolver resolves the vocabulary of a tenant's country.
type PartyVocabularyResolver interface {
	PartyVocabulary(ctx context.Context, tenantID domain.ID) (PartyVocabulary, error)
}

type partyVocabularyKey struct{}

// WithPartyVocabulary carries a resolved vocabulary in a context (an import row and the code it calls).
func WithPartyVocabulary(ctx context.Context, v PartyVocabulary) context.Context {
	return context.WithValue(ctx, partyVocabularyKey{}, v)
}

// PartyVocabularyFrom returns the vocabulary carried by a context (the platform one when none: codes only).
func PartyVocabularyFrom(ctx context.Context) PartyVocabulary {
	if v, ok := ctx.Value(partyVocabularyKey{}).(PartyVocabulary); ok {
		return v
	}
	return PartyVocabulary{}
}

// ResolvePartyVocabulary resolves a tenant's vocabulary with r, or returns the platform one when r is nil.
// A resolution error is returned: a country rule must never be silently skipped.
func ResolvePartyVocabulary(ctx context.Context, r PartyVocabularyResolver, tenantID domain.ID) (PartyVocabulary, error) {
	if r == nil {
		return PartyVocabulary{}, nil
	}
	return r.PartyVocabulary(ctx, tenantID)
}
