package processors

import (
	"context"
	"fmt"
	"strings"

	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
)

// postal_address_import.go — the postal address of an imported owner or renter (owner and renter
// onboarding redesign §3.7), read with the agency's country pack: a postal address column typed on one
// line, or a street column whose value is in fact a post office box ("08 Bp 2422 Abidjan 08").

// warnPostalAddressUnreadable flags a postal address the country cannot read; the row is kept without it.
const warnPostalAddressUnreadable = "warning_postal_address_unreadable"

// importPostalAddress returns the row's postal address and the street to keep. A value in postalColumn is
// read with the country's one-line reading (an unreadable one is left empty with a warning). Without it, a
// streetColumn value that reads as a postal address becomes the postal address, and the street is left
// empty. streetColumn may be "" (renters have no street).
func importPostalAddress(ctx context.Context, record map[string]string, result *importDomain.ProcessResult, postalColumn, streetColumn string) (*domain.PostalAddress, string) {
	v := customizations.PartyVocabularyFrom(ctx)
	street := ""
	if streetColumn != "" {
		street = strings.TrimSpace(record[streetColumn])
	}
	if raw := strings.TrimSpace(record[postalColumn]); raw != "" {
		a, ok := v.PostalAddress(&domain.PostalAddress{Line: raw})
		if !ok {
			setImportWarning(result, warnPostalAddressUnreadable,
				fmt.Sprintf("%s %q is not a postal address of the agency's country; it is left empty", postalColumn, raw),
				map[string]string{"column": postalColumn, "value": raw})
			return nil, street
		}
		return a, street
	}
	if street != "" {
		if a, ok := v.ParsePostalLine(street); ok {
			return a, ""
		}
	}
	return nil, street
}
