package processors

import (
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Renters may share a phone number or a placeholder email (family members, a
// company's staff), so a row reuses an existing renter found by contact only
// when the names also match. Names compare ignoring case, accents and word
// order; a person's name and a company name are both considered.

// nameKey reduces a name to its sorted, accent-free, lower-case words.
func nameKey(parts ...string) string {
	var words []string
	for _, p := range parts {
		decomposed := norm.NFD.String(strings.ToLower(p))
		var b strings.Builder
		for _, r := range decomposed {
			switch {
			case unicode.Is(unicode.Mn, r):
				// drop accents
			case unicode.IsLetter(r) || unicode.IsDigit(r):
				b.WriteRune(r)
			default:
				b.WriteRune(' ')
			}
		}
		words = append(words, strings.Fields(b.String())...)
	}
	sort.Strings(words)
	return strings.Join(words, " ")
}

// rowRenterNameKeys returns the name keys a combo row carries (person, company).
func rowRenterNameKeys(record map[string]string) []string {
	return nonEmptyKeys(
		nameKey(record["renter_first_name"], record["renter_last_name"]),
		nameKey(record["renter_company_name"]),
	)
}

func nonEmptyKeys(keys ...string) []string {
	out := keys[:0]
	for _, k := range keys {
		if k != "" {
			out = append(out, k)
		}
	}
	return out
}

// sameRenterName reports whether a row names the same renter as an existing
// one (person name parts and company name). A row without any name matches on
// contact alone, as before.
func sameRenterName(rowKeys []string, firstName, lastName, companyName string) bool {
	if len(rowKeys) == 0 {
		return true
	}
	for _, pk := range nonEmptyKeys(nameKey(firstName, lastName), nameKey(companyName)) {
		for _, rk := range rowKeys {
			if pk == rk {
				return true
			}
		}
	}
	return false
}

// placeholderSuffix makes a placeholder email unique to the row's renter.
func placeholderSuffix(record map[string]string) string {
	if id := strings.TrimSpace(record["legacy_renter_id"]); id != "" {
		return "r" + id
	}
	return fmt.Sprintf("r%d", time.Now().UnixNano())
}
