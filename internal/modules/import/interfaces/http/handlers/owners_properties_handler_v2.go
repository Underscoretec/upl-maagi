package handlers

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	importServices "maagi/internal/modules/import/application/services"
	ownerServices "maagi/internal/modules/owner/application/services"
	propertyServices "maagi/internal/modules/property/application/services"
	rentalServices "maagi/internal/modules/rental/application/services"
	"maagi/internal/shared/domain"
)

// OwnerFacadeProvider is a function type that returns the owner service facade
// This allows the handler to always use the current facade (which may be updated with encryption support)
type OwnerFacadeProvider func() *ownerServices.OwnerServiceFacade

// OwnersPropertiesImportHandlerV2 handles combined Owners + Properties CSV import (French headers)
// This bypasses the job queue and processes synchronously for the new CSV format.
type OwnersPropertiesImportHandlerV2 struct {
	orchestrator        *importServices.ImportOrchestrator
	ownerFacadeProvider OwnerFacadeProvider
	ownerFacade         *ownerServices.OwnerServiceFacade // Deprecated: for backwards compatibility
	propertyService     *propertyServices.PropertyService
	unitService         *propertyServices.UnitService
	renterService       *rentalServices.RenterProfileService
	leaseService        *rentalServices.LeaseService
	prospectService     *rentalServices.ProspectService
	logger              domain.Logger
}

// NewOwnersPropertiesImportHandlerV2 creates the handler (legacy - use NewOwnersPropertiesImportHandlerV2WithProvider)
func NewOwnersPropertiesImportHandlerV2(
	orchestrator *importServices.ImportOrchestrator,
	ownerFacade *ownerServices.OwnerServiceFacade,
	propertyService *propertyServices.PropertyService,
	unitService *propertyServices.UnitService,
	renterService *rentalServices.RenterProfileService,
	leaseService *rentalServices.LeaseService,
	prospectService *rentalServices.ProspectService,
	logger domain.Logger,
) *OwnersPropertiesImportHandlerV2 {
	return &OwnersPropertiesImportHandlerV2{
		orchestrator:    orchestrator,
		ownerFacade:     ownerFacade,
		propertyService: propertyService,
		unitService:     unitService,
		renterService:   renterService,
		leaseService:    leaseService,
		prospectService: prospectService,
		logger:          logger,
	}
}

// NewOwnersPropertiesImportHandlerV2WithProvider creates the handler with a facade provider
// This is the preferred constructor as it always uses the current facade (with encryption support)
func NewOwnersPropertiesImportHandlerV2WithProvider(
	orchestrator *importServices.ImportOrchestrator,
	ownerFacadeProvider OwnerFacadeProvider,
	propertyService *propertyServices.PropertyService,
	unitService *propertyServices.UnitService,
	renterService *rentalServices.RenterProfileService,
	leaseService *rentalServices.LeaseService,
	prospectService *rentalServices.ProspectService,
	logger domain.Logger,
) *OwnersPropertiesImportHandlerV2 {
	return &OwnersPropertiesImportHandlerV2{
		orchestrator:        orchestrator,
		ownerFacadeProvider: ownerFacadeProvider,
		propertyService:     propertyService,
		unitService:         unitService,
		renterService:       renterService,
		leaseService:        leaseService,
		prospectService:     prospectService,
		logger:              logger,
	}
}

// getOwnerFacade returns the owner facade, preferring the provider if available
func (h *OwnersPropertiesImportHandlerV2) getOwnerFacade() *ownerServices.OwnerServiceFacade {
	if h.ownerFacadeProvider != nil {
		return h.ownerFacadeProvider()
	}
	return h.ownerFacade
}

// ImportOwnersOnly handles CSV containing only owners (no properties / renters). It creates unique owners.

// --- Helpers ---

func getFrenchToEnglishMapping() map[string]string {
	return map[string]string{
		"titre":             "title",
		"title":             "title",
		"type_de_propriete": "property_type",
		"type":              "property_type",
		// owner full name variants
		"proprietaire":             "owner_full_name",
		"propriétaire":             "owner_full_name",
		"nom_du_propriétaire":      "owner_full_name",
		"nom_du_proprietaire":      "owner_full_name",
		"proprietaire_nom_complet": "owner_full_name",
		"nom_complet":              "owner_full_name",
		"nom_et_prenom":            "owner_full_name",
		"proprietaire_nom":         "last_name",
		"nom":                      "last_name",
		"proprietaire_prenom":      "first_name",
		"prenom":                   "first_name",
		"email":                    "email",
		"mail":                     "email",
		"courriel":                 "email",
		"telephone":                "phone",
		"tel":                      "phone",
		"portable":                 "phone",
		"adresse_rue":              "address_street",
		"rue":                      "address_street",
		"adresse":                  "address_street",
		"ville":                    "city",
		"commune":                  "city",
		"code_postal":              "address_postal_code",
		"postal_code":              "address_postal_code",
		"pays":                     "address_country",
		"quartier":                 "neighborhood",
		"region":                   "region",
		"surface_totale":           "total_area",
		"superficie":               "total_area",
		"surface":                  "total_area",
		"chambres":                 "bedrooms",
		"nb_chambres":              "bedrooms",
		"salles_de_bain":           "bathrooms",
		"nb_salles_de_bain":        "bathrooms",
		"places_stationnement":     "parking_spaces",
		"stationnement":            "parking_spaces",
		"etages":                   "floors",
		"nb_etages":                "floors",
		"annee_construction":       "year_built",
		"construction":             "year_built",
		"etat":                     "condition",
		"condition":                "condition",
		"ameublement":              "furnishing",
		"meuble":                   "furnishing",
		"description":              "description",
		"societe":                  "company_name",
		"entreprise":               "company_name",
		"raison_sociale":           "company_name",
		"manager":                  "manager_name",
	}
}

// Utility: return first non-empty string among candidates
func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

// Utility: extract first matching header's value from original map
func originalValue(original map[string]string, keys []string) string {
	for _, k := range keys {
		for ok, v := range original {
			if normalizeHeader(ok) == normalizeHeader(k) {
				return v
			}
		}
	}
	return ""
}

// splitName splits a full name into first and last components
type nameParts struct{ first, last string }

func splitName(full string) nameParts {
	full = strings.TrimSpace(full)
	if full == "" {
		return nameParts{}
	}
	parts := strings.Fields(full)
	if len(parts) == 1 {
		return nameParts{first: parts[0], last: ""}
	}
	return nameParts{first: parts[0], last: strings.Join(parts[1:], " ")}
}

func normalizeHeader(h string) string {
	h = strings.TrimSpace(strings.ToLower(h))
	replacer := strings.NewReplacer(
		"é", "e", "è", "e", "ê", "e", "ë", "e",
		"à", "a", "â", "a",
		"ô", "o", "ö", "o",
		"û", "u", "ü", "u",
		"î", "i", "ï", "i",
		"ç", "c",
	)
	h = replacer.Replace(h)
	h = strings.ReplaceAll(h, "-", "_")
	h = strings.ReplaceAll(h, " ", "_")
	return h
}

func parseFloatDefault(s string, def float64) float64 {
	if s == "" {
		return def
	}
	f, err := strconv.ParseFloat(strings.ReplaceAll(s, ",", "."), 64)
	if err != nil {
		return def
	}
	return f
}

func fmtError(row int, msg string) string {
	return "row " + strconv.Itoa(row+1) + ": " + msg
}

// parseFlexibleDate attempts common date formats (DD/MM/YYYY, YYYY-MM-DD, MM/DD/YYYY)
func parseFlexibleDate(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, fmt.Errorf("empty date")
	}
	layouts := []string{"02/01/2006", "2006-01-02", "01/02/2006", "02-01-2006", "2006/01/02"}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unrecognized date format: %s", s)
}

// sanitizeUnicode removes unsupported \u escape sequences that could break Postgres JSON parsing
func sanitizeUnicode(s string) string {
	// Scan for \u sequences; if fewer than 4 hex digits follow, replace entire sequence with replacement rune.
	repl := '�'
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] == '\\' && i+1 < len(s) && s[i+1] == 'u' {
			// Count hex digits after \u
			j := i + 2
			hexCount := 0
			for j < len(s) && hexCount < 4 {
				c := s[j]
				if (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F') {
					hexCount++
					j++
				} else {
					break
				}
			}
			if hexCount < 4 { // invalid escape, drop it
				b.WriteRune(repl)
				i = i + 2 + hexCount
				continue
			}
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}
