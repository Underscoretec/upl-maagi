package customizations

import (
	"testing"

	"maagi/internal/shared/domain"
)

// An address with a kind (post office box or street), lines, locality and country, printed per kind — the
// shape a pack declares (Côte d'Ivoire's).
func lineSchema() *UISchema {
	return &UISchema{
		Fields: []UISchemaField{
			{Key: "kind", Input: "select", Required: true, Options: []UISchemaFieldOption{{Value: "po_box"}, {Value: "street"}}},
			{Key: "line1", Input: "text", Required: true},
			{Key: "line2", Input: "text"},
			{Key: "locality", Input: "text", Required: true},
			{Key: "region", Input: "text"},
			{Key: "postal_code", Input: "text"},
			{Key: "country", Input: "country", Validation: &UISchemaValidation{Pattern: `^[A-Z]{2}$`}},
		},
		Format:      "{line1}\n{line2}\n{postal_code} {locality}\n{region}",
		FormatBy:    "kind",
		Formats:     map[string]string{"po_box": "{line2}\n{line1} {postal_code} {locality}\n{region}"},
		Parse:       `(?i)^(?P<line1>(?:[0-9]{1,2} )?B\.? ?P\.? ?[0-9]{1,6}) (?P<locality>\pL[\pL0-9 '’.-]*)$`,
		ParseValues: map[string]string{"kind": "po_box"},
		Parties:     []string{PostalAddressOwner, PostalAddressRenterOrganization},
	}
}

func TestPostalAddress(t *testing.T) {
	v := PartyVocabulary{PostalAddressSchema: lineSchema()}
	for line, want := range map[string]string{
		"08 Bp 2422 Abidjan 08":    "08 Bp 2422 Abidjan 08",
		"Bp 1452 Daloa":            "Bp 1452 Daloa",
		"Bp 687 Abidjan Cidex Iii": "Bp 687 Abidjan Cidex Iii",
		"01 B.P. 4684 Abidjan 01":  "01 B.P. 4684 Abidjan 01",
	} {
		got, ok := v.ParsePostalLine(line)
		if !ok || got.Line != want || got.Fields["kind"] != "po_box" {
			t.Errorf("%q: %v %+v, want %q", line, ok, got, want)
		}
	}
	got, _ := v.ParsePostalLine("08 Bp 2422 Abidjan 08")
	if got.Fields["line1"] != "08 Bp 2422" || got.Fields["locality"] != "Abidjan 08" {
		t.Errorf("parts as typed, leading zeros kept: %+v", got.Fields)
	}
	if _, ok := v.ParsePostalLine("Cocody Angré 8e tranche"); ok {
		t.Error("a street address is not a post office box")
	}
	box, ok := v.PostalAddress(&domain.PostalAddress{Fields: map[string]string{"kind": "po_box", "line1": "01 BP 2456", "line2": "c/o Awa Koné", "locality": "Abidjan 01"}})
	if !ok || box.Line != "c/o Awa Koné\n01 BP 2456 Abidjan 01" {
		t.Errorf("a box with a care-of line: %v %q", ok, box.Line)
	}
	street, ok := v.PostalAddress(&domain.PostalAddress{Fields: map[string]string{"kind": "street", "line1": "12 rue des Jardins", "line2": "Apt 3", "locality": "Abidjan 01"}})
	if !ok || street.Line != "12 rue des Jardins\nApt 3\nAbidjan 01" {
		t.Errorf("a street, one line each: %v %q", ok, street.Line)
	}
	abroad, ok := v.PostalAddress(&domain.PostalAddress{Fields: map[string]string{"kind": "street", "line1": "5 rue de Rivoli", "postal_code": "75001", "locality": "Paris", "country": "FR"}})
	if !ok || abroad.Line != "5 rue de Rivoli\n75001 Paris" {
		t.Errorf("abroad: %v %q", ok, abroad.Line)
	}
	for name, bad := range map[string]map[string]string{
		"no locality":  {"kind": "po_box", "line1": "01 BP 1"},
		"unknown kind": {"kind": "boat", "line1": "x", "locality": "y"},
		"bad country":  {"kind": "street", "line1": "x", "locality": "y", "country": "France"},
		"unknown part": {"kind": "street", "line1": "x", "locality": "y", "zone": "08"},
	} {
		if _, ok := v.PostalAddress(&domain.PostalAddress{Fields: bad}); ok {
			t.Errorf("%s accepted", name)
		}
	}
	if got, ok := v.PostalAddress(&domain.PostalAddress{}); !ok || got != nil {
		t.Error("an empty address is none")
	}
	if !v.AsksPostalAddress("owner", false) || !v.AsksPostalAddress("renter", true) || v.AsksPostalAddress("renter", false) {
		t.Error("asked of owners and organisation renters only")
	}
	none := PartyVocabulary{}
	if got, ok := none.PostalAddress(&domain.PostalAddress{Line: " 12  rue X "}); !ok || got.Line != "12 rue X" || none.AsksPostalAddress("owner", false) {
		t.Errorf("a country without the schema keeps the line: %+v", got)
	}
}
