package countrypack

import (
	"strings"

	taxdomain "maagi/internal/modules/tax/domain"
)

// certificates_ci.go — the tax certificates of a country's pack (property tax redesign P0.5b, RG8). Côte d'Ivoire's
// authority issues one certificate owners ask for at year end: the tax compliance certificate (attestation de
// régularité de situation fiscale). It is requested at the taxpayer's tax office (online through e-impots for
// companies), takes about three days, attests the taxpayer's situation for the year before the request and is valid
// until 31 December of the year it is issued. Unpaid tax generally blocks it. Source: the Ivorian public service
// portal, procedure 423 (checked 2026-12-24); to confirm with a local tax specialist like the rest of the pack.

// CertificateKindsFor returns the certificates a country's authority issues (none when the pack lists none).
func CertificateKindsFor(countryCode string) []taxdomain.CertificateKind {
	switch strings.ToUpper(strings.TrimSpace(countryCode)) {
	case "CI":
		return []taxdomain.CertificateKind{{
			Code: "tax_compliance",
			Name: map[string]string{
				"en": "Tax compliance certificate",
				"fr": "Attestation de régularité de situation fiscale",
			},
			Issuer: map[string]string{
				"en": "The taxpayer's tax office (DGI); online through e-impots for companies",
				"fr": "Le service des impôts de rattachement (DGI) ; en ligne sur e-impots pour les entreprises",
			},
			AttestsPreviousYear:   true,
			ValidToEndOfIssueYear: true,
			BlockedByUnpaidTax:    true,
			DaysToIssue:           3,
			Requirements: map[string][]string{
				"en": {"The application", "The Treasury's release certificate (mainlevée)", "The receipt of the search fee (droit de recherche)"},
				"fr": {"La demande", "L'attestation de mainlevée du Trésor", "La quittance du droit de recherche"},
			},
		}}
	}
	return nil
}
