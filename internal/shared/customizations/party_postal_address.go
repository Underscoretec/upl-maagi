package customizations

import (
	"regexp"
	"strings"

	"maagi/internal/shared/domain"
)

// party_postal_address.go — the postal address of owners and renters read and checked against the
// agency's country (owner and renter onboarding redesign §3.7). The pack's postal_address schema names the
// parts, how they print (format), how a one-line address reads (parse) and who is asked for it (parties).

// Parties the pack may ask a postal address of.
const (
	PostalAddressOwner              = "owner"
	PostalAddressOwnerOrganization  = "owner_organization"
	PostalAddressRenter             = "renter"
	PostalAddressRenterOrganization = "renter_organization"
)

var placeholder = regexp.MustCompile(`\{([a-z][a-z0-9_]*)\}`)

// AsksPostalAddress reports whether the agency's country asks the postal address of an owner or a renter
// (role "owner" or "renter"), organisation or not.
func (v PartyVocabulary) AsksPostalAddress(role string, organization bool) bool {
	if v.PostalAddressSchema == nil {
		return false
	}
	for _, p := range v.PostalAddressSchema.Parties {
		if p == role || (organization && p == role+"_organization") {
			return true
		}
	}
	return false
}

// PostalAddress normalizes a postal address and checks it against the country: parts trimmed, only the
// pack's parts, the required ones present, each matching its pattern; with no parts, the line is read
// with the pack's parse. The line is rebuilt from the format. An empty address yields (nil, true). A
// country without the schema keeps the line as typed and drops the parts.
func (v PartyVocabulary) PostalAddress(in *domain.PostalAddress) (*domain.PostalAddress, bool) {
	if in.IsEmpty() {
		return nil, true
	}
	schema := v.PostalAddressSchema
	if schema == nil {
		return &domain.PostalAddress{Line: strings.Join(strings.Fields(in.Line), " ")}, true
	}
	fields := map[string]string{}
	for k, val := range in.Fields {
		if val = strings.Join(strings.Fields(val), " "); val != "" {
			fields[k] = val
		}
	}
	if len(fields) == 0 {
		parsed, ok := v.parsePostalLine(in.Line)
		if !ok {
			return nil, false
		}
		fields = parsed
	}
	known := map[string]UISchemaField{}
	for _, f := range schema.Fields {
		known[f.Key] = f
	}
	for k := range fields {
		if _, ok := known[k]; !ok {
			return nil, false
		}
	}
	for _, f := range schema.Fields {
		val, present := fields[f.Key]
		if !present {
			if f.Required {
				return nil, false
			}
			continue
		}
		if len(f.Options) > 0 && !hasOption(f.Options, val) {
			return nil, false
		}
		if f.Validation != nil && f.Validation.Pattern != "" {
			re, err := regexp.Compile(f.Validation.Pattern)
			if err != nil || !re.MatchString(val) {
				return nil, false
			}
		}
	}
	return &domain.PostalAddress{Fields: fields, Line: v.formatPostal(fields)}, true
}

// ParsePostalLine reads a one-line postal address with the pack's parse ("08 Bp 2422 Abidjan 08"); false
// when the country has no parse or the line does not read.
func (v PartyVocabulary) ParsePostalLine(line string) (*domain.PostalAddress, bool) {
	if v.PostalAddressSchema == nil || strings.TrimSpace(line) == "" {
		return nil, false
	}
	return v.PostalAddress(&domain.PostalAddress{Line: line})
}

func (v PartyVocabulary) parsePostalLine(line string) (map[string]string, bool) {
	line = strings.Join(strings.Fields(line), " ")
	if v.PostalAddressSchema.Parse == "" || line == "" {
		return nil, false
	}
	re, err := regexp.Compile(v.PostalAddressSchema.Parse)
	if err != nil {
		return nil, false
	}
	m := re.FindStringSubmatch(line)
	if m == nil {
		return nil, false
	}
	out := map[string]string{}
	for k, v := range v.PostalAddressSchema.ParseValues {
		out[k] = v
	}
	for i, name := range re.SubexpNames() {
		if name != "" && strings.TrimSpace(m[i]) != "" {
			out[name] = strings.TrimSpace(m[i])
		}
	}
	return out, true
}

// formatPostal prints the parts with the pack's format (the one FormatBy picks, if any), one printed line
// per template line; a part left empty drops its placeholder and an empty line is dropped. Without a
// format the parts print on one line in schema order.
func (v PartyVocabulary) formatPostal(fields map[string]string) string {
	schema := v.PostalAddressSchema
	template := schema.Format
	if schema.FormatBy != "" {
		if t, ok := schema.Formats[fields[schema.FormatBy]]; ok {
			template = t
		}
	}
	if template == "" {
		parts := []string{}
		for _, f := range schema.Fields {
			if val := fields[f.Key]; val != "" && len(f.Options) == 0 {
				parts = append(parts, val)
			}
		}
		return strings.Join(parts, " ")
	}
	lines := []string{}
	for _, line := range strings.Split(template, "\n") {
		out := placeholder.ReplaceAllStringFunc(line, func(p string) string {
			return fields[p[1:len(p)-1]]
		})
		if out = strings.Join(strings.Fields(out), " "); out != "" {
			lines = append(lines, out)
		}
	}
	return strings.Join(lines, "\n")
}
