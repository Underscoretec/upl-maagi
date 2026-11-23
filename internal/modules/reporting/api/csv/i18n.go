package csv

import "strings"

// Labels are a flat key → translation map per locale. The keys mirror the
// frontend `reports.*` i18n catalog one-to-one so the CSV header row 2 reads
// the same as the corresponding column header in the JSON view.
//
// Why a hand-written catalog instead of loading the frontend JSON?
//   - The CSV writer runs in the API binary; it has no dependency on the
//     frontend tree and we don't want to introduce a build-time or runtime
//     coupling to it.
//   - The number of strings is small (~60), changes rarely, and any
//     translation drift surfaces immediately in tests.
//   - Adding a new locale is a one-file change; mirroring the frontend keys
//     keeps reviewers honest about parity.

// SupportedLocales lists the locales we ship a translation for. Anything
// outside this list falls back to "en".
var SupportedLocales = []string{"en", "fr"}

// Lookup returns the translation for `key` in `locale`, falling back to "en"
// and finally to the key itself if neither is registered. The fallback is
// deliberately silent — a missing translation should not break a CSV export.
func Lookup(locale, key string) string {
	loc := normalizeLocale(locale)
	if cat, ok := catalog[loc]; ok {
		if v, ok := cat[key]; ok {
			return v
		}
	}
	if loc != "en" {
		if v, ok := catalog["en"][key]; ok {
			return v
		}
	}
	return key
}

// normalizeLocale collapses BCP-47 variants ("fr-FR", "FR_fr") down to the
// 2-letter base since our catalog only covers that level.
func normalizeLocale(loc string) string {
	if loc == "" {
		return "en"
	}
	loc = strings.ToLower(loc)
	if i := strings.IndexAny(loc, "-_"); i > 0 {
		loc = loc[:i]
	}
	for _, supported := range SupportedLocales {
		if loc == supported {
			return loc
		}
	}
	return "en"
}

// catalog holds every translation the CSV writer needs. Keys mirror the
// frontend reports.* catalog. Adding a column to a Spec means adding the
// label here in EN + FR — tests fail loudly if a key is missing.
var catalog = map[string]map[string]string{
	"en": {
		// renter_balances columns
		"reports.renter_balances.col_renter":      "Renter",
		"reports.renter_balances.col_renter_code": "Code",
		"reports.renter_balances.csv_lease_number": "Lease #",
		"reports.renter_balances.csv_scope":       "Scope",
		"reports.renter_balances.col_year":        "Year",
		"reports.renter_balances.col_due":         "Due",
		"reports.renter_balances.col_paid":        "Paid",
		"reports.renter_balances.col_outstanding": "Outstanding",
		"reports.renter_balances.csv_period_start": "Period start",
		"reports.renter_balances.csv_period_end":   "Period end",
		"reports.renter_balances.csv_due_date":     "Due date",
		"reports.renter_balances.csv_total_amount": "Total amount",
		"reports.renter_balances.csv_paid_amount":  "Paid amount",
		"reports.renter_balances.csv_balance":      "Balance",
		"reports.renter_balances.csv_late_fee":     "Late fee",
		"reports.renter_balances.csv_status":       "Status",
		"reports.renter_balances.csv_source":       "Source",

		// owner_disbursements columns
		"reports.owner_disbursements.col_owner":          "Owner",
		"reports.owner_disbursements.csv_owner_code":     "Code",
		"reports.owner_disbursements.col_properties":     "Properties",
		"reports.owner_disbursements.csv_scope":          "Scope",
		"reports.owner_disbursements.col_year":           "Year",
		"reports.owner_disbursements.col_disbursed":      "Disbursed",
		"reports.owner_disbursements.col_advances":       "Advances",
		"reports.owner_disbursements.col_ledger_debits":  "Ledger debits",
		"reports.owner_disbursements.csv_source_table":   "Source",
		"reports.owner_disbursements.csv_occurred_at":    "Occurred at",
		"reports.owner_disbursements.csv_amount":         "Amount",
		"reports.owner_disbursements.csv_status":         "Status",
		"reports.owner_disbursements.csv_entry_type":     "Entry type",
		"reports.owner_disbursements.csv_source_type":    "Source type",

		// expenses_by_bearer columns
		"reports.expenses_by_bearer.col_bearer":      "Bearer",
		"reports.expenses_by_bearer.col_type":        "Type",
		"reports.expenses_by_bearer.col_category":    "Category",
		"reports.expenses_by_bearer.csv_scope":       "Scope",
		"reports.expenses_by_bearer.col_year":        "Year",
		"reports.expenses_by_bearer.col_amount":      "Amount",
		"reports.expenses_by_bearer.csv_bearer_label": "Bearer label",
		"reports.expenses_by_bearer.csv_vendor_name":  "Vendor",
		"reports.expenses_by_bearer.csv_description":  "Description",
		"reports.expenses_by_bearer.csv_tax_amount":   "Tax amount",
		"reports.expenses_by_bearer.csv_total_amount": "Total amount",
		"reports.expenses_by_bearer.csv_incurred_date": "Incurred date",
		"reports.expenses_by_bearer.csv_paid_date":     "Paid date",
		"reports.expenses_by_bearer.csv_status":        "Status",
		"reports.expenses_by_bearer.csv_source_type":   "Source type",

		// bearer_type enum labels (translated value cells)
		"reports.submit.bearer_type.owner":       "Owner",
		"reports.submit.bearer_type.renter":      "Renter",
		"reports.submit.bearer_type.agency":      "Agency",
		"reports.submit.bearer_type.passthrough": "Passthrough",

		// expense category enum labels (translated value cells)
		"reports.submit.category.maintenance":             "Maintenance",
		"reports.submit.category.repair":                  "Repair",
		"reports.submit.category.utilities":               "Utilities",
		"reports.submit.category.office_rent":             "Office rent",
		"reports.submit.category.office_supplies":         "Office supplies",
		"reports.submit.category.security":                "Security",
		"reports.submit.category.software_subscription":   "Software / subscription",
		"reports.submit.category.bank_fees":               "Bank fees",
		"reports.submit.category.cleaning":                "Cleaning",
		"reports.submit.category.property_tax":            "Property tax",
		"reports.submit.category.tax":                     "Tax",
		"reports.submit.category.travel":                  "Travel",
		"reports.submit.category.professional_legal":      "Legal services",
		"reports.submit.category.professional_accounting": "Accounting services",
		"reports.submit.category.insurance":               "Insurance",
		"reports.submit.category.management":              "Management",
		"reports.submit.category.marketing":               "Marketing",
		"reports.submit.category.other":                   "Other",
	},
	"fr": {
		// renter_balances columns
		"reports.renter_balances.col_renter":      "Locataire",
		"reports.renter_balances.col_renter_code": "Code",
		"reports.renter_balances.csv_lease_number": "N° bail",
		"reports.renter_balances.csv_scope":       "Portée",
		"reports.renter_balances.col_year":        "Année",
		"reports.renter_balances.col_due":         "Dû",
		"reports.renter_balances.col_paid":        "Payé",
		"reports.renter_balances.col_outstanding": "Impayé",
		"reports.renter_balances.csv_period_start": "Début de période",
		"reports.renter_balances.csv_period_end":   "Fin de période",
		"reports.renter_balances.csv_due_date":     "Date d'échéance",
		"reports.renter_balances.csv_total_amount": "Montant total",
		"reports.renter_balances.csv_paid_amount":  "Montant payé",
		"reports.renter_balances.csv_balance":      "Solde",
		"reports.renter_balances.csv_late_fee":     "Pénalité de retard",
		"reports.renter_balances.csv_status":       "Statut",
		"reports.renter_balances.csv_source":       "Source",

		// owner_disbursements columns
		"reports.owner_disbursements.col_owner":          "Propriétaire",
		"reports.owner_disbursements.csv_owner_code":     "Code",
		"reports.owner_disbursements.col_properties":     "Biens",
		"reports.owner_disbursements.csv_scope":          "Portée",
		"reports.owner_disbursements.col_year":           "Année",
		"reports.owner_disbursements.col_disbursed":      "Versé",
		"reports.owner_disbursements.col_advances":       "Avances",
		"reports.owner_disbursements.col_ledger_debits":  "Débits du grand livre",
		"reports.owner_disbursements.csv_source_table":   "Source",
		"reports.owner_disbursements.csv_occurred_at":    "Date",
		"reports.owner_disbursements.csv_amount":         "Montant",
		"reports.owner_disbursements.csv_status":         "Statut",
		"reports.owner_disbursements.csv_entry_type":     "Type d'écriture",
		"reports.owner_disbursements.csv_source_type":    "Type de source",

		// expenses_by_bearer columns
		"reports.expenses_by_bearer.col_bearer":      "Responsable",
		"reports.expenses_by_bearer.col_type":        "Type",
		"reports.expenses_by_bearer.col_category":    "Catégorie",
		"reports.expenses_by_bearer.csv_scope":       "Portée",
		"reports.expenses_by_bearer.col_year":        "Année",
		"reports.expenses_by_bearer.col_amount":      "Montant",
		"reports.expenses_by_bearer.csv_bearer_label": "Libellé du responsable",
		"reports.expenses_by_bearer.csv_vendor_name":  "Fournisseur",
		"reports.expenses_by_bearer.csv_description":  "Description",
		"reports.expenses_by_bearer.csv_tax_amount":   "TVA",
		"reports.expenses_by_bearer.csv_total_amount": "Montant total",
		"reports.expenses_by_bearer.csv_incurred_date": "Date d'engagement",
		"reports.expenses_by_bearer.csv_paid_date":     "Date de paiement",
		"reports.expenses_by_bearer.csv_status":        "Statut",
		"reports.expenses_by_bearer.csv_source_type":   "Type de source",

		// bearer_type enum labels
		"reports.submit.bearer_type.owner":       "Propriétaire",
		"reports.submit.bearer_type.renter":      "Locataire",
		"reports.submit.bearer_type.agency":      "Agence",
		"reports.submit.bearer_type.passthrough": "Refacturation",

		// expense category enum labels
		"reports.submit.category.maintenance":             "Maintenance",
		"reports.submit.category.repair":                  "Réparation",
		"reports.submit.category.utilities":               "Charges",
		"reports.submit.category.office_rent":             "Loyer du bureau",
		"reports.submit.category.office_supplies":         "Fournitures de bureau",
		"reports.submit.category.security":                "Sécurité",
		"reports.submit.category.software_subscription":   "Logiciel / abonnement",
		"reports.submit.category.bank_fees":               "Frais bancaires",
		"reports.submit.category.cleaning":                "Nettoyage",
		"reports.submit.category.property_tax":            "Taxe foncière",
		"reports.submit.category.tax":                     "Taxes",
		"reports.submit.category.travel":                  "Déplacement",
		"reports.submit.category.professional_legal":      "Honoraires juridiques",
		"reports.submit.category.professional_accounting": "Honoraires comptables",
		"reports.submit.category.insurance":               "Assurance",
		"reports.submit.category.management":              "Gestion",
		"reports.submit.category.marketing":               "Marketing",
		"reports.submit.category.other":                   "Autre",
	},
}
