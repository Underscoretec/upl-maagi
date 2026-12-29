package processors

import (
	"fmt"
	"strings"
	"time"

	ownerServices "maagi/internal/modules/owner/application/services"
	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/shared/domain"
)

// warnDeathDateUnreadable flags a date of death that is not YYYY-MM-DD; the succession is kept without it.
const warnDeathDateUnreadable = "warning_death_date_unreadable"

// succession_import.go — an imported succession owner (owner and renter onboarding redesign §3.8): its case
// opens verified with its representative verified, so a migrated estate's payouts are not held and nothing
// is asked for evidence. The deceased's name and date of death are optional columns.

// importSuccession returns how an imported succession's case opens (nil for any other owner type), reading
// the optional deceasedColumn and deathDateColumn (YYYY-MM-DD; another format is left out with a row warning).
func importSuccession(record map[string]string, ownerType, deceasedColumn, deathDateColumn string, result *importDomain.ProcessResult) *ownerServices.SuccessionOpening {
	if ownerType != domain.PartyCategorySuccession {
		return nil
	}
	opening := &ownerServices.SuccessionOpening{Verified: true, DeceasedName: strings.TrimSpace(record[deceasedColumn])}
	if raw := strings.TrimSpace(record[deathDateColumn]); raw != "" {
		d, err := time.Parse("2006-01-02", raw)
		if err != nil {
			setImportWarning(result, warnDeathDateUnreadable,
				fmt.Sprintf("%s %q is not a date in the format YYYY-MM-DD; it is left empty", deathDateColumn, raw),
				map[string]string{"column": deathDateColumn, "value": raw})
		} else {
			opening.DeathDate = &d
		}
	}
	return opening
}
